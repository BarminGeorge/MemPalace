'use strict';
// Recall input for cards: tap pool cards into slots, tap a slot to return it.
// Returns { answer(), undo(), clear() }; notifies via onChange after each edit.
(function (MP) {
  function lastFilledIndex(values) {
    let last = -1;
    values.forEach((v, i) => { if (v !== '') last = i; });
    return last;
  }

  function buildCards(area, length, onChange) {
    let picked = new Array(length).fill('');
    let deck = MP.fullDeck();
    const slots = document.createElement('div');
    slots.className = 'slots';
    const poolView = document.createElement('div');
    poolView.className = 'pool';

    function returnToPool(i) {
      deck.push(picked[i]);
      deck.sort();
      picked[i] = '';
      render();
    }

    function takeFromPool(card) {
      const s = picked.indexOf('');
      if (s < 0) return;
      picked[s] = card;
      deck = deck.filter((x) => x !== card);
      render();
    }

    function renderSlots() {
      slots.innerHTML = '';
      picked.forEach((c, i) => {
        const b = document.createElement('button');
        b.className = 'card' + (c ? (MP.isRedSuit(c) ? ' red' : '') : ' empty');
        b.textContent = c ? MP.prettyCard(c) : `${i + 1}`;
        b.title = c ? 'return to pool' : `slot ${i + 1}`;
        b.addEventListener('click', () => { if (picked[i]) returnToPool(i); });
        slots.appendChild(b);
      });
    }

    function renderPool() {
      poolView.innerHTML = '';
      deck.forEach((c) => {
        const b = document.createElement('button');
        b.className = 'card' + (MP.isRedSuit(c) ? ' red' : '');
        b.textContent = MP.prettyCard(c);
        b.addEventListener('click', () => takeFromPool(c));
        poolView.appendChild(b);
      });
    }

    function render() {
      renderSlots();
      renderPool();
      onChange();
    }

    area.appendChild(slots);
    area.appendChild(poolView);
    render();

    return {
      answer: () => [...picked],
      undo: () => {
        const last = lastFilledIndex(picked);
        if (last < 0) return;
        returnToPool(last);
      },
      clear: () => {
        picked.forEach((c) => { if (c) deck.push(c); });
        deck.sort();
        picked = picked.map(() => '');
        render();
      },
    };
  }

  Object.assign(MP, { buildCards });
})(window.MP = window.MP || {});
