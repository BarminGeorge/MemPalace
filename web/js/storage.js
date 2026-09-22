'use strict';
// One-time sessionStorage handoff between pages:
// setup -> memorize -> recall -> result. Each step consumes (take)
// the previous payload, so reload/deep-link restarts from setup.
(function (MP) {
  const KEYS = {
    MEMORIZE: 'mp_memorize',
    RECALL: 'mp_recall',
    RESULT: 'mp_result',
    SETTINGS: 'mp_settings',
  };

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
    Object.values(KEYS).forEach((k) => {
      try { sessionStorage.removeItem(k); } catch (e) { /* ignore */ }
    });
  }

  Object.assign(MP, { KEYS, save, take, clearHandoff });
})(window.MP = window.MP || {});
