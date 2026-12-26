// sw.js – tjänstearbetare för offline-läge.
//
// Strategi: nätverket först, cachen som reserv. Online är allting alltid
// färskt (viktigt – appen uppdateras ofta). Offline fungerar:
//   * träna morse (app-shell + /api/config cachas, uppdragsresultat
//     köas av appen i localStorage och synkas när uppkopplingen är tillbaka)
//   * läsa sidor som besökts online (cachad HTML)
// Radio och telegram kräver servern och låses i gränssnittet i stället –
// POST offline besvaras här med ett tydligt 503-fel.
const CACHE = 'ht-gast-en-4f09026f2961';

const PRECACHE = ["/HemligaTelegrafen/en/","/HemligaTelegrafen/en/config.json","/HemligaTelegrafen/en/hemlig/","/HemligaTelegrafen/en/knack/","/HemligaTelegrafen/en/manifest.webmanifest","/HemligaTelegrafen/en/telegram/","/HemligaTelegrafen/en/trana/","/HemligaTelegrafen/en/trana/agent/","/HemligaTelegrafen/en/trana/aspirant/","/HemligaTelegrafen/en/static/css/app.css","/HemligaTelegrafen/en/static/css/theme.css","/HemligaTelegrafen/en/static/img/agent-board-empty.webp","/HemligaTelegrafen/en/static/img/apple-touch-icon.png","/HemligaTelegrafen/en/static/img/avatar/dino_agent.png","/HemligaTelegrafen/en/static/img/avatar/dino_detektiv.png","/HemligaTelegrafen/en/static/img/avatar/dino_ghost.png","/HemligaTelegrafen/en/static/img/avatar/dino_spion.png","/HemligaTelegrafen/en/static/img/avatar/flicka_agent.png","/HemligaTelegrafen/en/static/img/avatar/flicka_detektiv.png","/HemligaTelegrafen/en/static/img/avatar/flicka_ghost.png","/HemligaTelegrafen/en/static/img/avatar/flicka_spion.png","/HemligaTelegrafen/en/static/img/avatar/grynet_agent.png","/HemligaTelegrafen/en/static/img/avatar/grynet_detektiv.png","/HemligaTelegrafen/en/static/img/avatar/grynet_ghost.png","/HemligaTelegrafen/en/static/img/avatar/grynet_spion.png","/HemligaTelegrafen/en/static/img/avatar/pojke_agent.png","/HemligaTelegrafen/en/static/img/avatar/pojke_detektiv.png","/HemligaTelegrafen/en/static/img/avatar/pojke_ghost.png","/HemligaTelegrafen/en/static/img/avatar/pojke_spion.png","/HemligaTelegrafen/en/static/img/avatar/redpanda_agent.png","/HemligaTelegrafen/en/static/img/avatar/redpanda_detektiv.png","/HemligaTelegrafen/en/static/img/avatar/redpanda_ghost.png","/HemligaTelegrafen/en/static/img/avatar/redpanda_spion.png","/HemligaTelegrafen/en/static/img/bakgrund-hemlig.webp","/HemligaTelegrafen/en/static/img/bakgrund.jpeg","/HemligaTelegrafen/en/static/img/favicon.png","/HemligaTelegrafen/en/static/img/forstoringsglas.webp","/HemligaTelegrafen/en/static/img/gadget-anteckningsbok.png","/HemligaTelegrafen/en/static/img/gadget-anteckningsbok.webp","/HemligaTelegrafen/en/static/img/gadget-ficklampa.png","/HemligaTelegrafen/en/static/img/gadget-ficklampa.webp","/HemligaTelegrafen/en/static/img/gadget-handbojor.png","/HemligaTelegrafen/en/static/img/gadget-handbojor.webp","/HemligaTelegrafen/en/static/img/gadget-horlurar.png","/HemligaTelegrafen/en/static/img/gadget-horlurar.webp","/HemligaTelegrafen/en/static/img/gadget-kikare.png","/HemligaTelegrafen/en/static/img/gadget-kikare.webp","/HemligaTelegrafen/en/static/img/gadget-kompass.png","/HemligaTelegrafen/en/static/img/gadget-kompass.webp","/HemligaTelegrafen/en/static/img/gadget-losskagg.png","/HemligaTelegrafen/en/static/img/gadget-losskagg.webp","/HemligaTelegrafen/en/static/img/gadget-lupp.png","/HemligaTelegrafen/en/static/img/gadget-lupp.webp","/HemligaTelegrafen/en/static/img/gadget-morsenyckel.png","/HemligaTelegrafen/en/static/img/gadget-morsenyckel.webp","/HemligaTelegrafen/en/static/img/hemlig-av.webp","/HemligaTelegrafen/en/static/img/hemlig-pa.webp","/HemligaTelegrafen/en/static/img/icon-192.png","/HemligaTelegrafen/en/static/img/icon-512.png","/HemligaTelegrafen/en/static/img/icon-maskable-192.png","/HemligaTelegrafen/en/static/img/icon-maskable-512.png","/HemligaTelegrafen/en/static/img/login-plaque.webp","/HemligaTelegrafen/en/static/img/logo_banner.png","/HemligaTelegrafen/en/static/img/logo_big.png","/HemligaTelegrafen/en/static/img/nav_home.png","/HemligaTelegrafen/en/static/img/nav_inkorg.png","/HemligaTelegrafen/en/static/img/nav_inkorg_msg.png","/HemligaTelegrafen/en/static/img/nav_logout.png","/HemligaTelegrafen/en/static/img/nav_radio.png","/HemligaTelegrafen/en/static/img/nav_sound.png","/HemligaTelegrafen/en/static/img/nav_sound_off.png","/HemligaTelegrafen/en/static/img/nav_trana.png","/HemligaTelegrafen/en/static/img/nyckel.png","/HemligaTelegrafen/en/static/img/peg-efterlyst.webp","/HemligaTelegrafen/en/static/img/peg-forkladnad.webp","/HemligaTelegrafen/en/static/img/peg-map.webp","/HemligaTelegrafen/en/static/img/peg-medal1.webp","/HemligaTelegrafen/en/static/img/peg-medal2.webp","/HemligaTelegrafen/en/static/img/peg-medal3.webp","/HemligaTelegrafen/en/static/img/peg-peruk1.webp","/HemligaTelegrafen/en/static/img/peg-peruk2.webp","/HemligaTelegrafen/en/static/img/skiva-inre.webp","/HemligaTelegrafen/en/static/img/skiva-yttre.webp","/HemligaTelegrafen/en/static/img/stav.webp","/HemligaTelegrafen/en/static/js/alphabet.js","/HemligaTelegrafen/en/static/js/app.js","/HemligaTelegrafen/en/static/js/audio.js","/HemligaTelegrafen/en/static/js/boot.js","/HemligaTelegrafen/en/static/js/cipher.js","/HemligaTelegrafen/en/static/js/ciphertool.js","/HemligaTelegrafen/en/static/js/config.js","/HemligaTelegrafen/en/static/js/crack.js","/HemligaTelegrafen/en/static/js/fx.js","/HemligaTelegrafen/en/static/js/guest.js","/HemligaTelegrafen/en/static/js/i18n.js","/HemligaTelegrafen/en/static/js/keyer.js","/HemligaTelegrafen/en/static/js/lang.js","/HemligaTelegrafen/en/static/js/letter.js","/HemligaTelegrafen/en/static/js/logokey.js","/HemligaTelegrafen/en/static/js/magnifier.js","/HemligaTelegrafen/en/static/js/meter.js","/HemligaTelegrafen/en/static/js/playback.js","/HemligaTelegrafen/en/static/js/qr.js","/HemligaTelegrafen/en/static/js/radio.js","/HemligaTelegrafen/en/static/js/results-queue.js","/HemligaTelegrafen/en/static/js/secret.js","/HemligaTelegrafen/en/static/js/share.js","/HemligaTelegrafen/en/static/js/sw-register.js","/HemligaTelegrafen/en/static/js/telegram.js","/HemligaTelegrafen/en/static/js/training.js","/HemligaTelegrafen/en/static/js/tree.js"];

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
  if (url.pathname === '/HemligaTelegrafen/en/sw.js') return; // låt arbetaren själv uppdateras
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
      const off = await cache.match('/HemligaTelegrafen/en/');
      if (off) return off;
    }
    return new Response('', { status: 503, statusText: 'offline' });
  }
}
