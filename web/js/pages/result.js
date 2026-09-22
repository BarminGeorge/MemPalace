'use strict';
// Result page: consumes the check response, renders expected vs actual
// with per-position highlighting. Next replays the saved settings.
(async function () {
  MP.guardBfcache();
  await MP.getConfig(); // chip rendering matches server palette/deck.
  const result = MP.take(MP.KEYS.RESULT);
  if (!result || !result.expected || !result.actual || !result.diff) {
    location.replace('/setup.html');
    return;
  }
  const settings = MP.take(MP.KEYS.SETTINGS);
  const $ = MP.$;

  function renderDiff() {
    $('resTitle').textContent = result.success ? 'Success 🎉' : 'Try again';
    const exp = $('resExpected');
    const act = $('resActual');
    result.expected.forEach((v, i) => {
      const mark = result.diff[i] ? 'bad' : 'ok';
      exp.appendChild(MP.chip(result.type, v, mark));
      act.appendChild(MP.chip(result.type, result.actual[i], mark));
    });
  }

  function bindActions() {
    // Next reuses the last settings via a fresh memorize handoff (new round).
    $('btnNext').addEventListener('click', () => {
      if (settings && settings.type && settings.length && settings.memSec) {
        MP.save(MP.KEYS.MEMORIZE, settings);
        location.href = '/memorize.html';
      } else {
        location.href = '/setup.html';
      }
    });
    $('btnSettings').addEventListener('click', () => { location.href = '/setup.html'; });
    $('btnExit').addEventListener('click', () => { MP.clearHandoff(); location.href = '/setup.html'; });
  }

  renderDiff();
  bindActions();
})();
