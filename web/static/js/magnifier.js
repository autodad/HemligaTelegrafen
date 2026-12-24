// magnifier.js – förstoringsglaset på Hem. Dra det från platsen under tavlan:
// glaset visar en förstorad kopia av tavlan och agentens avatar och berättar vad
// man tittar på. Släpps det på tavlan eller avataren ligger det kvar, släpps det
// utanför åker det tillbaka.
const ZOOM = 2.6;
const clamp = (v, min, max) => Math.min(max, Math.max(min, v));

export function initMagnifier(audio) {
  const rest = document.querySelector('[data-lens-rest]');
  const board = document.querySelector('[data-board]');
  const hero = document.querySelector('[data-avatar-hero]');
  if (!rest || !board) return;

  const lens = document.createElement('div');
  lens.className = 'lens hidden';
  lens.innerHTML = '<span class="lens-glass"></span><img class="lens-frame" src="/static/img/forstoringsglas.webp" alt="" draggable="false">';
  const glass = lens.querySelector('.lens-glass');
  const label = document.createElement('p');
  label.className = 'lens-label hidden';
  label.setAttribute('role', 'status');
  const layer = document.createElement('div');
  layer.className = 'lens-layer';
  layer.append(lens);
  document.body.append(layer, label);

  const gadgets = [...board.querySelectorAll('[data-gadget]')];
  let copy = null;     // den förstorade tavlan i glaset
  let heroCopy = null; // den förstorade avataren, ovanpå tavlan
  let x = 0, y = 0;    // glasets mitt, i sidans koordinater
  let size = 0;        // glasets diameter
  let grab = null;     // { dx, dy } från fingret till glasets mitt
  let current = null;  // prylen eller avataren under glaset

  const out = () => !lens.classList.contains('hidden');
  const pageRect = (el) => {
    const r = el.getBoundingClientRect();
    return { left: r.left + scrollX, top: r.top + scrollY, width: r.width, height: r.height };
  };
  const boardRect = () => pageRect(board);
  const isOver = (el) => {
    const r = pageRect(el);
    return x >= r.left && x <= r.left + r.width && y >= r.top && y <= r.top + r.height;
  };

  // Avataren kopieras på nytt när man byter den. Den lilla bilden visas tills
  // den stora, som är skarp i glaset, har laddats.
  function copyHero() {
    const el = hero?.firstElementChild?.cloneNode(true);
    if (!el) return;
    el.classList.remove('avatar-pop');
    if (el.tagName === 'IMG') {
      const big = new Image();
      big.onload = () => { el.src = big.src; };
      big.src = el.src.replace(/avatar\/(\w+)\.png$/, 'avatar/stor/$1.webp');
    }
    heroCopy.replaceChildren(el);
  }

  function draw() {
    const b = boardRect();
    lens.style.transform = `translate(${x - size / 2}px, ${y - size / 2}px)`;
    copy.style.width = `${b.width * ZOOM}px`;
    const r = glass.clientWidth / 2;
    copy.style.transform = `translate(${r - (x - b.left) * ZOOM}px, ${r - (y - b.top) * ZOOM}px)`;
    if (heroCopy) {
      const h = pageRect(hero);
      heroCopy.style.transform = `translate(${r - (x - h.left) * ZOOM}px, ${r - (y - h.top) * ZOOM}px) scale(${ZOOM})`;
    }
    describe();
  }

  function describe() {
    const hit = hero && isOver(hero) ? hero : gadgets.find(isOver) || null;
    if (hit === current) return;
    current = hit;
    label.classList.toggle('hidden', !hit);
    if (!hit) return;
    if (hit === hero) {
      label.textContent = `Det här är du, ${hero.dataset.avatarHero}!`;
      audio.tick();
      return;
    }
    const earned = hit.dataset.gadget === '1';
    label.textContent = `${earned ? hit.alt : 'Hemlig pryl'}. ${hit.title}`;
    if (earned) audio.tick();
  }

  function pickUp(px, py) {
    if (!copy) {
      copy = board.cloneNode(true);
      copy.querySelector('[data-logo-key]')?.remove();
      copy.removeAttribute('data-board');
      copy.className = 'lens-copy';
      glass.append(copy);
      if (hero) {
        heroCopy = document.createElement('span');
        heroCopy.className = 'lens-hero';
        glass.append(heroCopy);
        copyHero();
        new MutationObserver(copyHero).observe(hero, { childList: true });
      }
    }
    lens.classList.remove('hidden');
    rest.classList.add('is-out');
    rest.setAttribute('aria-pressed', 'true');
    size = lens.offsetWidth;
    x = px; y = py;
    audio.ensure();
    audio.blipLock();
    draw();
  }

  function putBack() {
    lens.classList.add('hidden');
    label.classList.add('hidden');
    rest.classList.remove('is-out');
    rest.setAttribute('aria-pressed', 'false');
    current = null;
    grab = null;
  }

  const overTarget = () => isOver(board) || (hero !== null && isOver(hero));

  // Utan att dra (ett tryck eller tangentbordet) läggs glaset på första prylen.
  function placeOnBoard() {
    const g = gadgets.find((el) => el.dataset.gadget === '1') || gadgets[0];
    const r = (g || board).getBoundingClientRect();
    pickUp(r.left + scrollX + r.width / 2, r.top + scrollY + r.height / 2);
  }

  let start = null; // var trycket på viloplatsen började
  rest.addEventListener('pointerdown', (e) => {
    if (e.button) return;
    start = { x: e.clientX, y: e.clientY };
    rest.setPointerCapture(e.pointerId);
  });
  rest.addEventListener('pointermove', (e) => {
    if (!start) return;
    if (!grab) {
      if (out() || Math.hypot(e.clientX - start.x, e.clientY - start.y) < 6) return;
      // Fingret håller i skaftet, så glaset hamnar ovanför och syns.
      pickUp(e.pageX, e.pageY);
      grab = { dx: 0, dy: -size * 1.15 };
    }
    moveTo(e);
  });
  const drop = () => {
    if (!grab) return;
    grab = null;
    if (!overTarget()) putBack();
  };
  rest.addEventListener('pointerup', () => {
    if (!start) return;
    start = null;
    if (grab) drop();
    else if (out()) putBack();
    else placeOnBoard();
  });
  rest.addEventListener('pointercancel', () => { start = null; drop(); });

  function moveTo(e) {
    x = clamp(e.pageX + grab.dx, 0, document.documentElement.clientWidth);
    y = Math.max(0, e.pageY + grab.dy);
    draw();
  }
  lens.addEventListener('pointerdown', (e) => {
    if (e.button) return;
    e.preventDefault();
    lens.setPointerCapture(e.pointerId);
    grab = { dx: x - e.pageX, dy: y - e.pageY, sx: e.pageX, sy: e.pageY, moved: false };
  });
  lens.addEventListener('pointermove', (e) => {
    if (!grab) return;
    if (Math.hypot(e.pageX - grab.sx, e.pageY - grab.sy) >= 6) grab.moved = true;
    if (grab.moved) moveTo(e);
  });
  // Ett tryck utan att dra lägger tillbaka glaset (skaftet kan täcka viloplatsen).
  lens.addEventListener('pointerup', () => { if (grab && !grab.moved) putBack(); else drop(); });
  lens.addEventListener('pointercancel', drop);

  // Tangentbord: Enter tar fram och lägger tillbaka, pilarna flyttar.
  rest.addEventListener('click', (e) => {
    if (e.detail === 0) { if (out()) putBack(); else placeOnBoard(); }
  });
  rest.addEventListener('keydown', (e) => {
    const step = { ArrowLeft: [-12, 0], ArrowRight: [12, 0], ArrowUp: [0, -12], ArrowDown: [0, 12] }[e.key];
    if (!out()) return;
    if (e.key === 'Escape') putBack();
    if (!step) return;
    e.preventDefault();
    const b = boardRect();
    x = clamp(x + step[0], b.left, b.left + b.width);
    const h = hero ? pageRect(hero) : b;
    y = clamp(y + step[1], b.top, Math.max(b.top + b.height, h.top + h.height));
    draw();
  });
  window.addEventListener('resize', () => { if (out()) putBack(); });
}
