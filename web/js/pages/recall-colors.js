'use strict';
// Recall input for colors: empty slots filled by tapping palette buttons.
// Returns { answer(), undo(), clear() }; notifies via onChange after each edit.
(function (MP) {
  function lastFilledIndex(values) {
    let last = -1;
    values.forEach((v, i) => { if (v !== '') last = i; });
    return last;
  }

  function buildColors(area, length, onChange) {
    let values = new Array(length).fill('');
    const slots = document.createElement('div');
    slots.className = 'seq';
    const btns = document.createElement('div');
    btns.className = 'colorbtns';

    function render() {
      slots.innerHTML = '';
      values.forEach((c) => {
        const d = document.createElement('div');
        d.className = 'tile' + (c ? '' : ' empty');
        if (c) d.style.background = c;
        slots.appendChild(d);
      });
      onChange();
    }

    MP.PALETTE.forEach((c) => {
      const b = document.createElement('button');
      b.style.background = c;
      b.textContent = c;
      b.addEventListener('click', () => {
        const i = values.indexOf('');
        if (i >= 0) { values[i] = c; render(); }
      });
      btns.appendChild(b);
    });
    area.appendChild(slots);
    area.appendChild(btns);
    render();

    return {
      answer: () => [...values],
      undo: () => {
        const last = lastFilledIndex(values);
        if (last < 0) return;
        values[last] = '';
        render();
      },
      clear: () => {
        values = values.map(() => '');
        render();
      },
    };
  }

  Object.assign(MP, { buildColors });
})(window.MP = window.MP || {});
