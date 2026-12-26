// secret.js – hemliga radion: skriv, välj chiffer, se hur det kodas och nyckla
// sedan in den kodade texten.
import { codeToCharMap, charToCodeMap, keyerProfile, postJSON } from './config.js';
import { mountTool } from './ciphertool.js';
import { TelegraphKey } from './keyer.js';
import { attachMeter } from './meter.js';
import { toast, celebrate } from './fx.js';
import { t } from './i18n.js';

export function init(cfg, audio) {
  const root = document.querySelector('[data-secret-radio]');
  const textEl = root?.querySelector('[data-text]');
  if (!textEl) return;
  const $ = (sel) => root.querySelector(sel);
  const charMap = charToCodeMap(cfg.radio.full);
  const maxLen = cfg.limits.maxSecretLength;
  const beginner = document.body.dataset.difficulty === 'nyborjare';
  const feedback = $('[data-feedback]');
  const keyFeedback = $('[data-key-feedback]');
  const sendBtn = $('[data-send]');
  const nextBtn = $('[data-next]');

  let cipher = null, key = '', coded = '', at = 0, tiles = [], telegraph = null;
  const plain = () => textEl.value.trim().split(/\s+/).join(' ');

  function show(step) {
    root.querySelectorAll('[data-view]').forEach((v) => {
      const on = Number(v.dataset.view) === step;
      v.classList.toggle('hidden', !on);
      v.classList.toggle('flex', on);
    });
    root.querySelectorAll('[data-step-dot]').forEach((d) => d.classList.toggle('is-active', Number(d.dataset.stepDot) <= step));
    window.scrollTo(0, 0);
  }

  // ---- 1. Skriv och välj ----
  function count() { $('[data-count]').textContent = `${textEl.value.length}/${maxLen}`; }
  textEl.maxLength = maxLen;
  textEl.addEventListener('input', () => {
    const at = textEl.selectionStart;
    const clean = [...textEl.value.toUpperCase().replace(/\s/g, ' ')].filter((c) => c === ' ' || charMap.has(c)).join('');
    if (clean !== textEl.value) {
      const lost = textEl.value.length - clean.length;
      textEl.value = clean;
      textEl.setSelectionRange(at - lost, at - lost);
    }
    count();
  });
  count();

  for (const c of cfg.ciphers) {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'cipher-card';
    b.dataset.cipher = c.id;
    const name = document.createElement('b');
    name.textContent = c.name;
    const desc = document.createElement('span');
    desc.textContent = c.desc;
    b.append(name, desc);
    b.addEventListener('click', () => {
      const to = $('[data-recipient]'); // gästen har ingen mottagarlista
      if (to && !to.value) { toast(t('Välj en agent att sända till.')); to.focus(); return; }
      if (!plain()) { toast(t('Skriv ett meddelande först!')); textEl.focus(); return; }
      cipher = c;
      feedback.textContent = '';
      mountTool($('[data-tool]'), c, { mode: 'encode', text: plain(), onChange: (r) => { key = r.key; feedback.textContent = ''; } });
      show(2);
    });
    $('[data-ciphers]').append(b);
  }
  root.querySelectorAll('[data-back]').forEach((b) => b.addEventListener('click', () => show(b.closest('[data-view="3"]') ? 2 : 1)));

  const request = (extra) => ({ to: $('[data-recipient]')?.value, from: $('[data-from]')?.value, text: plain(), cipher: cipher.id, key, ...extra });

  // ---- 2. Servern provar meddelandet innan man lägger tid på att nyckla ----
  nextBtn.addEventListener('click', async () => {
    nextBtn.disabled = true;
    try {
      coded = (await postJSON('/api/messages', request({ check: true }))).coded;
      startKeying();
    } catch (e) {
      feedback.textContent = e.message;
      audio.blipErr();
    } finally {
      nextBtn.disabled = false;
    }
  });

  // ---- 3. Nyckla ----
  function startKeying() {
    at = 0;
    tiles = [];
    const box = $('[data-coded]');
    box.replaceChildren(...coded.split(' ').map((w) => {
      const group = document.createElement('span');
      group.className = 'tele-word';
      for (const ch of w) {
        const tile = document.createElement('span');
        tile.className = 'tele-tile';
        const b = document.createElement('b');
        b.className = 'tele-char';
        b.textContent = ch;
        const code = document.createElement('span');
        code.className = 'tele-code invisible';
        for (const s of charMap.get(ch)) {
          const sym = document.createElement('i');
          sym.className = s === '.' ? 'sym-dit' : 'sym-dah';
          code.append(sym);
        }
        tile.append(b, code);
        tiles.push({ ch, tile, code });
        group.append(tile);
      }
      return group;
    }));
    keyFeedback.textContent = '';
    show(3);
    mark();
    if (!telegraph) {
      telegraph = new TelegraphKey({
        root: $('[data-keyer]'), audio, keyerProfile: keyerProfile(cfg, 'chat'), codeToChar: codeToCharMap(cfg.radio.full),
        callbacks: { onLetter: keyed, onUnknown: () => { audio.blipErr(); keyFeedback.textContent = t('Okänd signal – försök igen.'); } },
      });
      telegraph.attach();
      attachMeter(audio, $('[data-meter]'));
    }
  }

  function mark() {
    tiles.forEach((t, i) => {
      t.tile.classList.toggle('is-current', i === at);
      t.tile.classList.toggle('is-solved', i < at);
      t.code.classList.toggle('invisible', !(i < at || (beginner && i === at)));
    });
    const box = $('[data-coded]');
    if (tiles[at]) box.scrollTop = tiles[at].tile.offsetTop - box.offsetTop - 8;
    sendBtn.disabled = at < tiles.length;
    $('[data-show-code]').disabled = at >= tiles.length;
  }

  function keyed(ch) {
    if (at >= tiles.length || $('[data-view="3"]').classList.contains('hidden')) return;
    if (ch !== tiles[at].ch) {
      audio.blipErr();
      keyFeedback.textContent = t('Det där blev {0}. Nyckla {1}!', ch, tiles[at].ch);
      return;
    }
    at++;
    audio.blipOK();
    keyFeedback.textContent = at < tiles.length ? '' : t('Allt är nycklat. Tryck på Sänd!');
    mark();
  }

  $('[data-show-code]').addEventListener('click', () => tiles[at]?.code.classList.remove('invisible'));

  sendBtn.addEventListener('click', async () => {
    sendBtn.disabled = true;
    try {
      const resp = await postJSON('/api/messages', request());
      celebrate(audio);
      if (resp.link) { // gästen får en länk att dela
        (await import('./share.js')).showShare(root, resp);
        show(4);
        return;
      }
      toast(t('Hemligt telegram skickat till {0}! 🤫', resp.to));
      textEl.value = '';
      count();
      show(1);
    } catch (e) {
      keyFeedback.textContent = e.message;
      audio.blipErr();
      sendBtn.disabled = false;
    }
  });

  $('[data-new]')?.addEventListener('click', () => { textEl.value = ''; count(); show(1); });

  show(1);
}
