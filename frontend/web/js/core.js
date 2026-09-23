'use strict';
// MP namespace + DOM / navigation / auth helpers.
// Loaded first on every page (classic script, augments window.MP).
(function (MP) {
  // Shorthand for document.getElementById.
  function $(id) { return document.getElementById(id); }

  function goToSetup() { location.href = '/setup.html'; }
  function goToLogin() { location.href = '/login.html'; }

  // Auth guard: every page except login.html requires a session.
  // Resolves to the user or null (after redirecting to login).
  let authReady = null;
  function requireAuth() {
    if (!authReady) {
      authReady = fetch('/api/auth/me', { credentials: 'same-origin' })
        .then((res) => {
          if (res.status === 401) {
            if (!location.pathname.endsWith('/login.html') && location.pathname !== '/login.html') goToLogin();
            return null;
          }
          if (!res.ok) return null;
          return res.json();
        })
        .catch(() => null);
    }
    return authReady;
  }

  // Renders avatar + name + Logout into #authbar when present.
  function mountAuthBar() {
    const bar = document.getElementById('authbar');
    if (!bar) return;
    requireAuth().then((me) => {
      if (!me) return;
      bar.innerHTML = '';
      if (me.avatar_url) {
        const img = document.createElement('img');
        img.src = me.avatar_url;
        img.alt = '';
        img.width = 24;
        img.height = 24;
        bar.appendChild(img);
      }
      const name = document.createElement('span');
      name.textContent = me.name || me.email || 'Account';
      bar.appendChild(name);
      const btn = document.createElement('button');
      btn.textContent = 'Logout';
      btn.addEventListener('click', async () => {
        try {
          await fetch('/api/auth/logout', { method: 'POST', credentials: 'same-origin' });
        } catch (e) { /* still exit */ }
        try {
          sessionStorage.clear();
        } catch (e) { /* ignore */ }
        goToLogin();
      });
      bar.appendChild(btn);
    });
  }

  // Multi-page flow + sessionStorage handoff break under bfcache:
  // a restored page would show stale state, so restart from setup.
  function guardBfcache() {
    window.addEventListener('pageshow', (e) => {
      if (e.persisted) goToSetup();
    });
  }

  // Auto-guard: non-login pages bounce to login without a session,
  // and mount the auth bar. Login page opts out via its own script.
  if (!location.pathname.endsWith('/login.html') && location.pathname !== '/login.html') {
    document.addEventListener('DOMContentLoaded', () => {
      requireAuth();
      mountAuthBar();
    });
  }

  Object.assign(MP, { $, goToSetup, goToLogin, guardBfcache, requireAuth, mountAuthBar });
})(window.MP = window.MP || {});
