// letter.js – gästens hemliga telegram. Hela telegrammet ligger i länken, efter
// #. Den delen skickar webbläsaren aldrig till någon server, så inget sparas
// någonstans. Det är en lek och ingen kryptering: den som har länken kan läsa.
import { charToCodeMap } from './config.js';
import { LETTERS, encipher } from './cipher.js';
import { t } from './i18n.js';

const SEEN = 'ht.telegram';
export const NAME_MAX = 16;

export const normalize = (text) => String(text || '').toUpperCase().trim().split(/\s+/).join(' ');
export const cleanName = (name) => normalize([...String(name || '').toUpperCase()].filter((c) => LETTERS.includes(c) || /[0-9 ]/.test(c)).join('')).slice(0, NAME_MAX);

// Version 1 är latin1, så å, ä och ö tar en byte var. Bokstäver utanför latin1
// (till exempel polska) ger version 2, som är utf-8. Det tomma sista fältet
// visar att länken inte har klippts av på vägen.
const toBytes = (s) => String.fromCharCode(...new TextEncoder().encode(s));
const fromBytes = (s) => new TextDecoder('utf-8', { fatal: true }).decode(Uint8Array.from(s, (c) => c.charCodeAt(0)));

function pack({ cipher, key, from, avatar, text }) {
  const fields = [cipher, key, from, avatar, text, ''].join('|');
  const latin1 = [...fields].every((c) => c.charCodeAt(0) < 256);
  return btoa(latin1 ? '1|' + fields : toBytes('2|' + fields)).replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '');
}

// check kontrollerar ett telegram och räknar ut den kodade texten och morsen.
function check(cfg, { cipher, key, from, avatar, text }) {
  const codes = charToCodeMap(cfg.radio.full);
  if (!text) throw new Error(t('Telegrammet är tomt – knappa in något först!'));
  if (text.length > cfg.limits.maxSecretLength) throw new Error(t('Telegrammet är för långt.'));
  if ([...text].some((c) => c !== ' ' && !codes.has(c))) throw new Error(t('Telegrafen kan bara sända tecknen i kodboken.'));
  const coded = encipher(cfg.ciphers, cipher, key, text);
  const morse = coded.split(' ').map((w) => [...w].map((c) => codes.get(c)).join(' ')).join(' / ');
  return { cipher, key, from, avatar, text, coded, morse };
}

function unpack(cfg, code) {
  try {
    const raw = atob(code.replaceAll('-', '+').replaceAll('_', '/'));
    const parts = (raw.startsWith('2|') ? fromBytes(raw) : raw).split('|');
    const [version, cipher, key, from, avatar, text, end] = parts;
    if (!['1', '2'].includes(version) || parts.length !== 7 || end !== '') return null;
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
  const msg = check(cfg, { cipher: body.cipher, key: body.key, from: cleanName(body.from), avatar: state.avatar, text: normalize(body.text) });
  if (body.check) return msg;
  return { ...msg, link: new URL('/HemligaTelegrafen/en/telegram/#' + pack(msg), location.href).href };
}

// Samma svar som servern ger för /api/messages/{id}/….
export function read(cfg, action, body) {
  const msg = unpack(cfg, code());
  if (!msg) throw new Error(t('Telegrammet finns inte.'));
  switch (action) {
    case 'guess':
      if (normalize(body.text) !== msg.coded) return { correct: false };
      // faller igenom
    case 'decode':
      remember({ decoded: true });
      return { correct: true, text: msg.coded, morse: msg.morse, secret: true };
    case 'hint':
      return { cipher: msg.cipher, ...(body.step >= 2 ? { key: msg.key } : {}) };
    case 'solve':
      if (!body.giveUp && normalize(body.text).replaceAll(' ', '') !== msg.text.replaceAll(' ', '')) return { correct: false };
      remember({ decoded: true, solved: true });
      return { correct: true, text: msg.text, cipher: msg.cipher, key: msg.key };
    default:
      throw new Error(t('Det går inte som gäst.'));
  }
}

// show fyller i telegram- och kodknäckarsidan ur länken.
export function show(cfg, page) {
  window.addEventListener('hashchange', () => location.reload());
  const msg = unpack(cfg, code());
  if (!msg) {
    const article = document.querySelector('[data-telegram], [data-crack]');
    article.replaceWith(document.querySelector('[data-broken]').content.cloneNode(true));
    return;
  }
  const { decoded, solved } = seen();
  const name = msg.from || t('hemlig agent');
  document.querySelectorAll('[data-from]').forEach((el) => { el.textContent = name; });
  document.querySelectorAll('[data-keep-hash]').forEach((a) => a.setAttribute('href', a.getAttribute('href') + location.hash));
  if (page === 'crack') {
    const el = document.querySelector('[data-crack]');
    el.dataset.coded = msg.coded;
    el.querySelector('[data-coded-text]').textContent = msg.coded;
    if (solved) Object.assign(el.dataset, { plain: msg.text, cipher: msg.cipher, key: msg.key });
    return;
  }
  const el = document.querySelector('[data-telegram]');
  el.dataset.morse = msg.morse;
  if (decoded) Object.assign(el.dataset, { decoded: '1', revealed: msg.coded, secret: '1' });
  else el.querySelector('[data-guess-feedback]').textContent = t('Du har fått ett hemligt telegram! Tryck på Spela upp.');
  if (msg.avatar) {
    const img = document.createElement('img');
    img.src = `/HemligaTelegrafen/en/static/img/avatar/${msg.avatar}.png`;
    img.alt = '';
    img.className = 'msg-avatar';
    el.querySelector('.msg-avatar').replaceWith(img);
  }
}
