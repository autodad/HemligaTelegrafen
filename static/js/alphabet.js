// alphabet.js – kodbokens rutnät: bokstav + morsymboler.
// pulse() får ett kort att lysa, setGuide() pulserar mål-bokstaven under
// träning och playPattern() spelar bokstavens mönster.
export class AlphabetPanel {
  constructor(container, cfg, audio, timing, { onPick } = {}) {
    this.audio = audio;
    this.timing = timing;
    this.cards = new Map();
    this.onPick = onPick || null;
    container.querySelectorAll('[data-char]').forEach((el) => {
      const ch = el.getAttribute('data-char');
      this.cards.set(ch, el);
      el.addEventListener('click', () => {
        const code = el.getAttribute('data-code');
        this.playPattern(code);
        this.pulse(ch);
        if (this.onPick) this.onPick(ch);
      });
    });
    this._guideTimer = null;
  }

  playPattern(code) {
    this.audio.stopAll();
    this.audio.playPattern(code, this.timing);
  }

  pulse(ch, ms = 900) {
    const el = this.cards.get(ch);
    if (!el) return;
    el.classList.remove('is-pulsing');
    void el.offsetWidth; // restart animation
    el.classList.add('is-pulsing');
    clearTimeout(el._pulseTimer);
    el._pulseTimer = setTimeout(() => el.classList.remove('is-pulsing'), ms);
  }

  // setGuide håller mål-bokstaven tänd tills den avkodats.
  setGuide(ch) {
    if (this._guideEl) this._guideEl.classList.remove('is-guide');
    this._guideEl = null;
    if (ch && this.cards.has(ch)) {
      this._guideEl = this.cards.get(ch);
      this._guideEl.classList.add('is-guide');
    }
  }

  setActive(ch) {
    if (this._activeEl) this._activeEl.classList.remove('is-active');
    this._activeEl = null;
    if (ch && this.cards.has(ch)) {
      this._activeEl = this.cards.get(ch);
      this._activeEl.classList.add('is-active');
    }
  }

  setEnabled(chars) {
    const allowed = new Set(chars);
    for (const [ch, el] of this.cards) {
      el.disabled = !allowed.has(ch);
      el.classList.toggle('is-locked', !allowed.has(ch));
    }
  }

  setAllEnabled() {
    for (const [, el] of this.cards) {
      el.disabled = false;
      el.classList.remove('is-locked');
    }
  }
}
