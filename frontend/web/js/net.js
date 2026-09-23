'use strict';
// Thin fetch wrapper for the JSON API. Throws Error(message) on HTTP errors.
(function (MP) {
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

  Object.assign(MP, { postJSON });
})(window.MP = window.MP || {});
