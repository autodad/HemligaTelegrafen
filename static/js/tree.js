// tree.js – det interaktiva binärträdet i SVG med en mjuk "kamera".
// Pricken går vänster/ner, strecket höger/ner. highlightStep lyser upp
// gren för gren i realtid när kod spelas upp. På smala skärmar panorerar
// kameran (CSS-transform) så att den aktiva noden alltid syns – i stället
// för en horisontell scrolllist.
import { helpLevel } from './fx.js';
import { t } from './i18n.js';

const SPACING = 46;   // px per lövplats
const ROW = 60;       // px per djupnivå
const TOP = 24;       // luft ovanför första och under sista raden
const RADIUS = 18;
// Synlig koordinatbredd när kameran följer med: minst så att E och T ryms
// i viloläge, och mer på bredare skärmar så att trädet inte växer på höjden.
const NARROW_WINDOW = 420;
const CAMERA_ZOOM = 1.3;
const FIT_WIDTH = 620;     // över denna bredd visas hela trädet (skrivbord)

const clamp = (v, min, max) => Math.min(max, Math.max(min, v));

export class MorseTree {
  constructor(container, rootNode) {
    this.container = container;
    this._seq = 0;           // token som avbryter pågående blink
    this.setRoot(rootNode);
    this._onResize = () => this.refreshCamera();
    // Hjälpnivåbyte: nollställ tändning direkt, så att valet "Proffs"
    // syns ögonblickligt (inga kvarvarande slutnoder från föregående läge).
    this._onHelpChange = () => this.reset();
    window.addEventListener('resize', this._onResize);
    window.addEventListener('ht:helpchange', this._onHelpChange);
  }

  // setRoot ritar ett annat träd på samma plats (nivå 8 har ett eget).
  setRoot(rootNode) {
    if (this.root === rootNode) return;
    this._seq++;
    this.root = rootNode;
    this.nodes = new Map(); // kod -> nodobjekt (med _x/_y/_el)
    this.edges = new Map(); // barnkod -> {line, label}
    this._maxDepth = this._depth(rootNode, 0);
    this._layout();
    this._collect(this.root, 0, '');
    this._build();
    this.currentPath = null; // aktiv bokstavs kod
    this._activeCode = null; // kod för noden kameran siktar på
    this.refreshCamera();
  }

  _depth(node, d) {
    if (!node) return d - 1;
    return Math.max(this._depth(node.left, d + 1), this._depth(node.right, d + 1));
  }

  _layout() {
    // Med fem rader (siffrorna) skulle det finnas 32 lövplatser, de flesta
    // tomma. Då får bara löven som finns varsin plats, så trädet blir smalt.
    if (this._maxDepth > 4) return this._layoutCompact();
    const slots = 2 ** this._maxDepth;
    const place = (node, depth, slotStart, slotSpan) => {
      if (!node.left && !node.right) {
        node._x = (slotStart + slotSpan / 2) * SPACING;
      } else {
        const half = slotSpan / 2;
        let lx = null, rx = null;
        if (node.left) { place(node.left, depth + 1, slotStart, half); lx = node.left._x; }
        if (node.right) { place(node.right, depth + 1, slotStart + half, half); rx = node.right._x; }
        node._x = (lx !== null && rx !== null) ? (lx + rx) / 2 : (lx !== null ? lx : rx);
      }
      // Startnoden är bara en utgångspunkt: den delar rad med E och T.
      node._y = TOP + Math.max(0, depth - 1) * ROW;
    };
    place(this.root, 0, 0, slots);
    this.width = slots * SPACING;
    this.height = 2 * TOP + (this._maxDepth - 1) * ROW;
  }

  _layoutCompact() {
    let leaves = 0;
    const place = (node, depth) => {
      const kids = [node.left, node.right].filter(Boolean);
      kids.forEach((k) => place(k, depth + 1));
      node._x = kids.length
        ? kids.reduce((sum, k) => sum + k._x, 0) / kids.length
        : (leaves++ + 0.5) * SPACING;
      node._y = TOP + Math.max(0, depth - 1) * ROW;
    };
    place(this.root, 0);
    this.width = leaves * SPACING;
    this.height = 2 * TOP + (this._maxDepth - 1) * ROW;
  }

  _collect(node, depth, code) {
    if (!node) return;
    this.nodes.set(code, node);
    if (node.left) this._collect(node.left, depth + 1, code + '.');
    if (node.right) this._collect(node.right, depth + 1, code + '-');
  }

  _build() {
    const NS = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(NS, 'svg');
    svg.setAttribute('viewBox', `0 0 ${this.width} ${this.height}`);
    svg.setAttribute('class', 'tree-svg');
    svg.setAttribute('role', 'img');
    svg.setAttribute('aria-label', t('Avkodningsträd för morsekod'));

    // Kameran: alla grenar och noder ligger i en grupp som glider i CSS.
    const camera = document.createElementNS(NS, 'g');
    camera.setAttribute('class', 'tree-camera');

    const edgeG = document.createElementNS(NS, 'g');
    const nodeG = document.createElementNS(NS, 'g');
    // Kantetiketter: liten prick/streck vid kanten.
    for (const [code, node] of this.nodes) {
      if (!code) continue;
      const parent = this.nodes.get(code.slice(0, -1));
      const line = document.createElementNS(NS, 'line');
      line.setAttribute('x1', parent._x); line.setAttribute('y1', parent._y);
      line.setAttribute('x2', node._x); line.setAttribute('y2', node._y);
      line.setAttribute('class', 'tree-edge');
      edgeG.appendChild(line);
      const label = document.createElementNS(NS, 'text');
      label.setAttribute('x', (parent._x + node._x) / 2);
      label.setAttribute('y', (parent._y + node._y) / 2 + 4);
      label.setAttribute('text-anchor', 'middle');
      label.setAttribute('class', 'tree-edge-label');
      label.textContent = code.endsWith('.') ? '·' : '–';
      edgeG.appendChild(label);
      this.edges.set(code, { line, label });
    }
    for (const [code, node] of this.nodes) {
      const g = document.createElementNS(NS, 'g');
      g.setAttribute('transform', `translate(${node._x},${node._y})`);
      g.setAttribute('class', 'tree-node');
      const circle = document.createElementNS(NS, 'circle');
      circle.setAttribute('r', RADIUS);
      g.appendChild(circle);
      if (node.char) {
        const text = document.createElementNS(NS, 'text');
        text.setAttribute('text-anchor', 'middle');
        text.setAttribute('dy', 6);
        text.textContent = node.char;
        g.appendChild(text);
        node._text = text;
      }
      nodeG.appendChild(g);
      node._el = g;
      node._circle = circle;
    }
    // Rubriken ligger i tomrummet mellan trädets två halvor.
    const title = document.createElementNS(NS, 'text');
    title.setAttribute('x', this.root._x);
    title.setAttribute('y', this.root._y + RADIUS + 17);
    title.setAttribute('text-anchor', 'middle');
    title.setAttribute('class', 'tree-title');
    title.textContent = t('Avkodningsträdet');
    camera.appendChild(title);
    camera.appendChild(edgeG);
    camera.appendChild(nodeG);
    svg.appendChild(camera);
    this.container.innerHTML = '';
    this.container.appendChild(svg);
    this.svg = svg;
    this.camera = camera;
  }

  // --- Kameran ---
  // Hela trädet visas när containern är bred nog (skrivbord) eller när
  // hjälpnivån "Hela trädet" är vald; annars följer kameran aktiva noden.
  _fitsWholeTree() {
    return (this.container.clientWidth || 0) >= FIT_WIDTH;
  }

  refreshCamera() {
    if (!this.svg || !this.camera) return;
    const fullView = this._fitsWholeTree() || helpLevel() === 'full';
    let tx = 0;
    if (fullView) {
      this.svg.setAttribute('viewBox', `0 0 ${this.width} ${this.height}`);
    } else {
      const visW = Math.min(this.width,
        Math.max(NARROW_WINDOW, (this.container.clientWidth || 0) * CAMERA_ZOOM));
      this.svg.setAttribute('viewBox', `0 0 ${visW} ${this.height}`);
      // Aktiva noden (eller roten) centreras i fönstret, clampad till
      // trädets gränser så kameran aldrig panorerar utanför.
      const node = (this._activeCode && this.nodes.get(this._activeCode)) || this.nodes.get('');
      if (node) {
        tx = clamp(node._x - visW / 2, 0, Math.max(0, this.width - visW));
      }
    }
    this.camera.style.transform = `translate(${-tx}px, 0)`;
  }

  _focusNode(code) {
    this._activeCode = code;
    this.refreshCamera();
  }

  reset() {
    this._seq++; // pågående blink avbryts
    for (const [, e] of this.edges) { e.line.classList.remove('is-active'); e.label.classList.remove('is-active'); }
    for (const [, n] of this.nodes) { n._el.classList.remove('is-lit', 'is-final', 'is-flash'); }
    this.currentPath = null;
    this._activeCode = null;
    // Ingen aktiv nod: centrera roten (eller visa hela trädet på bred skärm).
    this.refreshCamera();
  }

  // highlightStep tänder kanten fram till steg k+1 i aktuell bokstav.
  highlightStep(k, symbol) {
    if (!this.currentPath) return;
    const code = this.currentPath.slice(0, k + 1);
    const e = this.edges.get(code);
    if (e) { e.line.classList.add('is-active'); e.label.classList.add('is-active'); }
    this._focusNode(code);
  }

  // litNode tänder noden efter steg k (tonens slut).
  litNode(k) {
    if (!this.currentPath) return;
    const code = this.currentPath.slice(0, k + 1);
    const n = this.nodes.get(code);
    if (n) n._el.classList.add('is-lit');
  }

  beginLetter(code) {
    // Rensar förra bokstavens spår och siktar kameran på första noden.
    this._seq++; // en pågående kodboks-blink avbryts av uppdraget
    this.reset();
    this.currentPath = code;
    this._activeCode = code.slice(0, 1) || null;
    this.refreshCamera();
  }

  // _retrigger startar om en CSS-animation på ett SVG-element: klassen
  // tas bort, ett forcerat reflow läses in och klassen läggs till igen.
  // Utan detta startar inte animationen om när noden redan hade den.
  _retrigger(el, cls) {
    el.classList.remove(cls);
    void el.getBoundingClientRect();
    el.classList.add(cls);
  }

  showFinal(code) {
    const n = this.nodes.get(code);
    if (n) {
      // Tidigare slutnoder vilar nu (is-lit) i stället för att pulsera vidare:
      // bara aktuell bokstav pulserar. Tillsammans med is-flash-blixten nedan
      // syns det tydligt när EN bokstav aktiveras igen (t.ex. "Sista noden"-
      // läget, där noder annars bara ligger kvar tända).
      for (const [, other] of this.nodes) {
        if (other !== n && other._el.classList.contains('is-final')) {
          other._el.classList.remove('is-final');
          other._el.classList.add('is-lit');
        }
      }
      n._el.classList.add('is-final');
      if (n._text) n._el.classList.add('has-char');
      // Färsk blixt VARJE gång – även när noden redan var slutnod.
      this._retrigger(n._el, 'is-flash');
    }
    this._focusNode(code);
  }

  // flashLetter animerar hela koden snabbt (utan ljud) – används när man
  // trycker på ett kort i kodboken så att bokstavens väg tänds i trädet.
  // Stegen kan avbrytas: en ny blink eller uppdragets nästa bokstav
  // (reset/beginLetter ökar _seq) stoppar kvarvarande timersteg.
  flashLetter(code, msPerStep = 260) {
    this.reset();
    this.currentPath = code;
    this._activeCode = code.slice(0, 1) || null;
    this.refreshCamera();
    const token = ++this._seq;
    for (let k = 0; k < code.length; k++) {
      setTimeout(() => {
        if (token !== this._seq) return; // avbruten
        this.highlightStep(k, code[k]);
        this.litNode(k);
        if (k === code.length - 1) this.showFinal(code);
      }, k * msPerStep);
    }
  }
}
