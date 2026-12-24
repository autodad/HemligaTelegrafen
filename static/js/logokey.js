// logokey.js – logotypen är en morsenyckel: tonen ljuder och stjärnan lyser
// rött så länge man håller in den. Finns på inloggningen och på Hem.
export function initLogoKey(audio) {
  const key = document.querySelector('[data-logo-key]');
  if (!key) return;
  let down = false;
  const press = () => {
    if (down) return;
    down = true;
    audio.keyDown();
    key.classList.add('is-on');
    try { navigator.vibrate?.(20); } catch (e) { /* stöds ej */ }
  };
  const release = () => {
    if (!down) return;
    down = false;
    audio.keyUp();
    key.classList.remove('is-on');
  };
  key.addEventListener('pointerdown', (e) => {
    if (e.button) return;
    try { key.setPointerCapture(e.pointerId); } catch (err) { /* ok */ }
    press();
  });
  for (const ev of ['pointerup', 'pointercancel', 'lostpointercapture', 'blur']) key.addEventListener(ev, release);
  // Se keyer.js: annars markerar iOS text vid snabba tryck.
  key.addEventListener('touchstart', (e) => e.preventDefault(), { passive: false });
  key.addEventListener('contextmenu', (e) => e.preventDefault());
  key.addEventListener('keydown', (e) => {
    if (e.code !== 'Space' && e.code !== 'Enter') return;
    e.preventDefault();
    if (!e.repeat) press();
  });
  key.addEventListener('keyup', release);
  window.addEventListener('blur', release);
}
