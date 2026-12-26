// config.js – hämtar den delade morse-konfigurationen från servern.
import { t } from './i18n.js';
let cached = null;

// I gästläget finns inget konto: guest.js svarar i stället för servern.
export const guest = document.body.dataset.guest || '';
const guestAPI = async (url, body) => (await import('./guest.js')).api(url, body);

export async function loadConfig() {
  if (cached) return cached;
  const res = await fetch(guest || '/api/config');
  if (!res.ok) throw new Error(t('Kunde inte hämta konfigurationen'));
  cached = await res.json();
  return cached;
}

export function codeToCharMap(cfg) {
  const m = new Map();
  for (const l of cfg.alphabet.letters) m.set(l.code, l.char);
  return m;
}

export function charToCodeMap(cfg) {
  const m = new Map();
  for (const l of cfg.alphabet.letters) m.set(l.char, l.code);
  return m;
}

export function timingProfile(cfg, key) {
  const p = cfg.timing.profiles[key];
  if (!p) throw new Error('okänd timing: ' + key);
  return p;
}

export function keyerProfile(cfg, key) {
  const p = cfg.timing.keyer[key];
  if (!p) throw new Error('okänd nyckel-timing: ' + key);
  return p;
}

export function levelById(cfg, id) {
  return cfg.levels.find(l => l.id === Number(id)) || null;
}

// parseMorse gör "… / … ." till ord av bokstavskoder.
export function parseMorse(morseStr) {
  return String(morseStr).trim().split(' / ').map(word => word.split(' ').filter(Boolean));
}

// csrfToken läser token från meta-taggen.
export function csrfToken() {
  const el = document.querySelector('meta[name="csrf-token"]');
  return el ? el.content : '';
}

// Nätverksfel ("Failed to fetch" m.fl.) översätts till ett meddelande en
// åttaåring (eller vuxen) förstår: servern nås inte just nu. e.network
// flaggar felet så att anropare kan skilja nätverksfel från serverfel.
const nätverkFel = () => {
  const e = new Error(t('Kontakten med radiorummet bröts – kontrollera att servern körs och försök igen.'));
  e.network = true;
  return e;
};

export async function postJSON(url, body) {
  if (guest) return guestAPI(url, body);
  let res;
  try {
    res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken() },
      body: JSON.stringify(body || {}),
    });
  } catch (err) {
    throw nätverkFel();
  }
  if (res.status === 503) throw nätverkFel(); // tjänstearbetaren: offline
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || t('Något gick fel'));
  return data;
}

export function getJSON(url) {
  if (guest) return guestAPI(url);
  return fetch(url)
    .catch(() => { throw nätverkFel(); })
    .then(res => {
      if (res.status === 503) throw nätverkFel();
      if (!res.ok) throw new Error(t('Kunde inte hämta {0}', url));
      return res.json();
    });
}
