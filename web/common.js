'use strict';
// Shared helpers for the setup -> memorize -> recall -> result flow.
(function (global) {
  const PALETTE = ['red', 'blue', 'green', 'yellow', 'purple', 'orange'];
  const SUIT = { S: '♠', H: '♥', D: '♦', C: '♣' };
  const RANKS = ['2', '3', '4', '5', '6', '7', '8', '9', '10', 'J', 'Q', 'K', 'A'];
  const SUITS = ['S', 'H', 'D', 'C'];

  function save(key, value) {
    try { sessionStorage.setItem(key, JSON.stringify(value)); } catch (e) { /* ignore */ }
  }

  function take(key) {
    let raw = null;
    try { raw = sessionStorage.getItem(key); } catch (e) { return null; }
    if (raw == null) return null;
    try { sessionStorage.removeItem(key); } catch (e) { /* ignore */ }
    try { return JSON.parse(raw); } catch (e) { return null; }
  }

  function clearHandoff() {
    ['mp_memorize', 'mp_recall', 'mp_result', 'mp_settings'].forEach((k) => {
      try { sessionStorage.removeItem(k); } catch (e) { /* ignore */ }
    });
  }

  function goToSetup() { location.href = '/setup.html'; }

  function guardBfcache() {
    window.addEventListener('pageshow', (e) => {
      if (e.persisted) goToSetup();
    });
  }

  function fmtTime(s) { return `0:${String(s).padStart(2, '0')}`; }

  function prettyCard(code) {
    const suit = code.slice(-1);
    return code.slice(0, -1) + (SUIT[suit] || suit);
  }

  function isRedSuit(code) { return code.endsWith('H') || code.endsWith('D'); }

  function fullDeck() {
    const deck = [];
    for (const suit of SUITS) for (const rank of RANKS) deck.push(rank + suit);
    return deck;
  }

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
      el.textContent = kind === 'cards' ? prettyCard(value) : value;
      if (kind === 'cards' && isRedSuit(value)) el.classList.add('red');
    }
    if (mark) el.classList.add(mark);
    return el;
  }

  async function postJSON(url, body) {
    const res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || `request failed (${res.status})`);
    return data;
  }

  global.MP = {
    PALETTE, save, take, clearHandoff, goToSetup, guardBfcache,
    fmtTime, prettyCard, isRedSuit, fullDeck, chip, postJSON,
  };
})(window);
