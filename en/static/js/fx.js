// fx.js – konfetti, toast och små UI-hjälpmedel.
const reduced = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

let toastTimer = null;
export function toast(msg, ms = 2600) {
  const el = document.getElementById('toast');
  if (!el) return;
  el.textContent = msg;
  el.classList.add('show');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.remove('show'), ms);
}

export function confetti(durationMs = 2200) {
  if (reduced) return;
  const canvas = document.getElementById('fx-canvas');
  if (!canvas) return;
  canvas.classList.remove('hidden');
  canvas.classList.add('show');
  const ctx = canvas.getContext('2d');
  canvas.width = window.innerWidth;
  canvas.height = window.innerHeight;
  const colors = ['#e6bf7a', '#d4a450', '#8ef58a', '#f2d49b', '#ffb84d', '#c8ffc0'];
  const parts = [];
  for (let i = 0; i < 90; i++) {
    parts.push({
      x: Math.random() * canvas.width,
      y: -20 - Math.random() * canvas.height * 0.3,
      vx: (Math.random() - 0.5) * 2.4,
      vy: 2 + Math.random() * 3,
      size: 4 + Math.random() * 6,
      rot: Math.random() * Math.PI,
      vr: (Math.random() - 0.5) * 0.2,
      color: colors[i % colors.length],
    });
  }
  const start = performance.now();
  let raf;
  const tick = () => {
    const t = performance.now() - start;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    for (const p of parts) {
      p.x += p.vx; p.y += p.vy; p.rot += p.vr;
      ctx.save();
      ctx.translate(p.x, p.y);
      ctx.rotate(p.rot);
      ctx.fillStyle = p.color;
      ctx.fillRect(-p.size / 2, -p.size / 4, p.size, p.size / 2);
      ctx.restore();
    }
    if (t < durationMs) raf = requestAnimationFrame(tick);
    else {
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      canvas.classList.remove('show');
      canvas.classList.add('hidden');
      cancelAnimationFrame(raf);
    }
  };
  tick();
}

export function celebrate(audio) {
  audio.fanfare();
  confetti();
}

export function shake(el) {
  if (!el) return;
  el.classList.remove('shake');
  void el.offsetWidth;
  el.classList.add('shake');
  setTimeout(() => el.classList.remove('shake'), 500);
}

export function flash(el, cls = 'flash-good', ms = 700) {
  if (!el) return;
  el.classList.remove('flash-good', 'flash-bad');
  void el.offsetWidth;
  el.classList.add(cls);
  setTimeout(() => el.classList.remove(cls), ms);
}

// stars renderar ★/☆.
export function stars(n) {
  let s = '';
  for (let i = 1; i <= 3; i++) s += i <= n ? '★' : '☆';
  return s;
}

// helpLevel läser/sparar hur mycket trädet hjälper.
export function helpLevel() {
  return localStorage.getItem('ht.help') || 'full';
}

export function setHelpLevel(v) {
  localStorage.setItem('ht.help', v);
}

// placeHelpButtons håller hjälpnivå-knapparna där de syns: i kodbokens hörn,
// eller under trädet när kodboken är dold. Utan synligt träd göms de.
export function placeHelpButtons() {
  const slot = document.querySelector('[data-help-slot]');
  const group = document.querySelector('[data-help-level]');
  const tree = document.querySelector('[data-tree-panel]');
  const alphabet = document.querySelector('[data-alphabet]');
  if (!slot || !group || !tree || !alphabet) return;
  (alphabet.classList.contains('hidden') ? tree : slot).appendChild(group);
  slot.classList.toggle('hidden', tree.classList.contains('hidden'));
}

// wireHelpButtons kopplar hjälpnivå-knapparna på en sida till en callback.
export function wireHelpButtons(onChange) {
  const group = document.querySelector('[data-help-level]');
  if (!group) return;
  const buttons = group.querySelectorAll('[data-help]');
  const sync = () => {
    const current = helpLevel();
    buttons.forEach((b) => b.classList.toggle('is-active', b.dataset.help === current));
  };
  buttons.forEach((b) => b.addEventListener('click', () => {
    setHelpLevel(b.dataset.help);
    sync();
    // Trädet (och kameran) reagerar på hjälpnivå-byten.
    window.dispatchEvent(new CustomEvent('ht:helpchange'));
    if (onChange) onChange(helpLevel());
  }));
  sync();
}
