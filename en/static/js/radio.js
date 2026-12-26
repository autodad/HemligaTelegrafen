// radio.js – spelläge 2: skicka hemliga telegram med telegrafnyckeln.
import { codeToCharMap, charToCodeMap, keyerProfile, postJSON } from './config.js';
import { TelegraphKey } from './keyer.js';
import { MorseTree } from './tree.js';
import { AlphabetPanel } from './alphabet.js';
import { attachMeter } from './meter.js';
import { toast, celebrate, placeHelpButtons } from './fx.js';
import { t } from './i18n.js';

export function init(cfg, audio) {
  const compose = document.querySelector('[data-compose]');
  if (!compose || compose.dataset.ready) return;
  compose.dataset.ready = '1';

  // Alla tecken går alltid att nyckla; knappen 0–9 styr bara vad som visas.
  const codeMap = codeToCharMap(cfg.radio.full);
  const charMap = charToCodeMap(cfg.radio.full);
  const maxLen = cfg.limits.maxMessageLength;
  const allowed = new Set([...charMap.keys(), ' ']);

  const recipientEl = compose.querySelector('[data-recipient]');
  const textEl = compose.querySelector('[data-compose-text]');
  const morseEl = compose.querySelector('[data-compose-morse]');
  const feedbackEl = compose.querySelector('[data-send-feedback]');
  const sendBtn = compose.querySelector('[data-send]');
  // Inmatningsraden ligger utanför komposeringspanelen (nedre zonen).
  const countEl = document.querySelector('[data-char-count]');
  const spaceBtn = document.querySelector('[data-insert-space]');
  const delBtn = document.querySelector('[data-delete-char]');
  const clearBtn = document.querySelector('[data-clear-text]');
  const sentList = document.querySelector('[data-sent-list]');
  // Spegling av telegrammet i nyckelzonen (syns med öppen fusk-lapp).
  const keyerWordEl = document.querySelector('[data-keyer-word]');

  const treeContainer = document.querySelector('[data-tree]');
  let tree = null;
  if (treeContainer) tree = new MorseTree(treeContainer, cfg.radio.letters.tree);
  // Nybörjarvyn: på radion skriver man bokstäver – avkodningsträdet behövs
  // inte och tar plats från nyckeln. Kodboken är kvar.
  if (document.body.dataset.difficulty === 'nyborjare') {
    document.querySelector('[data-tree-panel]')?.classList.add('hidden');
    placeHelpButtons();
  }
  // Mottagarens avatar syns bredvid "till" och följer valet i listan.
  const recipientPreview = document.querySelector('[data-recipient-avatar]');
  function avatarNode(avatar, name) {
    if (avatar) {
      const img = document.createElement('img');
      img.src = `/HemligaTelegrafen/en/static/img/avatar/${avatar}.png`;
      img.alt = '';
      img.className = 'msg-avatar';
      return img;
    }
    const span = document.createElement('span');
    span.className = 'msg-avatar avatar-fallback';
    span.setAttribute('aria-hidden', 'true');
    span.textContent = (String(name).trim()[0] || '?').toUpperCase();
    return span;
  }
  function syncRecipient() {
    if (!recipientPreview || !recipientEl) return;
    // "Välj agent …" har inget värde och visas som ett frågetecken.
    const opt = recipientEl.value ? recipientEl.selectedOptions[0] : null;
    recipientPreview.replaceChildren(avatarNode(opt ? opt.dataset.avatar : '', opt ? opt.textContent : ''));
    recipientPreview.title = '';
    if (!opt) return;
    // Stjärnorna visar mottagarens nivå (samma som i graden på Hem).
    recipientPreview.title = opt.dataset.rank;
    if (opt.dataset.stars) {
      const s = document.createElement('span');
      s.className = 'avatar-stars';
      s.textContent = opt.dataset.stars;
      s.setAttribute('role', 'img');
      s.setAttribute('aria-label', t('Grad: {0}', opt.dataset.rank));
      recipientPreview.appendChild(s);
    }
  }
  if (recipientEl) {
    recipientEl.addEventListener('change', syncRecipient);
    syncRecipient();
  }
  // Agent-svårighetsgraden har ingen fusk-panel – alphabet kan saknas.
  const alphaEl = document.querySelector('[data-alphabet]');
  const alphabet = alphaEl
    ? new AlphabetPanel(alphaEl, cfg, audio, cfg.timing.profiles.pattern,
      { onPick: (ch) => {
          // Kodbokens kort tänder bokstavens väg i trädet och knappar in tecknet.
          const code = charMap.get(ch);
          if (code && tree) tree.flashLetter(code, 260);
          appendChar(ch);
        } })
    : null;

  // Siffrorna i kodboken och trädet visas när man ber om dem (valet sparas).
  const digitsBtn = alphaEl?.querySelector('[data-digits-toggle]');
  function showDigits(on) {
    digitsBtn.setAttribute('aria-pressed', on ? 'true' : 'false');
    alphaEl.querySelector('[data-alpha-grid]').classList.toggle('alpha-wide', on);
    alphaEl.querySelectorAll('[data-extra-char]').forEach((el) => el.classList.toggle('hidden', !on));
    tree?.setRoot((on ? cfg.radio.full : cfg.radio.letters).tree);
  }
  if (digitsBtn) {
    digitsBtn.addEventListener('click', () => {
      const on = digitsBtn.getAttribute('aria-pressed') !== 'true';
      localStorage.setItem('ht.digits', on ? '1' : '0');
      showDigits(on);
    });
    showDigits(localStorage.getItem('ht.digits') === '1');
  }

  // Skickade telegram ligger i en ruta ovanpå, så att radion ryms på skärmen.
  const sentDialog = document.querySelector('[data-sent-dialog]');
  document.querySelector('[data-sent-open]')?.addEventListener('click', () => sentDialog.showModal());
  sentDialog?.addEventListener('click', (e) => { if (e.target === sentDialog) sentDialog.close(); });

  const scrollEl = compose.querySelector('[data-compose-scroll]');
  let text = '';

  function render() {
    textEl.textContent = text || '';
    textEl.classList.toggle('placeholder', !text);
    morseEl.textContent = morsePreview();
    if (countEl) countEl.textContent = `${text.length}/${maxLen}`;
    if (keyerWordEl) keyerWordEl.textContent = text || ' ';
    if (scrollEl) scrollEl.scrollTop = scrollEl.scrollHeight;
    morseEl.scrollLeft = morseEl.scrollWidth; // visa den senaste koden
  }

  function morsePreview() {
    if (!text.trim()) return '';
    return text.trim().split(/\s+/).map(w =>
      w.split('').map(ch => charMap.get(ch) || '?').join(' ')).join(' / ');
  }

  function appendChar(ch) {
    if (text.length >= maxLen) { toast(t('Telegrammet är fullt!')); return; }
    if (!allowed.has(ch)) return;
    text += ch;
    feedbackEl.textContent = '';
    render();
  }

  function deleteChar() {
    text = text.slice(0, -1);
    render();
  }

  keyerInstance(cfg, audio, codeMap, {
    onLetter: (ch) => appendChar(ch),
    onUnknown: () => {
      audio.blipErr();
      feedbackEl.textContent = t('Okänd signal – bufferten rensas.');
    },
    onBackspace: (removedSymbol) => { if (!removedSymbol) deleteChar(); },
  });

  // Oscilloskop i nyckelzonen – pulserna syns även med ljudet avstängt.
  document.querySelectorAll('[data-meter]').forEach((c) => attachMeter(audio, c));

  if (spaceBtn) spaceBtn.addEventListener('click', () => appendChar(' '));
  if (delBtn) delBtn.addEventListener('click', deleteChar);
  if (clearBtn) clearBtn.addEventListener('click', () => { text = ''; render(); });

  if (sendBtn) sendBtn.addEventListener('click', async () => {
    const to = recipientEl ? recipientEl.value : '';
    if (!to) { toast(t('Välj en agent att sända till.')); recipientEl?.focus(); return; }
    if (!text.trim()) { feedbackEl.textContent = t('Knappa in något först!'); return; }
    sendBtn.disabled = true;
    try {
      const resp = await postJSON('/api/messages', { to, text });
      audio.blipLock();
      feedbackEl.textContent = t('Telegram skickat till {0}!', resp.to);
      toast(t('Telegram skickat till {0}! 📡', resp.to));
      if (sentList) {
        const li = document.createElement('li');
        li.className = 'rounded-lg border border-olive-700/60 bg-olive-900/60 px-3 py-2';
        li.innerHTML = `<div class="flex items-center gap-2 text-sm">
            <span class="text-stone-400">${escapeHTML(t('till'))}</span><strong>${escapeHTML(resp.to)}</strong>
            <span class="ml-auto text-xs text-stone-500">${escapeHTML(t('nyss'))}</span>
          </div>
          <div class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1">
            <span class="min-w-0 font-semibold text-brass-200 break-words">${escapeHTML(resp.text)}</span>
            <span class="min-w-0 font-mono text-xs tracking-wider text-phosphor/70 break-words">${escapeHTML(resp.morse)}</span>
          </div>`;
        sentList.prepend(li);
        document.querySelector('[data-sent-empty]')?.remove();
      }
      text = '';
      render();
      celebrate(audio);
    } catch (e) {
      feedbackEl.textContent = e.message;
      toast(e.message);
      audio.blipErr();
    } finally {
      sendBtn.disabled = false;
    }
  });

  render();
}

function keyerInstance(cfg, audio, codeMap, callbacks) {
  const rootEl = document.querySelector('[data-keyer]');
  if (!rootEl || rootEl.dataset.keyerReady) return null;
  rootEl.dataset.keyerReady = '1';
  const key = new TelegraphKey({
    root: rootEl,
    audio,
    keyerProfile: keyerProfile(cfg, 'chat'),
    codeToChar: codeMap,
    callbacks,
  });
  key.attach();
  return key;
}

function escapeHTML(s) {
  return String(s).replace(/[&<>"']/g, c => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[c]));
}
