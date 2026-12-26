// sw.js – tjänstearbetare för offline-läge.
//
// Strategi: nätverket först, cachen som reserv. Online är allting alltid
// färskt (viktigt – appen uppdateras ofta). Offline fungerar:
//   * träna morse (app-shell + /api/config cachas, uppdragsresultat
//     köas av appen i localStorage och synkas när uppkopplingen är tillbaka)
//   * läsa sidor som besökts online (cachad HTML)
// Radio och telegram kräver servern och låses i gränssnittet i stället –
// POST offline besvaras här med ett tydligt 503-fel.
const CACHE = 'ht-gast-ff673d643d56';

const PRECACHE = ["/HemligaTelegrafen/","/HemligaTelegrafen/config.json","/HemligaTelegrafen/hemlig/","/HemligaTelegrafen/knack/","/HemligaTelegrafen/manifest.webmanifest","/HemligaTelegrafen/telegram/","/HemligaTelegrafen/trana/","/HemligaTelegrafen/trana/agent/","/HemligaTelegrafen/trana/aspirant/","/HemligaTelegrafen/static/css/app.css","/HemligaTelegrafen/static/css/theme.css","/HemligaTelegrafen/static/img/agent-board-empty.webp","/HemligaTelegrafen/static/img/apple-touch-icon.png","/HemligaTelegrafen/static/img/avatar/dino_agent.png","/HemligaTelegrafen/static/img/avatar/dino_detektiv.png","/HemligaTelegrafen/static/img/avatar/dino_ghost.png","/HemligaTelegrafen/static/img/avatar/dino_spion.png","/HemligaTelegrafen/static/img/avatar/flicka_agent.png","/HemligaTelegrafen/static/img/avatar/flicka_detektiv.png","/HemligaTelegrafen/static/img/avatar/flicka_ghost.png","/HemligaTelegrafen/static/img/avatar/flicka_spion.png","/HemligaTelegrafen/static/img/avatar/grynet_agent.png","/HemligaTelegrafen/static/img/avatar/grynet_detektiv.png","/HemligaTelegrafen/static/img/avatar/grynet_ghost.png","/HemligaTelegrafen/static/img/avatar/grynet_spion.png","/HemligaTelegrafen/static/img/avatar/pojke_agent.png","/HemligaTelegrafen/static/img/avatar/pojke_detektiv.png","/HemligaTelegrafen/static/img/avatar/pojke_ghost.png","/HemligaTelegrafen/static/img/avatar/pojke_spion.png","/HemligaTelegrafen/static/img/avatar/redpanda_agent.png","/HemligaTelegrafen/static/img/avatar/redpanda_detektiv.png","/HemligaTelegrafen/static/img/avatar/redpanda_ghost.png","/HemligaTelegrafen/static/img/avatar/redpanda_spion.png","/HemligaTelegrafen/static/img/bakgrund-hemlig.webp","/HemligaTelegrafen/static/img/bakgrund.jpeg","/HemligaTelegrafen/static/img/favicon.png","/HemligaTelegrafen/static/img/forstoringsglas.webp","/HemligaTelegrafen/static/img/gadget-anteckningsbok.png","/HemligaTelegrafen/static/img/gadget-anteckningsbok.webp","/HemligaTelegrafen/static/img/gadget-ficklampa.png","/HemligaTelegrafen/static/img/gadget-ficklampa.webp","/HemligaTelegrafen/static/img/gadget-handbojor.png","/HemligaTelegrafen/static/img/gadget-handbojor.webp","/HemligaTelegrafen/static/img/gadget-horlurar.png","/HemligaTelegrafen/static/img/gadget-horlurar.webp","/HemligaTelegrafen/static/img/gadget-kikare.png","/HemligaTelegrafen/static/img/gadget-kikare.webp","/HemligaTelegrafen/static/img/gadget-kompass.png","/HemligaTelegrafen/static/img/gadget-kompass.webp","/HemligaTelegrafen/static/img/gadget-losskagg.png","/HemligaTelegrafen/static/img/gadget-losskagg.webp","/HemligaTelegrafen/static/img/gadget-lupp.png","/HemligaTelegrafen/static/img/gadget-lupp.webp","/HemligaTelegrafen/static/img/gadget-morsenyckel.png","/HemligaTelegrafen/static/img/gadget-morsenyckel.webp","/HemligaTelegrafen/static/img/hemlig-av.webp","/HemligaTelegrafen/static/img/hemlig-pa.webp","/HemligaTelegrafen/static/img/icon-192.png","/HemligaTelegrafen/static/img/icon-512.png","/HemligaTelegrafen/static/img/icon-maskable-192.png","/HemligaTelegrafen/static/img/icon-maskable-512.png","/HemligaTelegrafen/static/img/login-plaque.webp","/HemligaTelegrafen/static/img/logo_banner.png","/HemligaTelegrafen/static/img/logo_big.png","/HemligaTelegrafen/static/img/nav_home.png","/HemligaTelegrafen/static/img/nav_inkorg.png","/HemligaTelegrafen/static/img/nav_inkorg_msg.png","/HemligaTelegrafen/static/img/nav_logout.png","/HemligaTelegrafen/static/img/nav_radio.png","/HemligaTelegrafen/static/img/nav_sound.png","/HemligaTelegrafen/static/img/nav_sound_off.png","/HemligaTelegrafen/static/img/nav_trana.png","/HemligaTelegrafen/static/img/nyckel.png","/HemligaTelegrafen/static/img/peg-efterlyst.webp","/HemligaTelegrafen/static/img/peg-forkladnad.webp","/HemligaTelegrafen/static/img/peg-map.webp","/HemligaTelegrafen/static/img/peg-medal1.webp","/HemligaTelegrafen/static/img/peg-medal2.webp","/HemligaTelegrafen/static/img/peg-medal3.webp","/HemligaTelegrafen/static/img/peg-peruk1.webp","/HemligaTelegrafen/static/img/peg-peruk2.webp","/HemligaTelegrafen/static/img/skiva-inre.webp","/HemligaTelegrafen/static/img/skiva-yttre.webp","/HemligaTelegrafen/static/img/stav.webp","/HemligaTelegrafen/static/js/alphabet.js","/HemligaTelegrafen/static/js/app.js","/HemligaTelegrafen/static/js/audio.js","/HemligaTelegrafen/static/js/boot.js","/HemligaTelegrafen/static/js/cipher.js","/HemligaTelegrafen/static/js/ciphertool.js","/HemligaTelegrafen/static/js/config.js","/HemligaTelegrafen/static/js/crack.js","/HemligaTelegrafen/static/js/fx.js","/HemligaTelegrafen/static/js/guest.js","/HemligaTelegrafen/static/js/i18n.js","/HemligaTelegrafen/static/js/keyer.js","/HemligaTelegrafen/static/js/lang.js","/HemligaTelegrafen/static/js/letter.js","/HemligaTelegrafen/static/js/logokey.js","/HemligaTelegrafen/static/js/magnifier.js","/HemligaTelegrafen/static/js/meter.js","/HemligaTelegrafen/static/js/playback.js","/HemligaTelegrafen/static/js/qr.js","/HemligaTelegrafen/static/js/radio.js","/HemligaTelegrafen/static/js/results-queue.js","/HemligaTelegrafen/static/js/secret.js","/HemligaTelegrafen/static/js/share.js","/HemligaTelegrafen/static/js/sw-register.js","/HemligaTelegrafen/static/js/telegram.js","/HemligaTelegrafen/static/js/training.js","/HemligaTelegrafen/static/js/tree.js"];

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
  if (url.pathname === '/HemligaTelegrafen/sw.js') return; // låt arbetaren själv uppdateras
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
      const off = await cache.match('/HemligaTelegrafen/');
      if (off) return off;
    }
    return new Response('', { status: 503, statusText: 'offline' });
  }
}
