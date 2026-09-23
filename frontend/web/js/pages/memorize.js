'use strict';
// Memorize page: consumes setup settings, creates a round (POST /api/rounds),
// shows the sequence with a countdown, then hands roundId to recall.html.
// The sequence itself stays in page memory and is never stored.
(async function () {
  MP.guardBfcache();
  await MP.getConfig(); // palette/deck glyphs match server rules before render.
  const settings = MP.take(MP.KEYS.MEMORIZE);
  if (!settings || !settings.type || !settings.length || !settings.memSec) {
    location.replace('/setup.html');
    return;
  }

  const $ = MP.$;
  let timer = null;
  let left = settings.memSec;

  function leaveToRecall(roundId) {
    clearInterval(timer);
    MP.save(MP.KEYS.RECALL, { roundId, type: settings.type, length: settings.length });
    MP.save(MP.KEYS.SETTINGS, { type: settings.type, length: settings.length, memSec: settings.memSec });
    location.href = '/recall.html';
  }

  function showSequence(display) {
    const seq = $('showSeq');
    display.forEach((item) => seq.appendChild(MP.chip(settings.type, item)));
  }

  function startCountdown(roundId) {
    $('countdown').textContent = MP.fmtTime(left);
    $('bar').style.width = '100%';
    $('btnReady').onclick = () => leaveToRecall(roundId);
    timer = setInterval(() => {
      left -= 1;
      if (left <= 0) { leaveToRecall(roundId); return; }
      $('countdown').textContent = MP.fmtTime(left);
      $('bar').style.width = (100 * left / settings.memSec) + '%';
    }, 1000);
  }

  function showError(message) {
    $('loading').hidden = true;
    $('loadErr').hidden = false;
    $('loadErrText').textContent = message;
  }

  async function init() {
    try {
      const data = await MP.postJSON('/api/rounds', {
        type: settings.type, length: settings.length, memorize_sec: settings.memSec,
      });
      $('loading').hidden = true;
      $('play').hidden = false;
      showSequence(data.display);
      startCountdown(data.id);
    } catch (e) {
      showError(e.message);
    }
  }

  init();
})();
