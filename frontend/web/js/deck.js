'use strict';
// Exercise domains: palettes, card codes ("10H", "QS") and deck helpers.
// Card code format: <rank><suit>. Values are defaults — MP.getConfig()
// overwrites MP.PALETTE / MP.RANKS / MP.SUITS from /api/config at runtime,
// and every helper below reads the live MP.* properties (not closed-over
// consts), so no reload/rebuild is needed when the env changes.
(function (MP) {
  MP.PALETTE = MP.PALETTE || ['red', 'blue', 'green', 'yellow', 'purple', 'orange'];
  MP.RANKS = MP.RANKS || ['2', '3', '4', '5', '6', '7', '8', '9', '10', 'J', 'Q', 'K', 'A'];
  MP.SUITS = MP.SUITS || ['S', 'H', 'D', 'C'];
  // Max decimal digits of one numbers answer item (from numbersDomain).
  MP.NUM_DIGITS = MP.NUM_DIGITS || 2;

  const SUIT_GLYPH = { S: '♠', H: '♥', D: '♦', C: '♣' };

  // "10H" -> "10♥" (unknown suits pass through).
  function prettyCard(code) {
    const suit = code.slice(-1);
    return code.slice(0, -1) + (SUIT_GLYPH[suit] || suit);
  }

  function isRedSuit(code) { return code.endsWith('H') || code.endsWith('D'); }

  function fullDeck() {
    const deck = [];
    for (const suit of MP.SUITS) for (const rank of MP.RANKS) deck.push(rank + suit);
    return deck;
  }

  Object.assign(MP, { prettyCard, isRedSuit, fullDeck });
})(window.MP = window.MP || {});
