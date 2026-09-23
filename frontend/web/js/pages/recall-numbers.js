'use strict';
// Recall input for numbers: one numeric field per position.
// Returns { answer(), undo(), clear() }; notifies via onChange after each edit.
(function (MP) {
  function lastFilledIndex(values) {
    let last = -1;
    values.forEach((v, i) => { if (v !== '') last = i; });
    return last;
  }

  function buildNumbers(area, length, onChange) {
    const digits = MP.NUM_DIGITS || 2; // decimal width of one item (from numbersDomain).
    let values = new Array(length).fill('');
    const wrap = document.createElement('div');
    wrap.className = 'seq';

    for (let i = 0; i < length; i++) {
      const inp = document.createElement('input');
      inp.className = 'num';
      inp.inputMode = 'numeric';
      inp.maxLength = digits;
      inp.placeholder = `${i + 1}`;
      inp.setAttribute('aria-label', `position ${i + 1}`);
      inp.addEventListener('input', () => {
        inp.value = inp.value.replace(/[^0-9]/g, '').slice(0, digits);
        values[i] = inp.value;
        onChange();
      });
      wrap.appendChild(inp);
    }
    area.appendChild(wrap);

    return {
      answer: () => [...values],
      undo: () => {
        const last = lastFilledIndex(values);
        if (last < 0) return;
        values[last] = '';
        wrap.children[last].value = '';
        onChange();
      },
      clear: () => {
        values = values.map(() => '');
        [...wrap.children].forEach((c) => { c.value = ''; });
        onChange();
      },
    };
  }

  Object.assign(MP, { buildNumbers });
})(window.MP = window.MP || {});
