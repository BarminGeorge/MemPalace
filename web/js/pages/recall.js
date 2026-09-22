'use strict';
// Recall page: consumes the memorize handoff (roundId + type + length),
// mounts the matching input builder, posts the answer for checking.
(async function () {
  MP.guardBfcache();
  await MP.getConfig(); // deck/palette/digits match server rules before mount.
  const handoff = MP.take(MP.KEYS.RECALL);
  if (!handoff || !handoff.roundId || !handoff.type || !handoff.length) {
    location.replace('/setup.html');
    return;
  }

  const $ = MP.$;
  const { roundId, type, length } = handoff;
  let builder = null;

  // Before the builder is mounted there is nothing to check.
  function answer() {
    return builder ? builder.answer() : new Array(length).fill('');
  }

  function refreshCheck() {
    $('btnCheck').disabled = !answer().every((x) => x !== '');
  }

  function mountBuilder() {
    const area = $('recallArea');
    if (type === 'numbers') builder = MP.buildNumbers(area, length, refreshCheck);
    else if (type === 'colors') builder = MP.buildColors(area, length, refreshCheck);
    else builder = MP.buildCards(area, length, refreshCheck);
    refreshCheck();
  }

  function bindActions() {
    $('exitLink').addEventListener('click', () => MP.clearHandoff());
    $('btnUndo').addEventListener('click', () => builder && builder.undo());
    $('btnClear').addEventListener('click', () => builder && builder.clear());
    $('btnCheck').addEventListener('click', submit);
  }

  async function submit() {
    const btn = $('btnCheck');
    btn.disabled = true;
    const old = btn.textContent;
    btn.textContent = 'Checking...';
    try {
      const data = await MP.postJSON(`/api/rounds/${roundId}/check`, { answer: answer() });
      MP.save(MP.KEYS.RESULT, {
        type,
        success: data.success,
        expected: data.expected,
        actual: data.actual,
        diff: data.diff,
      });
      location.href = '/result.html';
    } catch (e) {
      const el = $('recallErr');
      el.textContent = e.message;
      el.hidden = false;
      btn.textContent = old;
      refreshCheck();
    }
  }

  mountBuilder();
  bindActions();
})();
