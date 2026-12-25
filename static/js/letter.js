// letter.js – gästens hemliga telegram. Hela telegrammet ligger i länken, efter
// #. Den delen skickar webbläsaren aldrig till någon server, så inget sparas
// någonstans. Det är en lek och ingen kryptering: den som har länken kan läsa.
import { charToCodeMap } from './config.js';
import { encipher } from './cipher.js';

const SEEN = 'ht.telegram';
export const NAME_MAX = 16;

export const normalize = (text) => String(text || '').toUpperCase().trim().split(/\s+/).join(' ');
export const cleanName = (name) => normalize([...String(name || '').toUpperCase()].filter((c) => /[A-ZÅÄÖ0-9 ]/.test(c)).join('')).slice(0, NAME_MAX);

// Fälten är latin1, så å, ä och ö tar en byte var. Det tomma sista fältet
// visar att länken inte har klippts av på vägen.
function pack({ cipher, key, from, avatar, text }) {
  return btoa(['1', cipher, key, from, avatar, text, ''].join('|')).replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '');
}

// check kontrollerar ett telegram och räknar ut den kodade texten och morsen.
function check(cfg, { cipher, key, from, avatar, text }) {
  const codes = charToCodeMap(cfg.radio.full);
  if (!text) throw new Error('Telegrammet är tomt – knappa in något först!');
  if (text.length > cfg.limits.maxSecretLength) throw new Error('Telegrammet är för långt.');
  if ([...text].some((c) => c !== ' ' && !codes.has(c))) throw new Error('Telegrafen kan bara sända tecknen i kodboken.');
  const coded = encipher(cfg.ciphers, cipher, key, text);
  const morse = coded.split(' ').map((w) => [...w].map((c) => codes.get(c)).join(' ')).join(' / ');
  return { cipher, key, from, avatar, text, coded, morse };
}

function unpack(cfg, code) {
  try {
    const parts = atob(code.replaceAll('-', '+').replaceAll('_', '/')).split('|');
    const [version, cipher, key, from, avatar, text, end] = parts;
    if (version !== '1' || parts.length !== 7 || end !== '') return null;
    if (from !== cleanName(from) || !/^([a-z]+_[a-z]+)?$/.test(avatar) || text !== normalize(text)) return null;
    return check(cfg, { cipher, key, from, avatar, text });
  } catch {
    return null;
  }
}

const code = () => location.hash.slice(1);

// Hur långt mottagaren har kommit, tills fliken stängs.
function seen() {
  try {
    const s = JSON.parse(sessionStorage.getItem(SEEN));
    if (s?.code === code()) return s;
  } catch { /* inget sparat */ }
  return { code: code() };
}
function remember(what) {
  try { sessionStorage.setItem(SEEN, JSON.stringify({ ...seen(), ...what })); } catch { /* privat läge */ }
}

export function send(cfg, state, body) {
  const t = check(cfg, { cipher: body.cipher, key: body.key, from: cleanName(body.from), avatar: state.avatar, text: normalize(body.text) });
  if (body.check) return t;
  return { ...t, link: new URL('/HemligaTelegrafen/telegram/#' + pack(t), location.href).href };
}

// Samma svar som servern ger för /api/messages/{id}/….
export function read(cfg, action, body) {
  const t = unpack(cfg, code());
  if (!t) throw new Error('Telegrammet finns inte.');
  switch (action) {
    case 'guess':
      if (normalize(body.text) !== t.coded) return { correct: false };
      // faller igenom
    case 'decode':
      remember({ decoded: true });
      return { correct: true, text: t.coded, morse: t.morse, secret: true };
    case 'hint':
      return { cipher: t.cipher, ...(body.step >= 2 ? { key: t.key } : {}) };
    case 'solve':
      if (!body.giveUp && normalize(body.text).replaceAll(' ', '') !== t.text.replaceAll(' ', '')) return { correct: false };
      remember({ decoded: true, solved: true });
      return { correct: true, text: t.text, cipher: t.cipher, key: t.key };
    default:
      throw new Error('Det går inte som gäst.');
  }
}

// show fyller i telegram- och kodknäckarsidan ur länken.
export function show(cfg, page) {
  window.addEventListener('hashchange', () => location.reload());
  const t = unpack(cfg, code());
  if (!t) {
    const article = document.querySelector('[data-telegram], [data-crack]');
    article.replaceWith(document.querySelector('[data-broken]').content.cloneNode(true));
    return;
  }
  const { decoded, solved } = seen();
  const name = t.from || 'hemlig agent';
  document.querySelectorAll('[data-from]').forEach((el) => { el.textContent = name; });
  document.querySelectorAll('[data-keep-hash]').forEach((a) => a.setAttribute('href', a.getAttribute('href') + location.hash));
  if (page === 'crack') {
    const el = document.querySelector('[data-crack]');
    el.dataset.coded = t.coded;
    el.querySelector('[data-coded-text]').textContent = t.coded;
    if (solved) Object.assign(el.dataset, { plain: t.text, cipher: t.cipher, key: t.key });
    return;
  }
  const el = document.querySelector('[data-telegram]');
  el.dataset.morse = t.morse;
  if (decoded) Object.assign(el.dataset, { decoded: '1', revealed: t.coded, secret: '1' });
  else el.querySelector('[data-guess-feedback]').textContent = 'Du har fått ett hemligt telegram! Tryck på Spela upp.';
  if (t.avatar) {
    const img = document.createElement('img');
    img.src = `/HemligaTelegrafen/static/img/avatar/${t.avatar}.png`;
    img.alt = '';
    img.className = 'msg-avatar';
    el.querySelector('.msg-avatar').replaceWith(img);
  }
}
