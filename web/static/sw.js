// sw.js – tjänstearbetare för offline-läge.
//
// Strategi: nätverket först, cachen som reserv. Online är allting alltid
// färskt (viktigt – appen uppdateras ofta). Offline fungerar:
//   * träna morse (app-shell + /api/config cachas, uppdragsresultat
//     köas av appen i localStorage och synkas när uppkopplingen är tillbaka)
//   * läsa sidor som besökts online (cachad HTML)
// Radio och telegram kräver servern och låses i gränssnittet i stället –
// POST offline besvaras här med ett tydligt 503-fel.
const CACHE = 'ht-v2';

const PRECACHE = [
  '/offline',
  '/api/config',
  '/static/css/app.css',
  '/static/css/theme.css',
  '/static/js/app.js',
  '/static/js/boot.js',
  '/static/js/config.js',
  '/static/js/i18n.js',
  '/static/js/lang.js',
  '/static/js/fx.js',
  '/static/js/audio.js',
  '/static/js/keyer.js',
  '/static/js/meter.js',
  '/static/js/playback.js',
  '/static/js/tree.js',
  '/static/js/training.js',
  '/static/js/alphabet.js',
  '/static/js/logokey.js',
  '/static/js/magnifier.js',
  '/static/js/guest.js',
  '/static/js/cipher.js',
  '/static/js/ciphertool.js',
  '/static/js/secret.js',
  '/static/js/crack.js',
  '/static/js/letter.js',
  '/static/js/share.js',
  '/static/js/qr.js',
  '/gast/',
  '/gast/trana/',
  '/gast/hemlig/',
  '/gast/telegram/',
  '/gast/knack/',
  '/gast/config.json',
  '/static/img/bakgrund.jpeg',
  '/static/img/nyckel.png',
  '/static/img/favicon.png',
  '/static/img/logo_banner.png',
  '/static/img/agent-board-empty.webp',
  '/static/img/gadget-lupp.png',
  '/static/img/gadget-lupp.webp',
  '/static/img/gadget-kikare.png',
  '/static/img/gadget-kikare.webp',
  '/static/img/gadget-ficklampa.png',
  '/static/img/gadget-ficklampa.webp',
  '/static/img/gadget-handbojor.png',
  '/static/img/gadget-handbojor.webp',
  '/static/img/gadget-anteckningsbok.png',
  '/static/img/gadget-anteckningsbok.webp',
  '/static/img/gadget-morsenyckel.png',
  '/static/img/gadget-morsenyckel.webp',
  '/static/img/gadget-horlurar.png',
  '/static/img/gadget-horlurar.webp',
  '/static/img/gadget-losskagg.png',
  '/static/img/gadget-losskagg.webp',
  '/static/img/gadget-kompass.png',
  '/static/img/gadget-kompass.webp',
  '/static/img/logo_big.png',
  '/static/img/login-plaque.webp',
  '/static/img/forstoringsglas.webp',
  '/static/img/skiva-yttre.webp',
  '/static/img/skiva-inre.webp',
  '/static/img/stav.webp',
  '/static/img/hemlig-av.webp',
  '/static/img/hemlig-pa.webp',
  '/static/img/bakgrund-hemlig.webp',
  '/static/img/nav_home.png',
  '/static/img/nav_trana.png',
  '/static/img/nav_radio.png',
  '/static/img/nav_inkorg.png',
  '/static/img/nav_sound.png',
  '/static/img/nav_sound_off.png',
  '/static/img/nav_logout.png',
];

self.addEventListener('install', (e) => {
  e.waitUntil((async () => {
    const cache = await caches.open(CACHE);
    await Promise.allSettled(PRECACHE.map((u) => cache.add(u)));
    await self.skipWaiting();
  })());
});

self.addEventListener('activate', (e) => {
  e.waitUntil((async () => {
    const keys = await caches.keys();
    // Bara äldre versioner av den egna cachen: spelet kan ligga på flera språk
    // på samma värd (ht-gast-…, ht-gast-en-…).
    const kind = (k) => k.slice(0, k.lastIndexOf('-'));
    await Promise.all(keys.filter((k) => k !== CACHE && kind(k) === kind(CACHE)).map((k) => caches.delete(k)));
    await self.clients.claim();
  })());
});

self.addEventListener('fetch', (e) => {
  const url = new URL(e.request.url);
  if (url.origin !== self.location.origin) return;
  if (url.pathname === '/sw.js') return; // låt arbetaren själv uppdateras
  // Vuxensidorna sparas aldrig på enheten.
  if (url.pathname.startsWith('/admin') || url.pathname.startsWith('/mod')) return;
  if (e.request.method !== 'GET') {
    // Online: vanligt POST vidare till servern. Offline: tydligt 503-fel
    // (appen kör sitt eget kö-läge för träningens resultat).
    e.respondWith((async () => {
      try {
        return await fetch(e.request);
      } catch (err) {
        return new Response(
          JSON.stringify({ error: 'Ingen kontakt med basstationen – radio och telegram kräver uppkoppling.' }),
          { status: 503, headers: { 'Content-Type': 'application/json; charset=utf-8' } },
        );
      }
    })());
    return;
  }
  e.respondWith(networkFirst(e.request));
});

// networkFirst: online = alltid färskt (och cacha ok-svar för offline);
// offline = cachen, för navigeringar annars sidan /offline.
async function networkFirst(request) {
  const cache = await caches.open(CACHE);
  try {
    const res = await fetch(request);
    if (res && res.ok) cache.put(request, res.clone());
    return res;
  } catch (err) {
    const cached = await cache.match(request);
    if (cached) return cached;
    if (request.mode === 'navigate') {
      const off = await cache.match('/offline');
      if (off) return off;
    }
    return new Response('', { status: 503, statusText: 'offline' });
  }
}
