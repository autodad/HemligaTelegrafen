// ciphertool.js – verktygen för chiffren: chifferskivan, staven, spegeln,
// staketet och kodordet. Samma verktyg visar hur ett meddelande kodas (mode
// 'encode') och används av kodknäckaren (mode 'decode').
import { LETTERS, encode, decode, railOf } from './cipher.js';
import { t } from './i18n.js';

const STEP = 360 / LETTERS.length;
const HELP = {
  caesar: [t('Yttre ringen är ditt meddelande. Bokstaven innanför är den som ska sändas.'), t('Vrid skivan tills texten går att läsa.')],
  skytale: [t('Skriv längs staven, rad för rad. Linda sedan av remsan och läs den uppifrån och ner.'), t('Remsan är lindad runt staven. Ändra tjockleken tills raderna går att läsa.')],
  spegel: [t('Hitta bokstaven och byt den mot den som står mitt emot.'), t('Alfabetet är vikt på mitten. Varje bokstav har bytt plats med den mitt emot.')],
  staket: [t('Skriv i sicksack mellan raderna. Läs sedan en rad i taget.'), t('Ändra antalet rader tills sicksacken går att läsa.')],
  kodord: [t('Kodordets bokstäver bestämmer hur långt varje bokstav flyttas. Mottagaren måste få veta ordet på något hemligt sätt!'), t('Skriv kodordet som ni har kommit överens om.')],
};
const LABEL = { caesar: t('steg'), skytale: t('bokstäver per varv'), staket: t('rader') };

function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined) e.textContent = text;
  return e;
}

// startKey är nyckeln som verktyget börjar med.
export function startKey(cipher, mode) {
  if (cipher.word || !cipher.max) return '';
  if (cipher.id === 'caesar') return mode === 'encode' ? '3' : '0';
  return String(mode === 'encode' ? 3 : cipher.min);
}

export function mountTool(root, cipher, { mode, text, key = startKey(cipher, mode), onChange = () => {} }) {
  const run = mode === 'encode' ? encode : decode;
  const stage = el('div', 'cipher-stage');
  const out = el('p', 'cipher-out');
  out.setAttribute('aria-live', 'polite');
  root.replaceChildren(el('h2', 'panel-title', cipher.name), el('p', 'hint mb-2', HELP[cipher.id][mode === 'encode' ? 0 : 1]));
  const control = controls();
  if (control) root.append(control);
  // Kodknäckaren vill se texten ändras medan verktyget vrids: den står överst.
  const result = [el('p', 'mt-2 text-xs uppercase tracking-widest text-stone-500', mode === 'encode' ? t('Det här ska sändas') : t('Så blir texten')), out];
  root.append(...(mode === 'encode' ? [stage, ...result] : [...result, stage]));

  let wheel = null;
  function setKey(next) {
    if (cipher.id === 'caesar') {
      next = String((Number(next) % LETTERS.length + LETTERS.length) % LETTERS.length);
    } else if (cipher.max && !cipher.word) {
      next = String(Math.min(cipher.max, Math.max(cipher.min, Number(next))));
    }
    key = next;
    draw();
  }

  function controls() {
    if (!cipher.max) return null;
    const row = el('div', 'cipher-control');
    if (cipher.word) {
      const input = el('input', 'input w-full font-mono text-lg uppercase');
      input.maxLength = cipher.max;
      input.placeholder = t('KODORD');
      input.value = key;
      input.autocomplete = 'off';
      input.spellcheck = false;
      input.setAttribute('autocapitalize', 'characters');
      input.setAttribute('aria-label', t('Kodord'));
      input.dataset.keyword = '';
      input.addEventListener('input', () => {
        setKey([...input.value.toUpperCase()].filter((c) => LETTERS.includes(c)).join(''));
      });
      row.append(input);
      return row;
    }
    const btn = (label, sign, delta) => {
      const b = el('button', 'strip-btn', sign);
      b.type = 'button';
      b.setAttribute('aria-label', label);
      b.dataset.keyStep = delta;
      b.addEventListener('click', () => setKey(Number(key) + delta));
      return b;
    };
    const value = el('p', 'min-w-[9rem] text-center text-sm text-stone-300');
    const num = el('b', 'mr-1 text-xl text-brass-200');
    num.dataset.keyValue = '';
    value.append(num, LABEL[cipher.id]);
    row.append(btn(t('Minska'), '−', -1), value, btn(t('Öka'), '+', 1));
    return row;
  }

  function draw() {
    const result = run(cipher.id, key, text);
    const plain = mode === 'encode' ? text : result;
    const num = root.querySelector('[data-key-value]');
    if (num) num.textContent = key;
    out.textContent = result;
    switch (cipher.id) {
      case 'caesar':
        wheel ||= drawWheel();
        wheel.style.transform = `rotate(${-Number(key) * STEP}deg)`;
        stage.replaceChildren(wheel.ownerSVGElement, ...(mode === 'encode' ? [pairs(result)] : []));
        break;
      case 'spegel': stage.replaceChildren(mirror(), pairs(result)); break;
      case 'kodord': stage.replaceChildren(pairs(result, key)); break;
      case 'skytale': stage.replaceChildren(rod([...plain.replaceAll(' ', '')], Number(key))); break;
      default: stage.replaceChildren(fence([...plain.replaceAll(' ', '')], Number(key)));
    }
    onChange({ key, output: result });
  }

  // Varje bokstav för sig: före, (kodordets bokstav) och efter.
  function pairs(result, word) {
    const box = el('div', 'cipher-pairs');
    const from = [...text], to = [...result];
    let nth = 0;
    from.forEach((ch, i) => {
      if (ch === ' ') { box.append(el('span', 'w-3')); return; }
      const tile = el('span', 'cipher-pair');
      tile.append(el('span', 'text-stone-400', ch));
      if (word !== undefined) tile.append(el('i', 'cipher-keychar', word && LETTERS.includes(ch) ? word[nth++ % word.length] : '·'));
      tile.append(el('b', '', to[i]));
      box.append(tile);
    });
    return box;
  }

  function mirror() {
    const box = el('div', 'cipher-mirror');
    const half = Math.ceil(LETTERS.length / 2);
    for (let i = 0; i < half; i++) {
      const col = el('span', 'cipher-mirror-col');
      col.append(el('b', '', LETTERS[i]), el('b', '', LETTERS[LETTERS.length - 1 - i]));
      box.append(col);
    }
    return box;
  }

  function rod(chars, turns) {
    const scroll = el('div', 'overflow-x-auto');
    const stick = el('div', 'rod');
    stick.style.setProperty('--turns', turns);
    const cols = Math.ceil(chars.length / turns);
    for (let c = 0; c < cols; c++) {
      const band = el('div', 'rod-band');
      for (let r = 0; r < turns; r++) band.append(el('span', '', chars[r * cols + c] || ''));
      stick.append(band);
    }
    scroll.append(stick);
    return scroll;
  }

  function fence(chars, rails) {
    const scroll = el('div', 'overflow-x-auto');
    const grid = el('div', 'fence');
    chars.forEach((ch, i) => {
      const post = el('div', 'fence-post');
      for (let r = 0; r < rails; r++) post.append(railOf(i, rails) === r ? el('b', '', ch) : el('span'));
      grid.append(post);
    });
    scroll.append(grid);
    return scroll;
  }

  // Chifferskivan: inre ringen vrids med knapparna eller fingret.
  function drawWheel() {
    const ns = 'http://www.w3.org/2000/svg';
    const make = (tag, attrs, parent, content) => {
      const e = document.createElementNS(ns, tag);
      for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
      if (content) e.textContent = content;
      parent?.append(e);
      return e;
    };
    const svg = make('svg', { viewBox: '-150 -150 300 300', class: 'cipher-wheel', role: 'img', 'aria-label': t('Chifferskiva') });
    const picture = (parent, src, r) => make('image', { href: src, x: -r, y: -r, width: 2 * r, height: 2 * r }, parent);
    // Ett emaljband med ett fält per bokstav; ringarna på bilderna har färre.
    const band = (parent, r, width, cls, textCls) => {
      make('circle', { r, class: `wheel-band ${cls}`, 'stroke-width': width }, parent);
      LETTERS.forEach((ch, i) => {
        const g = make('g', { transform: `rotate(${i * STEP}) translate(0 ${-r})` }, parent);
        const x = r * Math.sin(STEP * Math.PI / 360);
        make('path', { d: `M${x} ${-width / 2} V${width / 2}`, class: 'wheel-line', transform: 'translate(0 1)' }, g);
        make('text', { class: textCls, 'text-anchor': 'middle', 'dominant-baseline': 'central' }, g, ch);
      });
    };
    picture(svg, '/HemligaTelegrafen/en/static/img/skiva-yttre.webp', 148);
    band(svg, 114, 21, 'wheel-plain', 'wheel-plain-text');
    const inner = make('g', { class: 'wheel-inner' }, svg);
    picture(inner, '/HemligaTelegrafen/en/static/img/skiva-inre.webp', 103);
    band(inner, 87, 21, 'wheel-code', 'wheel-code-text');
    make('path', { d: 'M-6 -134 L6 -134 L0 -125 Z', class: 'wheel-mark' }, svg);

    const angle = (e) => {
      const b = svg.getBoundingClientRect();
      return Math.atan2(e.clientY - b.top - b.height / 2, e.clientX - b.left - b.width / 2) * 180 / Math.PI;
    };
    let last = null, turned = 0;
    svg.addEventListener('pointerdown', (e) => { last = angle(e); turned = 0; svg.setPointerCapture(e.pointerId); });
    svg.addEventListener('pointermove', (e) => {
      if (last === null) return;
      const now = angle(e);
      turned += ((now - last + 540) % 360) - 180;
      last = now;
      const steps = Math.trunc(turned / STEP);
      if (steps) { turned -= steps * STEP; setKey(Number(key) - steps); }
    });
    for (const ev of ['pointerup', 'pointercancel']) svg.addEventListener(ev, () => { last = null; });
    return inner;
  }

  draw();
}
