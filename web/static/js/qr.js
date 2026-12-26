// qr.js – ritar en QR-kod (bytes, felrättning M, version 1–20) utan bibliotek.
// Följer ISO/IEC 18004.
import { t } from './i18n.js';
const ECC = [0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26];
const BLOCKS = [0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16];

const alignCount = (v) => (v === 1 ? 0 : Math.floor(v / 7) + 2);

function codewords(v) {
  let bits = (16 * v + 128) * v + 64;
  const a = alignCount(v);
  if (a) bits -= (25 * a - 10) * a - 55;
  if (v >= 7) bits -= 36;
  return bits >> 3;
}

// Räkning i GF(256) för felrättningen.
function mul(a, b) {
  let r = 0;
  for (let i = 7; i >= 0; i--) {
    r = (r << 1) ^ ((r >> 7) * 0x11d);
    if ((b >> i) & 1) r ^= a;
  }
  return r;
}

function remainder(data, degree) {
  const div = Array(degree).fill(0);
  div[degree - 1] = 1;
  for (let i = 0, root = 1; i < degree; i++, root = mul(root, 2)) {
    for (let j = 0; j < degree; j++) div[j] = mul(div[j], root) ^ (div[j + 1] || 0);
  }
  const rem = Array(degree).fill(0);
  for (const b of data) {
    const f = b ^ rem.shift();
    rem.push(0);
    div.forEach((d, i) => { rem[i] ^= mul(d, f); });
  }
  return rem;
}

function encodeData(bytes) {
  let v = 1;
  const room = () => codewords(v) - ECC[v] * BLOCKS[v];
  const countBits = () => (v < 10 ? 8 : 16);
  while (4 + countBits() + 8 * bytes.length > 8 * room()) if (++v >= ECC.length) throw new Error(t('Telegrammet får inte plats i en QR-kod.'));
  const bits = [];
  const push = (value, n) => { for (let i = n - 1; i >= 0; i--) bits.push((value >> i) & 1); };
  push(4, 4);
  push(bytes.length, countBits());
  bytes.forEach((b) => push(b, 8));
  push(0, Math.min(4, 8 * room() - bits.length));
  push(0, (8 - (bits.length % 8)) % 8);
  const data = [];
  for (let i = 0; i < bits.length; i += 8) data.push(parseInt(bits.slice(i, i + 8).join(''), 2));
  for (let pad = 0xec; data.length < room(); pad ^= 0xec ^ 0x11) data.push(pad);

  // Dela upp i block, räkna felrättning och fläta ihop.
  const n = BLOCKS[v], total = codewords(v);
  const short = n - (total % n), len = Math.floor(total / n) - ECC[v];
  const blocks = [];
  for (let i = 0, at = 0; i < n; i++) {
    const size = len + (i < short ? 0 : 1);
    const d = data.slice(at, at += size);
    blocks.push({ d, e: remainder(d, ECC[v]) });
  }
  const out = [];
  for (let i = 0; i <= len; i++) for (const b of blocks) if (i < b.d.length) out.push(b.d[i]);
  for (let i = 0; i < ECC[v]; i++) for (const b of blocks) out.push(b.e[i]);
  return { v, out };
}

const MASKS = [
  (x, y) => (x + y) % 2, (x, y) => y % 2, (x) => x % 3, (x, y) => (x + y) % 3,
  (x, y) => (Math.floor(x / 3) + Math.floor(y / 2)) % 2, (x, y) => ((x * y) % 2) + ((x * y) % 3),
  (x, y) => (((x * y) % 2) + ((x * y) % 3)) % 2, (x, y) => (((x + y) % 2) + ((x * y) % 3)) % 2,
];

// Hur svårläst mönstret är: långa rader, rutor, falska hörn och ojämn svärta.
function penalty(m) {
  const n = m.length;
  let score = 0, dark = 0;
  for (const at of [(a, b) => m[a][b], (a, b) => m[b][a]]) {
    for (let a = 0; a < n; a++) {
      let line = '';
      for (let b = 0; b < n; b++) line += at(a, b);
      for (const run of line.match(/0{5,}|1{5,}/g) || []) score += run.length - 2;
      score += 40 * (line.match(/(?=00001011101|10111010000)/g) || []).length;
    }
  }
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      dark += m[y][x];
      if (x && y && m[y][x] === m[y - 1][x] && m[y][x] === m[y][x - 1] && m[y][x] === m[y - 1][x - 1]) score += 3;
    }
  }
  return score + 10 * Math.floor(Math.abs((dark * 20) / (n * n) - 10));
}

// qrMatrix ger rader av 0 och 1 (1 = svart), utan vit kant.
export function qrMatrix(text) {
  const { v, out } = encodeData([...new TextEncoder().encode(text)]);
  const n = 17 + 4 * v;
  const m = Array.from({ length: n }, () => Array(n).fill(0));
  const fixed = Array.from({ length: n }, () => Array(n).fill(false));
  const set = (x, y, on) => { m[y][x] = on ? 1 : 0; fixed[y][x] = true; };

  for (let i = 0; i < n; i++) { set(6, i, i % 2 === 0); set(i, 6, i % 2 === 0); }
  for (const [cx, cy] of [[3, 3], [n - 4, 3], [3, n - 4]]) {
    for (let dy = -4; dy <= 4; dy++) {
      for (let dx = -4; dx <= 4; dx++) {
        const d = Math.max(Math.abs(dx), Math.abs(dy)), x = cx + dx, y = cy + dy;
        if (x >= 0 && x < n && y >= 0 && y < n) set(x, y, d !== 2 && d !== 4);
      }
    }
  }
  const pos = [];
  if (v > 1) {
    const step = Math.ceil((4 * v + 4) / (2 * alignCount(v) - 2)) * 2;
    for (let p = n - 7; pos.length < alignCount(v) - 1; p -= step) pos.unshift(p);
    pos.unshift(6);
  }
  const last = pos.length - 1;
  pos.forEach((cx, i) => pos.forEach((cy, j) => {
    if ((i === 0 && j === 0) || (i === 0 && j === last) || (i === last && j === 0)) return;
    for (let dy = -2; dy <= 2; dy++) for (let dx = -2; dx <= 2; dx++) set(cx + dx, cy + dy, Math.max(Math.abs(dx), Math.abs(dy)) !== 1);
  }));
  const format = (mask) => {
    let rem = mask;
    for (let i = 0; i < 10; i++) rem = (rem << 1) ^ ((rem >> 9) * 0x537);
    const bits = ((mask << 10) | rem) ^ 0x5412;
    const bit = (i) => (bits >> i) & 1;
    for (let i = 0; i <= 5; i++) set(8, i, bit(i));
    set(8, 7, bit(6)); set(8, 8, bit(7)); set(7, 8, bit(8));
    for (let i = 9; i < 15; i++) set(14 - i, 8, bit(i));
    for (let i = 0; i < 8; i++) set(n - 1 - i, 8, bit(i));
    for (let i = 8; i < 15; i++) set(8, n - 15 + i, bit(i));
    set(8, n - 8, 1);
  };
  format(0);
  if (v >= 7) {
    let rem = v;
    for (let i = 0; i < 12; i++) rem = (rem << 1) ^ ((rem >> 11) * 0x1f25);
    const bits = (v << 12) | rem;
    for (let i = 0; i < 18; i++) {
      const a = n - 11 + (i % 3), b = Math.floor(i / 3);
      set(a, b, (bits >> i) & 1); set(b, a, (bits >> i) & 1);
    }
  }

  // Data i sicksack från nedre högra hörnet.
  let i = 0;
  for (let right = n - 1; right >= 1; right -= 2) {
    if (right === 6) right = 5;
    for (let k = 0; k < n; k++) {
      const y = ((right + 1) & 2) === 0 ? n - 1 - k : k;
      for (const x of [right, right - 1]) {
        if (fixed[y][x] || i >= out.length * 8) continue;
        m[y][x] = (out[i >> 3] >> (7 - (i & 7))) & 1;
        i++;
      }
    }
  }

  const flip = (mask) => m.forEach((row, y) => row.forEach((_, x) => { if (!fixed[y][x] && MASKS[mask](x, y) === 0) row[x] ^= 1; }));
  let best = 0, low = Infinity;
  for (let mask = 0; mask < 8; mask++) {
    flip(mask); format(mask);
    const p = penalty(m);
    if (p < low) { low = p; best = mask; }
    flip(mask);
  }
  flip(best); format(best);
  return m;
}

// qrCanvas ritar koden med den vita kant som läsare behöver.
export function qrCanvas(text, scale = 10) {
  const m = qrMatrix(text), edge = 4;
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = (m.length + 2 * edge) * scale;
  const ctx = canvas.getContext('2d');
  ctx.fillStyle = '#fff';
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  ctx.fillStyle = '#000';
  m.forEach((row, y) => row.forEach((on, x) => { if (on) ctx.fillRect((x + edge) * scale, (y + edge) * scale, scale, scale); }));
  return canvas;
}
