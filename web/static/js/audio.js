// audio.js – alla ljud byggs med Web Audio API, inga filer.
// Signalkedja: källor -> master -> högtalare, och parallellt -> analyser
// så att VU/oscilloskop fungerar även när ljudet är avstängt.
export const TONE_HZ = 680;

export class AudioEngine {
  constructor() {
    this.ctx = null;
    this.muted = localStorage.getItem('ht.muted') === '1';
    this._gen = 0;
    this._scheduled = [];
  }

  ensure() {
    if (!this.ctx) {
      const AC = window.AudioContext || window.webkitAudioContext;
      this.ctx = new AC();
      this.master = this.ctx.createGain();
      this.master.gain.value = this.muted ? 0 : 1;
      this.master.connect(this.ctx.destination);
      this.tap = this.ctx.createGain();
      this.tap.gain.value = 1;
      this.analyser = this.ctx.createAnalyser();
      this.analyser.fftSize = 1024;
      this.tap.connect(this.analyser);
      this._noiseBuf = this._makeNoise(2);
    }
    if (this.ctx.state === 'suspended') this.ctx.resume();
    return this.ctx;
  }

  setMuted(m) {
    this.muted = m;
    localStorage.setItem('ht.muted', m ? '1' : '0');
    if (this.master) this.master.gain.value = m ? 0 : 1;
  }

  // Nyckelton som håller sig medan knappen är nere.
  keyDown() {
    const ctx = this.ensure();
    const t = ctx.currentTime + 0.005;
    const osc = ctx.createOscillator();
    osc.type = 'sine';
    osc.frequency.value = TONE_HZ;
    const g = ctx.createGain();
    g.gain.setValueAtTime(0.0001, t);
    g.gain.setTargetAtTime(0.35, t, 0.002); // mjuk attack, inga klick
    osc.connect(g);
    g.connect(this.master);
    g.connect(this.tap);
    osc.start(t);
    this._keyOsc = osc;
    this._keyGain = g;
  }

  keyUp() {
    const ctx = this.ctx;
    if (!ctx || !this._keyOsc) return;
    const t = ctx.currentTime;
    this._keyGain.gain.setTargetAtTime(0.0001, t, 0.004); // mjuk release
    this._keyOsc.stop(t + 0.08);
    this._keyOsc = null;
    this._keyGain = null;
  }

  _tone(freq, start, dur, vol) {
    const ctx = this.ensure();
    const osc = ctx.createOscillator();
    osc.type = 'sine';
    osc.frequency.value = freq;
    const g = ctx.createGain();
    const v = vol || 0.35;
    g.gain.setValueAtTime(0.0001, start);
    g.gain.linearRampToValueAtTime(v, start + 0.006);
    if (dur > 0.04) g.gain.setValueAtTime(v, start + dur - 0.012);
    g.gain.linearRampToValueAtTime(0.0001, start + dur);
    osc.connect(g);
    g.connect(this.master);
    g.connect(this.tap);
    osc.start(start);
    osc.stop(start + dur + 0.03);
    this._scheduled.push(osc);
    return osc;
  }

  _short(freq, dur, vol, delay) {
    if (!this.ctx) return;
    const start = this.ctx.currentTime + (delay || 0);
    this._tone(freq, start, dur, vol);
  }

  blipOK() { this._short(880, 0.09, 0.25); }
  blipLock() { this._short(660, 0.07, 0.2); this._short(990, 0.09, 0.2, 0.08); }
  tick() { this._short(1500, 0.03, 0.1); }
  blipErr() { this._short(200, 0.14, 0.3); this._short(150, 0.2, 0.3, 0.14); }

  fanfare() {
    const notes = [523.25, 659.25, 783.99, 1046.5];
    notes.forEach((f, i) => this._short(f, 0.32, 0.3, i * 0.13));
    this._short(1046.5, 0.6, 0.25, notes.length * 0.13);
  }

  _makeNoise(seconds) {
    const ctx = this.ensure();
    const buf = ctx.createBuffer(1, Math.floor(ctx.sampleRate * seconds), ctx.sampleRate);
    const data = buf.getChannelData(0);
    for (let i = 0; i < data.length; i++) data[i] = (Math.random() * 2 - 1) * 0.5;
    return buf;
  }

  // Radioraus: svagt bandpassat brus när ett telegram tas emot.
  crackle(dur) {
    if (!this.ctx || !this._noiseBuf) return;
    const ctx = this.ctx;
    const t = ctx.currentTime + 0.02;
    const src = ctx.createBufferSource();
    src.buffer = this._noiseBuf;
    src.loop = true;
    const bp = ctx.createBiquadFilter();
    bp.type = 'bandpass';
    bp.frequency.value = 1400;
    bp.Q.value = 0.6;
    const g = ctx.createGain();
    g.gain.setValueAtTime(0.0001, t);
    g.gain.linearRampToValueAtTime(0.045, t + 0.08);
    g.gain.setValueAtTime(0.045, t + dur - 0.15);
    g.gain.linearRampToValueAtTime(0.0001, t + dur);
    src.connect(bp);
    bp.connect(g);
    g.connect(this.master);
    g.connect(this.tap);
    src.start(t);
    src.stop(t + dur + 0.05);
    this._scheduled.push(src);
  }

  // Spela upp morsesevens. words = [[kod,kod],[kod]] per ord.
  // Returnerar { stop(), totalMs } och anropar handlers för visualerna.
  playWords(words, timing, handlers = {}) {
    const ctx = this.ensure();
    const gen = ++this._gen;
    const start = ctx.currentTime + 0.12;
    const now = ctx.currentTime;
    const u = timing.unitMs / 1000;
    const letterGap = timing.letterGapMs / 1000;
    const wordGap = timing.wordGapMs / 1000;
    const events = [];
    let t = start;

    words.forEach((word, wi) => {
      word.forEach((code, li) => {
        for (let i = 0; i < code.length; i++) {
          const symbol = code[i];
          const durS = symbol === '.' ? u : u * 3;
          events.push({ kind: 'on', t, wi, li, i, symbol });
          this._tone(TONE_HZ, t, durS, 0.35);
          events.push({ kind: 'off', t: t + durS, wi, li, i, symbol });
          t += durS + u;
        }
        events.push({ kind: 'letter', t, wi, li });
        const lastOfMsg = wi === words.length - 1 && li === word.length - 1;
        if (!lastOfMsg) t += letterGap;
      });
      if (wi < words.length - 1) {
        events.push({ kind: 'word', t, wi });
        t += wordGap - letterGap;
      }
    });

    const timers = [];
    const dispatch = (ev) => {
      if (gen !== this._gen) return;
      if (ev.kind === 'on' && handlers.onElement) handlers.onElement(ev);
      else if (ev.kind === 'off' && handlers.offElement) handlers.offElement(ev);
      else if (ev.kind === 'letter' && handlers.onLetter) handlers.onLetter(ev);
      else if (ev.kind === 'word' && handlers.onWord) handlers.onWord(ev);
    };
    for (const ev of events) {
      timers.push(setTimeout(() => dispatch(ev), Math.max(0, (ev.t - now) * 1000)));
    }
    timers.push(setTimeout(() => {
      if (gen !== this._gen) return;
      this._stopCurrent = null;
      if (handlers.done) handlers.done();
    }, Math.max(0, (t - now) * 1000)));

    const stop = () => {
      if (this._stopCurrent === stop) this._stopCurrent = null;
      this._gen++;
      timers.forEach(clearTimeout);
      for (const node of this._scheduled) {
        try { node.stop(); } catch (e) { /* redan stoppad */ }
        try { node.disconnect(); } catch (e) { /* ok */ }
      }
      this._scheduled = [];
      if (handlers.stopped) handlers.stopped();
    };
    this._stopCurrent = stop;
    return { stop, totalMs: Math.round((t - now) * 1000) };
  }

  stopAll() {
    // Avbruten uppspelning ska också släcka lampor och markeringar.
    if (this._stopCurrent) this._stopCurrent();
    this._gen++;
    for (const node of this._scheduled) {
      try { node.stop(); } catch (e) { /* ok */ }
      try { node.disconnect(); } catch (e) { /* ok */ }
    }
    this._scheduled = [];
  }

  // Spela en bokstavs mönster (klick i kodboken).
  playPattern(code, timing) {
    return this.playWords([[code]], timing, {});
  }
}
