// keyer.js – "Musen som telegrafnyckel".
// Mäter hur länge knappen (eller mellanslag/touch) hålls nere:
// kort tryck = prick ".", långt tryck = streck "-". När inget trycks på
// pauseMs blir bufferten en färdig bokstav. Ringen runt knappen visar
// nedräkningen så att barnet ser när bokstaven låses.
export class TelegraphKey {
  constructor({ root, audio, keyerProfile, codeToChar, callbacks = {} }) {
    this.audio = audio;
    this.kp = keyerProfile;
    this.codeToChar = codeToChar;
    this.cb = callbacks;
    this.buffer = '';
    this.pressed = false;
    this.expected = null; // kod för guidad läge
    // Nyckeln finns på alla sidor som har en – leta i hela dokumentet
    // (rot-argumentet används som reserv om sidan scoperar sin nyckel).
    const q = (sel) => (root ? root.querySelector(sel) : null) || document.querySelector(sel);
    this.btn = q('[data-keyer-button-el]');
    this.ring = q('[data-keyer-ring]');
    this.led = q('[data-keyer-led]');
    this.bufferEl = q('[data-keyer-buffer]');
    this.hintEl = q('[data-keyer-hint]');
    const r = this.ring ? Number(this.ring.getAttribute('r')) : 54;
    this._ringLen = 2 * Math.PI * r;
    if (this.ring) {
      this.ring.style.strokeDasharray = String(this._ringLen);
      this.ring.style.strokeDashoffset = String(this._ringLen);
    }
    this._raf = null;
    this._holdRaf = null;
    this._pauseTimer = null;
  }

  attach() {
    this.btn.addEventListener('pointerdown', (e) => this._down(e));
    this.btn.addEventListener('pointerup', (e) => this._up(e));
    this.btn.addEventListener('pointercancel', () => this._up(null));
    this.btn.addEventListener('lostpointercapture', () => { if (this.pressed) this._up(null); });
    // iOS gör snabba tryck till dubbeltryck som markerar text. Nyckeln lyssnar
    // på pointer-händelser, som kommer även när touch-standarden stoppas.
    this.btn.addEventListener('touchstart', (e) => e.preventDefault(), { passive: false });
    this.btn.addEventListener('contextmenu', (e) => e.preventDefault());
    this.btn.addEventListener('dragstart', (e) => e.preventDefault());

    this._onKeyDown = (e) => {
      if (e.code !== 'Space' || e.repeat) return;
      const t = e.target;
      if (t && t.closest && t.closest('button:not([data-keyer-button-el]), a, input, textarea, select, [contenteditable="true"]')) return;
      e.preventDefault();
      this._down(null);
    };
    this._onKeyUp = (e) => {
      if (e.code !== 'Space') return;
      e.preventDefault();
      this._up(null);
    };
    document.addEventListener('keydown', this._onKeyDown);
    document.addEventListener('keyup', this._onKeyUp);
  }

  _down(e) {
    if (this.pressed) return;
    this.pressed = true;
    this._cancelPause();
    this._cancelHold();
    this.audio.ensure();
    this.audio.keyDown();
    this.btn.classList.add('is-down');
    this.led.classList.add('is-on');
    this._pressStart = performance.now();
    if (e && e.pointerId != null) {
      try { this.btn.setPointerCapture(e.pointerId); } catch (err) { /* ok */ }
    }
    this._vibrate(20);
    this._startHoldRing();
    if (this.cb.onPress) this.cb.onPress();
  }

  // Ringen fylls medan knappen hålls nere: fosforgrön tills gränsen för
  // prick är passerad, därefter bärnsten (streck-läge).
  _startHoldRing() {
    if (!this.ring) return;
    const start = this._pressStart;
    const tick = () => {
      if (!this.pressed) return;
      const p = Math.min(1, (performance.now() - start) / this.kp.dotMaxMs);
      this.ring.style.strokeDashoffset = String(this._ringLen * (1 - p));
      this.ring.classList.toggle('ring-dash', p >= 1);
      this._holdRaf = requestAnimationFrame(tick);
    };
    tick();
  }

  _cancelHold() {
    if (this._holdRaf) { cancelAnimationFrame(this._holdRaf); this._holdRaf = null; }
    if (this.ring) this.ring.classList.remove('ring-dash');
  }

  _resetRing() {
    if (this.ring) this.ring.style.strokeDashoffset = String(this._ringLen);
  }

  _vibrate(ms) {
    try { if (navigator.vibrate) navigator.vibrate(ms); } catch (e) { /* stöds ej */ }
  }

  _up(e) {
    if (!this.pressed) return;
    this.pressed = false;
    const dur = Math.max(0, performance.now() - (this._pressStart || performance.now()));
    this._cancelHold();
    this.audio.keyUp();
    this.btn.classList.remove('is-down');
    this.led.classList.remove('is-on');
    if (e && e.pointerId != null) {
      try { this.btn.releasePointerCapture(e.pointerId); } catch (err) { /* ok */ }
    }
    if (this.cb.onRelease) this.cb.onRelease(dur);
    if (dur < this.kp.minPressMs) { this._resetRing(); return; } // av misstag – ignoreras
    const symbol = dur <= this.kp.dotMaxMs ? '.' : '-';
    this._addSymbol(symbol);
  }

  _addSymbol(symbol) {
    this.buffer += symbol;
    this._render();
    if (this.cb.onSymbol) this.cb.onSymbol(symbol, this.buffer);
    this._startPause();
  }

  _startPause() {
    this._cancelPause();
    const total = this.kp.pauseMs;
    this._pauseStart = performance.now();
    this._pauseTimer = setTimeout(() => { this._pauseTimer = null; this._lock(); }, total);
    if (!this.ring) return;
    const tick = () => {
      if (this._pauseTimer === null) return;
      const p = Math.min(1, (performance.now() - this._pauseStart) / total);
      this.ring.style.strokeDashoffset = String(this._ringLen * (1 - p));
      this._raf = requestAnimationFrame(tick);
    };
    tick();
  }

  _cancelPause() {
    if (this._pauseTimer) { clearTimeout(this._pauseTimer); this._pauseTimer = null; }
    if (this._raf) { cancelAnimationFrame(this._raf); this._raf = null; }
    if (this.ring) this.ring.style.strokeDashoffset = String(this._ringLen);
  }

  _lock() {
    this._cancelPause();
    const code = this.buffer;
    this.buffer = '';
    this._render();
    if (!code) return;
    const ch = this.codeToChar.get(code);
    if (ch) {
      this._vibrate(15);
      if (this.cb.onLetter) this.cb.onLetter(ch, code);
    } else if (this.cb.onUnknown) {
      this.cb.onUnknown(code);
    }
  }

  // backspace: tar bort senaste symbol i bufferten. Om bufferten är tom
  // signaleras (false) så att sidan tar bort sista bokstaven i texten.
  backspace() {
    if (this.buffer.length) {
      this.buffer = this.buffer.slice(0, -1);
      this._render();
      if (this.buffer) this._startPause();
      else this._cancelPause();
      if (this.cb.onBackspace) this.cb.onBackspace(true);
    } else if (this.cb.onBackspace) {
      this.cb.onBackspace(false);
    }
  }

  clear() {
    this.buffer = '';
    this._cancelPause();
    this._render();
  }

  // setExpected visar guidad ledtråd: nästa förväntade symbol blinkar.
  setExpected(code) {
    this.expected = code;
    this._render();
  }

  _render() {
    if (this.bufferEl) {
      this.bufferEl.innerHTML = '';
      for (const sym of this.buffer) {
        const s = document.createElement('span');
        s.className = 'sym ' + (sym === '.' ? 'sym-dot' : 'sym-dash');
        s.textContent = sym === '.' ? '·' : '–';
        this.bufferEl.appendChild(s);
      }
    }
    if (this.hintEl) {
      this.hintEl.innerHTML = '';
      if (!this.expected) return;
      this.expected.split('').forEach((sym, i) => {
        const s = document.createElement('span');
        const done = i < this.buffer.length;
        const next = i === this.buffer.length;
        s.className = 'hint-sym ' + (sym === '.' ? 'hint-dot' : 'hint-dash') +
          (done ? ' hint-done' : '') + (next ? ' hint-next' : '');
        s.textContent = sym === '.' ? '·' : '–';
        this.hintEl.appendChild(s);
      });
    }
  }
}
