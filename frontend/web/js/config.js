'use strict';
// Runtime config from GET /api/config (single fetch, cached).
// Lets the backend — i.e. environment variables — dictate ranges,
// defaults, palette and deck, so the UI never hardcodes them.
// On fetch failure resolves to null and pages keep their HTML/built-in
// fallbacks (the backend will still validate strictly).
(function (MP) {
  let cached = null;
  let failed = false;

  function num(v, fallback) {
    return Number.isInteger(v) ? v : fallback;
  }

  function list(v, fallback) {
    return Array.isArray(v) && v.length > 0 ? v : fallback;
  }

  function str(v, fallback) {
    return typeof v === 'string' && v !== '' ? v : fallback;
  }

  async function getConfig() {
    if (cached || failed) return cached;
    try {
      const res = await fetch('/api/config', { headers: { Accept: 'application/json' } });
      if (!res.ok) throw new Error('config status ' + res.status);
      const raw = await res.json();
      cached = {
        minLength: num(raw.minLength, 3),
        maxLength: num(raw.maxLength, 15),
        minMemorizeSec: num(raw.minMemorizeSec, 3),
        maxMemorizeSec: num(raw.maxMemorizeSec, 120),
        defaultType: str(raw.defaultType, 'numbers'),
        defaultLength: num(raw.defaultLength, 5),
        defaultMemorizeSec: num(raw.defaultMemorizeSec, 10),
        numbersMaxDigits: num(raw.numbersMaxDigits, 2),
        palette: list(raw.palette, MP.PALETTE),
        cardRanks: list(raw.cardRanks, MP.RANKS),
        cardSuits: list(raw.cardSuits, MP.SUITS),
      };
      // Publish as the live source of truth for deck/ui builders.
      MP.PALETTE = cached.palette;
      MP.RANKS = cached.cardRanks;
      MP.SUITS = cached.cardSuits;
      MP.NUM_DIGITS = cached.numbersMaxDigits;
      MP.LIMITS = cached;
      MP.AUTH_PROVIDERS = Array.isArray(raw.authProviders) ? raw.authProviders : [];
    } catch (e) {
      failed = true;
      cached = null;
    }
    return cached;
  }

  Object.assign(MP, { getConfig });
})(window.MP = window.MP || {});
