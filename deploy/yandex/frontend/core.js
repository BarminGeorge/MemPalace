'use strict';
(function (MP) {
  const $ = (id) => document.getElementById(id);
  const goToSetup = () => { location.href = '/setup.html'; };

  function guardBfcache() {
    window.addEventListener('pageshow', (event) => {
      if (event.persisted) goToSetup();
    });
  }

  Object.assign(MP, { $, goToSetup, guardBfcache });
  const footer = document.createElement('footer');
  const label = document.createElement('span');
  label.setAttribute('role', 'status');
  const refresh = document.createElement('button');
  refresh.type = 'button';
  refresh.textContent = 'Check backend';
  footer.append(label, ' ', refresh);
  document.body.append(footer);

  async function showVersion() {
    const front = 'Frontend ' + window.MP_FRONT_VERSION;
    refresh.disabled = true;
    label.textContent = front + ' · Loading backend version…';
    try {
      const response = await fetch('/api/version', { cache: 'no-store' });
      if (!response.ok) throw new Error('Backend version unavailable');
      const backend = await response.json();
      label.textContent = front + ' · Backend ' + backend.version + ' · Replica ' + backend.instance;
    } catch (error) {
      label.textContent = front + ' · Backend version unavailable';
    } finally {
      refresh.disabled = false;
    }
  }

  refresh.addEventListener('click', showVersion);
  showVersion();
})(window.MP = window.MP || {});
