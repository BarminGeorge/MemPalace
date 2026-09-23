'use strict';
// Setup page: exercise-type tabs + length/time sliders.
// Slider bounds and defaults come from GET /api/config (env-driven);
// the static HTML attributes are only first-paint fallbacks.
// Hands the settings to memorize.html via sessionStorage, no round yet.
(function () {
  const $ = MP.$;
  const form = { type: 'numbers', length: 5, memSec: 10 };

  function bindTabs() {
    document.querySelectorAll('.tab').forEach((btn) => {
      btn.addEventListener('click', () => {
        document.querySelectorAll('.tab').forEach((x) => x.classList.remove('active'));
        btn.classList.add('active');
        form.type = btn.dataset.type;
      });
    });
  }

  function bindSliders() {
    $('length').addEventListener('input', (e) => {
      form.length = +e.target.value;
      $('lengthVal').textContent = form.length;
    });
    $('memSec').addEventListener('input', (e) => {
      form.memSec = +e.target.value;
      $('memVal').textContent = form.memSec + 's';
    });
  }

  function bindStart() {
    $('btnStart').addEventListener('click', () => {
      MP.save(MP.KEYS.MEMORIZE, { type: form.type, length: form.length, memSec: form.memSec });
      location.href = '/memorize.html';
    });
  }

  // Patch sliders/labels/tabs from server config (ranges + defaults).
  function applyConfig(cfg) {
    const len = $('length');
    len.min = cfg.minLength;
    len.max = cfg.maxLength;
    len.value = cfg.defaultLength;
    form.length = cfg.defaultLength;
    $('lengthVal').textContent = form.length;

    const mem = $('memSec');
    mem.min = cfg.minMemorizeSec;
    mem.max = cfg.maxMemorizeSec;
    mem.value = cfg.defaultMemorizeSec;
    form.memSec = cfg.defaultMemorizeSec;
    $('memVal').textContent = form.memSec + 's';

    const tab = document.querySelector(`.tab[data-type="${cfg.defaultType}"]`);
    if (tab) tab.click();
  }

  async function init() {
    bindTabs();
    bindSliders();
    bindStart();
    const cfg = await MP.getConfig();
    if (cfg) applyConfig(cfg);
  }

  init();
})();
