'use strict';
// Rendering helpers: sequence tiles/cards/chips and the memorize countdown.
(function (MP) {
  // Countdown label: 7 -> "0:07", 90 -> "1:30". Handles any range.
  function fmtTime(s) {
    const m = Math.floor(s / 60);
    return `${m}:${String(s % 60).padStart(2, '0')}`;
  }

  // Read-only display element for one sequence item.
  // mark: "ok" | "bad" | "" (result highlighting).
  function chip(kind, value, mark) {
    let el;
    if (kind === 'colors') {
      el = document.createElement('div');
      el.className = 'tile';
      el.style.background = value;
      el.title = value;
    } else {
      el = document.createElement('div');
      el.className = kind === 'cards' ? 'card' : 'chip';
      el.textContent = kind === 'cards' ? MP.prettyCard(value) : value;
      if (kind === 'cards' && MP.isRedSuit(value)) el.classList.add('red');
    }
    if (mark) el.classList.add(mark);
    return el;
  }

  Object.assign(MP, { fmtTime, chip });
})(window.MP = window.MP || {});
