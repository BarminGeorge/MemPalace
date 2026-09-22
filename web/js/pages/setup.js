'use strict';
// Setup page: exercise-type tabs + length/time sliders.
// Hands the settings to memorize.html via sessionStorage, no backend call yet.
(function () {
  const form = { type: 'numbers', length: 5, memSec: 10 };
  const $ = MP.$;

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

  bindTabs();
  bindSliders();
  bindStart();
})();
