// app.js – ingångspunkt: ljudknapp, olästa telegram, sidmodul.
import { guest, loadConfig, getJSON, postJSON } from './config.js';
import { AudioEngine } from './audio.js';
import { toast, wireHelpButtons } from './fx.js';
import { initLogoKey } from './logokey.js';
import { initMagnifier } from './magnifier.js';
import { syncResults, queueResult, pendingCount } from './results-queue.js';
import './sw-register.js';
import { t } from './i18n.js';

// Gästens framsteg fylls i först, innan något annat läser sidan.
if (guest) await (await import('./guest.js')).boot();

// Delad audio-instans för hela sidan (exponeras även för tester).
export const audio = new AudioEngine();
window.__htAudio = audio;

// Ljudet får startas efter första användargesten (webbläsarnorm). På
// pekskärm räknas gesten först när fingret släpps.
for (const ev of ['pointerdown', 'pointerup', 'touchend', 'keydown']) {
  document.addEventListener(ev, () => audio.ensure(), { once: false, passive: true });
}

// Ljud av/på – för föräldrar som behöver lugn och ro.
const muteBtn = document.getElementById('btn-mute');
function syncMute() {
  if (!muteBtn) return;
  muteBtn.setAttribute('aria-pressed', audio.muted ? 'true' : 'false');
  muteBtn.setAttribute('aria-label', audio.muted ? t('Sätt på ljudet') : t('Stäng av ljudet'));
  muteBtn.querySelector('[data-nav-sound-img]')
    ?.setAttribute('src', audio.muted ? '/HemligaTelegrafen/en/static/img/nav_sound_off.png' : '/HemligaTelegrafen/en/static/img/nav_sound.png');
}
if (muteBtn) {
  muteBtn.addEventListener('click', () => {
    audio.setMuted(!audio.muted);
    syncMute();
    if (!audio.muted) { audio.ensure(); audio.blipOK(); }
  });
  syncMute();
}

// Fusk-lappen: panel som glider ner under menyn. Den är icke-blockerande –
// nyckeln längst ner förblir tryckbar medan fusk-lappen är öppen (bra för
// nybörjare som vill ha den uppe hela tiden).
const drawerSheet = document.querySelector('[data-drawer]');
if (drawerSheet) {
  const toggles = document.querySelectorAll('[data-drawer-toggle]');
  const nav = document.querySelector('header');
  const controls = document.querySelector('[data-controls]');
  // Placera panelen under menyn och reservera kontrollzonen (nyckeln). På
  // uppdragslistan finns ingen kontrollzon framme – då får panelen hela höjden.
  const sizeDrawer = () => {
    const top = nav ? nav.offsetHeight : 56;
    const reserve = controls ? controls.offsetHeight + 8 : 300;
    drawerSheet.style.setProperty('--drawer-top', `${top}px`);
    drawerSheet.style.maxHeight = `max(240px, calc(100dvh - ${top + reserve}px))`;
  };
  // Startas ett uppdrag med lådan öppen ska den lämna plats för nyckeln.
  if (controls) {
    new ResizeObserver(() => {
      if (drawerSheet.classList.contains('is-open')) sizeDrawer();
    }).observe(controls);
  }
  const setDrawer = (open) => {
    if (open) sizeDrawer();
    drawerSheet.classList.toggle('is-open', open);
    toggles.forEach((t) => t.setAttribute('aria-expanded', open ? 'true' : 'false'));
    document.body.classList.toggle('fusk-open', open);
  };
  toggles.forEach((t) => t.addEventListener('click', () => {
    setDrawer(!drawerSheet.classList.contains('is-open'));
  }));
  const closeBtn = drawerSheet.querySelector('[data-drawer-close]');
  if (closeBtn) closeBtn.addEventListener('click', () => setDrawer(false));
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && drawerSheet.classList.contains('is-open')) setDrawer(false);
  });
}

// Bekräftelse för destruktiva knappar (t.ex. "Ta bort" i /admin): klicket
// avbryts om man inte bekräftar i dialogrutan. Ren HTML-form submit –
// inget skript behövs för själva borttagningen.
document.addEventListener('click', (e) => {
  const btn = e.target.closest('[data-confirm]');
  if (btn && !window.confirm(btn.dataset.confirm)) {
    e.preventDefault();
    e.stopImmediatePropagation();
  }
}, true);

// Avatar-väljaren på Hem: dold tills man trycker på sitt agentnamn
// (eller på krysset i panelen för att stänga).
const avatarToggle = document.querySelector('[data-avatar-toggle]');
const avatarPanel = document.querySelector('[data-avatar-panel]');
const reducedMotion = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const setAvatarOpen = (open) => {
  if (!avatarPanel) return;
  avatarPanel.classList.toggle('hidden', !open);
  if (avatarToggle) avatarToggle.setAttribute('aria-expanded', open ? 'true' : 'false');
  if (open) avatarPanel.scrollIntoView({ behavior: reducedMotion ? 'auto' : 'smooth', block: 'nearest' });
};
if (avatarToggle && avatarPanel) {
  avatarToggle.addEventListener('click', () => setAvatarOpen(avatarPanel.classList.contains('hidden')));
  avatarPanel.querySelector('[data-avatar-close]')?.addEventListener('click', () => setAvatarOpen(false));
}

// Avatar-väljaren på Hem – sparar valet och uppdaterar gränssnittet direkt.
const avatarPicker = document.querySelector('[data-avatar-picker]');
if (avatarPicker) {
  const avatarPreview = document.querySelector('[data-avatar-preview]');
  avatarPicker.addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-avatar]');
    if (!btn || btn.dataset.busy) return;
    btn.dataset.busy = '1';
    try {
      await postJSON('/api/settings/avatar', { avatar: btn.dataset.avatar });
      avatarPicker.querySelectorAll('[data-avatar]').forEach((b) => {
        const active = b === btn;
        b.classList.toggle('avatar-active', active);
        b.setAttribute('aria-pressed', active ? 'true' : 'false');
      });
      if (avatarPreview) {
        const img = document.createElement('img');
        img.src = `/HemligaTelegrafen/en/static/img/avatar/${btn.dataset.avatar}.png`;
        img.alt = t('Din avatar');
        img.className = 'msg-avatar avatar-big';
        avatarPreview.replaceChildren(img);
      }
      // Stor-avataren i huvudet på Hem uppdateras direkt (annars blir den
      // gammal tills nästa omladdning).
      const heroAvatar = document.querySelector('[data-avatar-hero]');
      if (heroAvatar) {
        const heroImg = document.createElement('img');
        heroImg.src = `/HemligaTelegrafen/en/static/img/avatar/${btn.dataset.avatar}.png`;
        heroImg.alt = '';
        heroImg.className = 'msg-avatar avatar-hero';
        if (!reducedMotion) heroImg.classList.add('avatar-pop');
        heroAvatar.replaceChildren(heroImg);
      }
      audio.blipOK();
      toast(t('Avatar vald! 🕵️'));
    } catch (err) {
      toast(err.message);
    } finally {
      delete btn.dataset.busy;
    }
  });
}

// Svårighetsknappen vid agentnamnet öppnar valen i en ruta.
const diffDialog = document.querySelector('[data-diff-dialog]');
document.querySelector('[data-diff-open]')?.addEventListener('click', () => diffDialog.showModal());
diffDialog?.addEventListener('click', (e) => { if (e.target === diffDialog) diffDialog.close(); });

// Svårighetsgradsväljaren på Hem – sparar per agent och laddar om sidan.
document.querySelectorAll('[data-set-difficulty]').forEach((b) => b.addEventListener('click', async () => {
  if (b.dataset.busy) return;
  b.dataset.busy = '1';
  try {
    await postJSON('/api/settings/difficulty', { difficulty: b.dataset.setDifficulty });
    toast(t('Svårighetsgrad sparad!'));
    setTimeout(() => location.reload(), 350);
  } catch (e) {
    toast(e.message);
    delete b.dataset.busy;
  }
}));

// Oläst-lampan uppdateras med jämna mellanrum (pausas när fliken är dold).
async function pollUnread() {
  if (document.visibilityState !== 'visible') return;
  try {
    const data = await getJSON('/api/inbox/unread');
    const lamp = document.querySelector('[data-nav-lamp]');
    const count = document.querySelector('[data-nav-count]');
    if (count) {
      count.textContent = String(data.count);
      count.classList.toggle('hidden', !(data.count > 0));
    }
    if (lamp) lamp.classList.toggle('lamp-on', data.count > 0);
    const inkorgImg = document.querySelector('[data-nav-inkorg-img]');
    if (inkorgImg) {
      const want = data.count > 0 ? '/HemligaTelegrafen/en/static/img/nav_inkorg_msg.png' : '/HemligaTelegrafen/en/static/img/nav_inkorg.png';
      if (inkorgImg.getAttribute('src') !== want) inkorgImg.setAttribute('src', want);
    }
  } catch (e) { /* tyst – polling får försöka igen */ }
}
if (document.body.dataset.page !== 'login' && !guest) {
  setInterval(pollUnread, 15000);
}

// Rensa knappfokus så mellanslag alltid styrs av telegrafnyckeln.
document.addEventListener('click', (e) => {
  const b = e.target.closest && e.target.closest('button');
  if (b && document.querySelector('[data-keyer]')) b.blur();
});

const page = document.body.dataset.page;

initLogoKey(audio);
initMagnifier(audio);

if (page === 'login') {
  // Inget extra.
} else {
  wireHelpButtons();
  try {
    const cfg = await loadConfig();
    if (page === 'training') {
      const mod = await import('./training.js');
      mod.init(cfg, audio);
    } else if (page === 'radio') {
      const mod = await import('./radio.js');
      mod.init(cfg, audio);
    } else if (page === 'telegram') {
      const mod = await import('./telegram.js');
      mod.init(cfg, audio);
    } else if (page === 'secret') {
      const mod = await import('./secret.js');
      mod.init(cfg, audio);
    } else if (page === 'crack') {
      const mod = await import('./crack.js');
      await mod.init(cfg, audio);
    }
  } catch (err) {
    if (guest) throw err; // boot.js laddar om eller visar "Försök igen"
    console.error(err);
    toast(t('Något gick fel när sidan startade.'));
  }
}
// Gästens sida visas först nu, när knapparna svarar.
if (guest) {
  document.body.dataset.ready = '1';
  try { sessionStorage.removeItem('ht.omladdad'); } catch { /* privat läge */ }
}

// ---- Offline-läge ----
// Radio och telegram kräver servern; träna morse funkar offline
// (tjänstearbetaren cachar appen och resultatkön synkas automatiskt).
const offlineNote = document.createElement('div');
offlineNote.className = 'offline-note hidden';
offlineNote.setAttribute('role', 'status');
offlineNote.textContent =
  t('📡 Ingen kontakt med basstationen – radio och telegram kräver uppkoppling. Träna morse funkar offline!');
document.getElementById('main')?.prepend(offlineNote);

function updateOfflineState() {
  const offline = !navigator.onLine;
  const relevant = !guest && ['radio', 'inbox', 'telegram', 'secret', 'crack'].includes(page);
  offlineNote.classList.toggle('hidden', !(offline && relevant));
  if (page === 'radio') {
    document.querySelector('[data-send]') && (document.querySelector('[data-send]').disabled = offline);
  }
  if (!offline && !guest) {
    syncResults().then((n) => {
      if (n > 0) toast(n === 1 ? t('Ett sparat resultat har synkats!') : t('{0} sparade resultat har synkats!', n));
    }).catch(() => {});
  }
}
window.addEventListener('online', updateOfflineState);
window.addEventListener('offline', updateOfflineState);
document.addEventListener('visibilitychange', () => {
  if (document.visibilityState === 'visible') updateOfflineState();
});
updateOfflineState();
// Testkrok: manuell synk av resultatkön (används av probeskript).
window.__htSync = syncResults;
window.__htQueue = { queue: queueResult, count: pendingCount, sync: syncResults };
