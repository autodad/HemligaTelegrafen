// sw-register.js – registrerar tjänstearbetaren för offline-läget.
// Kräver säker kontext (https eller localhost); i andra fall tyst.
if ('serviceWorker' in navigator) {
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/HemligaTelegrafen/en/sw.js').catch(() => { /* inget offline-stöd */ });
  });
}
