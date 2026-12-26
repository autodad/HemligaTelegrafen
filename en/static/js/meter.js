// meter.js – analog "oscilloskop"-linje och VU-mätare på canvas.
export function attachMeter(audio, canvas, barEl) {
  // Temats lysfärg (se :root i input.css).
  const glow = getComputedStyle(document.documentElement).getPropertyValue('--phosphor').trim() || '142 245 138';
  const ctx2d = canvas.getContext('2d');
  let raf = null;
  const data = new Uint8Array(1024);

  function resize() {
    const w = canvas.clientWidth || 300;
    const h = canvas.clientHeight || 40;
    canvas.width = Math.max(1, Math.floor(w * (window.devicePixelRatio || 1)));
    canvas.height = Math.max(1, Math.floor(h * (window.devicePixelRatio || 1)));
  }

  function draw() {
    raf = requestAnimationFrame(draw);
    // Följ storleksändringar även när canvasen göms/visas (lägesbyte).
    const cssW = canvas.clientWidth || 0, cssH = canvas.clientHeight || 0;
    const dw = Math.max(1, Math.floor(cssW * (window.devicePixelRatio || 1)));
    const dh = Math.max(1, Math.floor(cssH * (window.devicePixelRatio || 1)));
    if (canvas.width !== dw || canvas.height !== dh) {
      canvas.width = dw;
      canvas.height = dh;
    }
    const w = canvas.width, h = canvas.height;
    ctx2d.clearRect(0, 0, w, h);
    // Baslinje
    ctx2d.strokeStyle = `rgb(${glow} / 0.2)`;
    ctx2d.lineWidth = 1;
    ctx2d.beginPath();
    ctx2d.moveTo(0, h / 2);
    ctx2d.lineTo(w, h / 2);
    ctx2d.stroke();

    let level = 0;
    if (audio.analyser) {
      audio.analyser.getByteTimeDomainData(data);
      ctx2d.strokeStyle = `rgb(${glow})`;
      ctx2d.lineWidth = 2;
      ctx2d.shadowColor = `rgb(${glow})`;
      ctx2d.shadowBlur = 6;
      ctx2d.beginPath();
      const step = Math.max(1, Math.floor(data.length / w));
      for (let x = 0, i = 0; i < data.length && x < w; i += step, x++) {
        const v = (data[i] - 128) / 128;
        const y = h / 2 + v * (h / 2 - 2);
        if (x === 0) ctx2d.moveTo(x, y); else ctx2d.lineTo(x, y);
        level += Math.abs(v);
      }
      ctx2d.stroke();
      ctx2d.shadowBlur = 0;
      level = Math.min(1, level / (data.length / step) * 3);
    }
    if (barEl) barEl.style.width = `${Math.round(level * 100)}%`;
  }

  resize();
  window.addEventListener('resize', resize);
  draw();
  return () => {
    if (raf) cancelAnimationFrame(raf);
    window.removeEventListener('resize', resize);
  };
}
