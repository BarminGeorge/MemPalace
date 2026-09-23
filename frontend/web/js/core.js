'use strict';
// MP namespace + DOM / navigation helpers.
// Loaded first on every page (classic script, augments window.MP).
(function (MP) {
  // Shorthand for document.getElementById.
  function $(id) { return document.getElementById(id); }

  function goToSetup() { location.href = '/setup.html'; }

  // Multi-page flow + sessionStorage handoff break under bfcache:
  // a restored page would show stale state, so restart from setup.
  function guardBfcache() {
    window.addEventListener('pageshow', (e) => {
      if (e.persisted) goToSetup();
    });
  }

  Object.assign(MP, { $, goToSetup, guardBfcache });
})(window.MP = window.MP || {});
