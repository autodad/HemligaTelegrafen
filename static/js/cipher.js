// cipher.js – chiffren i den hemliga radion. Samma regler som i
// internal/morse/cipher.go; browser-smoke.js jämför de två.
import { letters } from './lang.js';
import { t } from './i18n.js';
export const LETTERS = [...letters]; // språkets alfabet
const N = LETTERS.length;
const squeeze = (text) => [...text.replaceAll(' ', '')];

// Byter bokstäver; siffror och mellanslag står kvar.
function substitute(text, shift) {
  let nth = 0;
  return [...text].map((ch) => {
    const i = LETTERS.indexOf(ch);
    return i < 0 ? ch : LETTERS[(shift(i, nth++) % N + N) % N];
  }).join('');
}

const keyShift = (key, nth) => (key ? LETTERS.indexOf(key[nth % key.length]) : 0);

// Ordningen som bokstäverna läses i: platserna i klartexten, en i taget.
export function skytaleOrder(length, turns) {
  const cols = Math.ceil(length / turns);
  const order = [];
  for (let c = 0; c < cols; c++) for (let i = c; i < length; i += cols) order.push(i);
  return order;
}

export function railOf(i, rails) {
  const row = i % (2 * (rails - 1));
  return row < rails ? row : 2 * (rails - 1) - row;
}

export function railOrder(length, rails) {
  const order = [];
  for (let r = 0; r < rails; r++) for (let i = 0; i < length; i++) if (railOf(i, rails) === r) order.push(i);
  return order;
}

const orderOf = { skytale: skytaleOrder, staket: railOrder };

export function encode(id, key, text) {
  switch (id) {
    case 'caesar': return substitute(text, (i) => i + Number(key));
    case 'spegel': return substitute(text, (i) => N - 1 - i);
    case 'kodord': return substitute(text, (i, nth) => i + keyShift(key, nth));
    default: {
      const chars = squeeze(text);
      return orderOf[id](chars.length, Number(key)).map((i) => chars[i]).join('');
    }
  }
}

// encipher kodar med samma kontroller och feltexter som Encipher på servern.
export function encipher(ciphers, id, key, text) {
  const c = ciphers.find((x) => x.id === id);
  if (!c) throw new Error(t('Välj ett chiffer ur listan.'));
  const inRange = (n) => n >= c.min && n <= c.max;
  const fine = c.word ? inRange(key.length) && [...key].every((ch) => LETTERS.includes(ch))
    : c.max ? /^[1-9][0-9]?$/.test(key) && inRange(Number(key))
      : key === '';
  if (!fine) throw new Error(t('Den nyckeln går inte att använda.'));
  const out = encode(id, key, text);
  if (out.replaceAll(' ', '') === text.replaceAll(' ', '')) {
    throw new Error(t('Chiffret ändrar inte texten – skriv längre eller byt nyckel.'));
  }
  return out;
}

export function decode(id, key, text) {
  switch (id) {
    case 'caesar': return substitute(text, (i) => i - Number(key));
    case 'spegel': return encode(id, key, text);
    case 'kodord': return substitute(text, (i, nth) => i - keyShift(key, nth));
    default: {
      const chars = squeeze(text);
      const out = [];
      orderOf[id](chars.length, Number(key)).forEach((to, from) => { out[to] = chars[from]; });
      return out.join('');
    }
  }
}
