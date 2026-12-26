// boot.js – räddar gästens sida när nätet hackar till medan den laddas.
// Ett vanligt skript, inte en modul: det ska fungera även när modulerna inte
// kom fram. Först laddas sidan om en gång av sig själv, sedan visas rutan med
// "Försök igen". Kommer inte ens det här skriptet fram visar app.css rutan
// efter en stund.
(() => {
  const KEY = 'ht.omladdad'; // tas bort av app.js när sidan har startat
  let failed = false;

  function fail() {
    if (failed || document.body?.dataset.ready) return;
    failed = true;
    let again = true;
    try {
      again = sessionStorage.getItem(KEY) !== null;
      sessionStorage.setItem(KEY, '1');
    } catch { /* utan minne: ladda inte om, det kan bli en slinga */ }
    if (again) document.documentElement.dataset.failed = '1';
    else setTimeout(() => location.reload(), 1000);
  }

  // Filer som inte kom fram, och fel innan sidan hunnit starta.
  window.addEventListener('error', (e) => {
    const t = e.target;
    if (t === window || t instanceof HTMLScriptElement || t instanceof HTMLLinkElement && t.rel === 'stylesheet') fail();
  }, true);
  window.addEventListener('unhandledrejection', fail);

  document.addEventListener('DOMContentLoaded', () => {
    const retry = document.querySelector('[data-boot-retry]');
    retry.classList.remove('hidden');
    // reload behåller det som står efter # i adressen: där ligger telegrammet.
    retry.addEventListener('click', () => location.reload());
  });
})();
