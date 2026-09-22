'use strict';
// Exercise domains: palettes, card codes ("10H", "QS") and deck helpers.
// Card code format: <rank><suit>, suit in S/H/D/C.
(function (MP) {
  const PALETTE = ['red', 'blue', 'green', 'yellow', 'purple', 'orange'];
  const SUIT_GLYPH = { S: '♠', H: '♥', D: '♦', C: '♣' };
  const RANKS = ['2', '3', '4', '5', '6', '7', '8', '9', '10', 'J', 'Q', 'K', 'A'];
  const SUITS = ['S', 'H', 'D', 'C'];

  // "10H" -> "10♥" (unknown suits pass through).
  function prettyCard(code) {
    const suit = code.slice(-1);
    return code.slice(0, -1) + (SUIT_GLYPH[suit] || suit);
  }

  function isRedSuit(code) { return code.endsWith('H') || code.endsWith('D'); }

  function fullDeck() {
    const deck = [];
    for (const suit of SUITS) for (const rank of RANKS) deck.push(rank + suit);
    return deck;
  }

  Object.assign(MP, { PALETTE, RANKS, SUITS, prettyCard, isRedSuit, fullDeck });
})(window.MP = window.MP || {});
