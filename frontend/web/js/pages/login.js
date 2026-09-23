'use strict';
// Login page: shows enabled providers from GET /api/config,
// redirects to the provider; authed users bounce to setup.
(function () {
  async function init() {
    if (new URLSearchParams(location.search).get('error')) {
      document.getElementById('loginErr').hidden = false;
    }
    try {
      const me = await fetch('/api/auth/me', { credentials: 'same-origin' });
      if (me.ok) {
        location.href = '/setup.html';
        return;
      }
    } catch (e) { /* offline: show buttons anyway */ }
    let providers = ['google', 'github'];
    try {
      const res = await fetch('/api/config', { headers: { Accept: 'application/json' } });
      const cfg = await res.json();
      if (Array.isArray(cfg.authProviders)) providers = cfg.authProviders;
    } catch (e) { /* keep defaults */ }
    const google = document.getElementById('btnGoogle');
    const github = document.getElementById('btnGitHub');
    if (!providers.includes('google')) google.hidden = true;
    if (!providers.includes('github')) github.hidden = true;
    google.addEventListener('click', () => { location.href = '/api/auth/login/google'; });
    github.addEventListener('click', () => { location.href = '/api/auth/login/github'; });
  }
  document.addEventListener('DOMContentLoaded', init);
})();
