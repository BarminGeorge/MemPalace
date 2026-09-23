'use strict';
// Thin fetch wrapper for the JSON API. Throws Error(message) on HTTP errors.
// Cookies (mp_session) ride along via credentials:same-origin; on 401 the
// caller (or MP.requireAuth guard) redirects to /login.html.
(function (MP) {
  async function postJSON(url, body) {
    const res = await fetch(url, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    if (res.status === 401) {
      if (!url.includes('/api/auth/')) location.href = '/login.html';
      throw new Error('unauthorized');
    }
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || `request failed (${res.status})`);
    return data;
  }

  async function getJSON(url) {
    const res = await fetch(url, {
      credentials: 'same-origin',
      headers: { Accept: 'application/json' },
    });
    if (res.status === 401) {
      location.href = '/login.html';
      throw new Error('unauthorized');
    }
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || `request failed (${res.status})`);
    return data;
  }

  Object.assign(MP, { postJSON, getJSON });
})(window.MP = window.MP || {});
