'use strict';
/* State machine: SETUP -> SHOW -> RECALL -> RESULT */
const S = {
  phase: 'SETUP',
  type: 'numbers',
  length: 5,
  memSec: 10,
  roundId: null,
  display: [],
  timer: null,
  left: 0,
  total: 10,
  // recall state
  numVals: [],
  colorSlots: [],
  cardSlots: [],
  cardPool: [],
};

const $ = (id) => document.getElementById(id);
const views = { SETUP: $('view-setup'), SHOW: $('view-show'), RECALL: $('view-recall'), RESULT: $('view-result') };
const PALETTE = ['red', 'blue', 'green', 'yellow', 'purple', 'orange'];
const SUIT = { S: '♠', H: '♥', D: '♦', C: '♣' };

function show(name) {
  S.phase = name;
  for (const k of Object.keys(views)) views[k].hidden = k !== name;
}
function fmtTime(s) { return `0:${String(s).padStart(2, '0')}`; }
function prettyCard(code) {
  const suit = code.slice(-1);
  return code.slice(0, -1) + (SUIT[suit] || suit);
}
function isRedSuit(code) { return code.endsWith('H') || code.endsWith('D'); }

// tabs
document.querySelectorAll('.tab').forEach((b) => {
  b.addEventListener('click', () => {
    document.querySelectorAll('.tab').forEach((x) => x.classList.remove('active'));
    b.classList.add('active');
    S.type = b.dataset.type;
  });
});

// sliders
$('length').addEventListener('input', (e) => { S.length = +e.target.value; $('lengthVal').textContent = S.length; });
$('memSec').addEventListener('input', (e) => { S.memSec = +e.target.value; $('memVal').textContent = S.memSec + 's'; });

// SETUP -> SHOW
$('btnStart').addEventListener('click', async () => {
  const btn = $('btnStart');
  btn.disabled = true;
  const old = btn.textContent;
  btn.textContent = 'Loading...';
  $('setupErr').hidden = true;
  try {
    const res = await fetch('/api/rounds', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ type: S.type, length: S.length, memorize_sec: S.memSec }),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'failed to create round');
    S.roundId = data.id;
    S.display = data.display;
    enterShow();
  } catch (e) {
    const el = $('setupErr');
    el.textContent = e.message;
    el.hidden = false;
  } finally {
    btn.disabled = false;
    btn.textContent = old;
  }
});

function enterShow() {
  show('SHOW');
  const seq = $('showSeq');
  seq.innerHTML = '';
  for (const item of S.display) seq.appendChild(showChip(S.type, item));
  S.left = S.memSec;
  S.total = S.memSec;
  $('countdown').textContent = fmtTime(S.left);
  $('bar').style.width = '100%';
  clearInterval(S.timer);
  S.timer = setInterval(() => {
    S.left -= 1;
    if (S.left <= 0) { clearInterval(S.timer); enterRecall(); return; }
    $('countdown').textContent = fmtTime(S.left);
    $('bar').style.width = (100 * S.left / S.total) + '%';
  }, 1000);
}

function showChip(type, val) {
  if (type === 'colors') {
    const d = document.createElement('div');
    d.className = 'tile';
    d.style.background = val;
    d.title = val;
    return d;
  }
  const d = document.createElement('div');
  d.className = type === 'cards' ? 'card' : 'chip';
  d.textContent = type === 'cards' ? prettyCard(val) : val;
  if (type === 'cards' && isRedSuit(val)) d.classList.add('red');
  return d;
}

$('btnReady').addEventListener('click', () => { clearInterval(S.timer); enterRecall(); });

// SHOW -> RECALL
function enterRecall() {
  show('RECALL');
  $('recallErr').hidden = true;
  const area = $('recallArea');
  area.innerHTML = '';
  $('btnCheck').disabled = true;
  if (S.type === 'numbers') buildNumbersRecall(area);
  else if (S.type === 'colors') buildColorsRecall(area);
  else buildCardsRecall(area);
}

function buildNumbersRecall(area) {
  S.numVals = new Array(S.display.length).fill('');
  const wrap = document.createElement('div');
  wrap.className = 'seq';
  S.display.forEach((_, i) => {
    const inp = document.createElement('input');
    inp.className = 'num';
    inp.inputMode = 'numeric';
    inp.placeholder = `${i + 1}`;
    inp.setAttribute('aria-label', `position ${i + 1}`);
    inp.addEventListener('input', () => {
      inp.value = inp.value.replace(/[^0-9]/g, '').slice(0, 2);
      S.numVals[i] = inp.value;
      refreshCheck();
    });
    wrap.appendChild(inp);
  });
  area.appendChild(wrap);
  $('btnUndo').onclick = () => {
    const idx = S.numVals.map((v, i) => (v !== '' ? i : -1)).filter((x) => x >= 0).pop();
    if (idx !== undefined) {
      S.numVals[idx] = '';
      wrap.children[idx].value = '';
      refreshCheck();
    }
  };
  $('btnClear').onclick = () => {
    S.numVals = S.numVals.map(() => '');
    [...wrap.children].forEach((c) => { c.value = ''; });
    refreshCheck();
  };
}

function buildColorsRecall(area) {
  S.colorSlots = new Array(S.display.length).fill('');
  const slots = document.createElement('div');
  slots.className = 'seq';
  const btns = document.createElement('div');
  btns.className = 'colorbtns';
  function render() {
    slots.innerHTML = '';
    S.colorSlots.forEach((c) => {
      const d = document.createElement('div');
      d.className = 'tile' + (c ? '' : ' empty');
      if (c) d.style.background = c;
      slots.appendChild(d);
    });
    refreshCheck();
  }
  PALETTE.forEach((c) => {
    const b = document.createElement('button');
    b.style.background = c;
    b.textContent = c;
    b.addEventListener('click', () => {
      const i = S.colorSlots.indexOf('');
      if (i >= 0) { S.colorSlots[i] = c; render(); }
    });
    btns.appendChild(b);
  });
  area.appendChild(slots);
  area.appendChild(btns);
  $('btnUndo').onclick = () => {
    const filled = S.colorSlots.map((v, i) => (v !== '' ? i : -1)).filter((x) => x >= 0);
    if (filled.length) { S.colorSlots[filled[filled.length - 1]] = ''; render(); }
  };
  $('btnClear').onclick = () => { S.colorSlots = S.colorSlots.map(() => ''); render(); };
  render();
}

function fullDeck() {
  const ranks = ['2', '3', '4', '5', '6', '7', '8', '9', '10', 'J', 'Q', 'K', 'A'];
  const suits = ['S', 'H', 'D', 'C'];
  const d = [];
  for (const s of suits) for (const r of ranks) d.push(r + s);
  return d;
}

function buildCardsRecall(area) {
  S.cardSlots = new Array(S.display.length).fill('');
  S.cardPool = fullDeck();
  const slots = document.createElement('div');
  slots.className = 'slots';
  const pool = document.createElement('div');
  pool.className = 'pool';
  function render() {
    slots.innerHTML = '';
    S.cardSlots.forEach((c, i) => {
      const b = document.createElement('button');
      b.className = 'card' + (c ? (isRedSuit(c) ? ' red' : '') : ' empty');
      b.textContent = c ? prettyCard(c) : `${i + 1}`;
      b.title = c ? 'return to pool' : `slot ${i + 1}`;
      b.addEventListener('click', () => {
        if (!S.cardSlots[i]) return;
        S.cardPool.push(S.cardSlots[i]);
        S.cardPool.sort();
        S.cardSlots[i] = '';
        render();
      });
      slots.appendChild(b);
    });
    pool.innerHTML = '';
    S.cardPool.forEach((c) => {
      const b = document.createElement('button');
      b.className = 'card' + (isRedSuit(c) ? ' red' : '');
      b.textContent = prettyCard(c);
      b.addEventListener('click', () => {
        const s = S.cardSlots.indexOf('');
        if (s < 0) return;
        S.cardSlots[s] = c;
        S.cardPool = S.cardPool.filter((x) => x !== c);
        render();
      });
      pool.appendChild(b);
    });
    refreshCheck();
  }
  area.appendChild(slots);
  area.appendChild(pool);
  $('btnUndo').onclick = () => {
    const filled = S.cardSlots.map((v, i) => (v !== '' ? i : -1)).filter((x) => x >= 0);
    if (filled.length) {
      const last = filled[filled.length - 1];
      S.cardPool.push(S.cardSlots[last]);
      S.cardPool.sort();
      S.cardSlots[last] = '';
      render();
    }
  };
  $('btnClear').onclick = () => {
    S.cardSlots.forEach((c) => { if (c) S.cardPool.push(c); });
    S.cardPool.sort();
    S.cardSlots = S.cardSlots.map(() => '');
    render();
  };
  render();
}

function recallAnswer() {
  if (S.type === 'numbers') return [...S.numVals];
  if (S.type === 'colors') return [...S.colorSlots];
  return [...S.cardSlots];
}

function refreshCheck() {
  const a = recallAnswer();
  $('btnCheck').disabled = !a.every((x) => x !== '');
}

// RECALL -> RESULT
$('btnCheck').addEventListener('click', async () => {
  const answer = recallAnswer();
  $('btnCheck').disabled = true;
  const old = $('btnCheck').textContent;
  $('btnCheck').textContent = 'Checking...';
  try {
    const res = await fetch(`/api/rounds/${S.roundId}/check`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ answer }),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'check failed');
    enterResult(data);
  } catch (e) {
    const el = $('recallErr');
    el.textContent = e.message;
    el.hidden = false;
    refreshCheck();
    $('btnCheck').textContent = old;
    if ($('btnCheck').disabled) $('btnCheck').disabled = false;
  }
});

function enterResult(data) {
  show('RESULT');
  $('resTitle').textContent = data.success ? 'Success 🎉' : 'Try again';
  const exp = $('resExpected');
  const act = $('resActual');
  exp.innerHTML = '';
  act.innerHTML = '';
  data.expected.forEach((v, i) => {
    exp.appendChild(resultChip(S.type, v, data.diff[i] ? 'bad' : 'ok'));
    act.appendChild(resultChip(S.type, data.actual[i], data.diff[i] ? 'bad' : 'ok'));
  });
}

function resultChip(type, val, cls) {
  const el = showChip(type, val);
  el.classList.add(cls);
  return el;
}

// RESULT loop
$('btnNext').addEventListener('click', async () => {
  // new round, same settings
  try {
    const res = await fetch('/api/rounds', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ type: S.type, length: S.length, memorize_sec: S.memSec }),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'failed');
    S.roundId = data.id;
    S.display = data.display;
    enterShow();
  } catch (e) {
    show('SETUP');
    const el = $('setupErr');
    el.textContent = e.message;
    el.hidden = false;
  }
});
$('btnSettings').addEventListener('click', () => show('SETUP'));
$('btnExit').addEventListener('click', () => show('SETUP'));

show('SETUP');
