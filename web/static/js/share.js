// share.js – gästens färdiga telegram: länk och QR-kod att dela, kopiera,
// spara eller skriva ut.
import { qrCanvas } from './qr.js';
import { toast } from './fx.js';
import { t } from './i18n.js';

let current = null;

async function copyText(input) {
  try {
    await navigator.clipboard.writeText(input.value);
  } catch {
    // Utan https finns inget urklipp: markera texten och kopiera på gammalt vis.
    input.focus();
    input.setSelectionRange(0, input.value.length);
    if (!document.execCommand('copy')) { toast(t('Länken är markerad – kopiera den själv.')); return; }
  }
  toast(t('Länken är kopierad!'));
}

function wire(root) {
  const $ = (sel) => root.querySelector(sel);
  const input = $('[data-link]');
  input.addEventListener('focus', () => input.select());
  $('[data-copy-link]').addEventListener('click', () => copyText(input));
  const share = $('[data-share]');
  share.classList.toggle('hidden', !navigator.share);
  share.addEventListener('click', () => navigator.share({
    title: t('Hemligt telegram'),
    text: t('Hemligt telegram från {0}. Kan du knäcka koden?', current.from || t('en hemlig agent')),
    url: current.link,
  }).catch((e) => { if (e.name !== 'AbortError') toast(t('Det gick inte att dela. Kopiera länken i stället.')); }));
  $('[data-copy-qr]').addEventListener('click', async () => {
    try {
      // Både bild och html, som när man högerklickar och kopierar bilden:
      // en del urklippshanterare hoppar över bilder som kommer ensamma.
      const png = new Promise((done) => { current.canvas.toBlob(done, 'image/png'); });
      const html = new Blob([`<img src="${current.canvas.toDataURL('image/png')}" alt="QR-kod">`], { type: 'text/html' });
      await navigator.clipboard.write([new ClipboardItem({ 'image/png': png, 'text/html': html })]);
      toast(t('QR-koden är kopierad!'));
    } catch (e) {
      console.warn('Kopiera QR-kod:', e);
      toast(t('Webbläsaren sa nej. Högerklicka på QR-koden (eller håll fingret på den) och kopiera bilden.'));
    }
  });
  $('[data-print-telegram]').addEventListener('click', () => window.print());
}

export function showShare(root, resp) {
  if (!current) wire(root);
  current = { ...resp, canvas: qrCanvas(resp.link) };
  const png = current.canvas.toDataURL('image/png');
  root.querySelector('[data-link]').value = resp.link;
  document.querySelectorAll('[data-qr]').forEach((img) => { img.src = png; });
  root.querySelector('[data-save-qr]').href = png;
  root.querySelector('[data-keyword-note]').classList.toggle('hidden', resp.cipher !== 'kodord');

  // Utskriften visar morsen, så att telegrammet går att lösa med bara penna.
  const paper = document.querySelector('[data-print]');
  paper.querySelector('[data-print-from]').textContent = resp.from || t('Hemlig agent');
  paper.querySelector('[data-print-morse]').replaceChildren(...resp.morse.split(' / ').map((word) => {
    const p = document.createElement('p');
    p.append(...word.split(' ').map((c) => {
      const s = document.createElement('span');
      s.textContent = c.replaceAll('.', '●').replaceAll('-', '▬');
      return s;
    }));
    return p;
  }));
}
