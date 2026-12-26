// telegram.js – spela upp inkommande telegram, avkoda (helt eller en bokstav
// i taget) och visa facit.
import { parseMorse, postJSON, codeToCharMap, charToCodeMap } from './config.js';
import { MorseTree } from './tree.js';
import { attachMeter } from './meter.js';
import { playSequence, buildChoiceSet, renderChoices, stepMode, setStepMode } from './playback.js';
import { celebrate, toast, shake } from './fx.js';
import { t } from './i18n.js';

export function init(cfg, audio) {
  const article = document.querySelector('[data-telegram]');
  if (!article || article.dataset.ready) return;
  article.dataset.ready = '1';
  const $ = (sel) => article.querySelector(sel);

  const id = Number(article.dataset.id);
  const words = parseMorse(article.dataset.morse).filter(w => w.length);
  // Siffrorna är med i trädet och bland svaren bara när telegrammet har några.
  const known = codeToCharMap(cfg.radio.letters);
  const signs = words.flat().every(code => known.has(code)) ? cfg.radio.letters : cfg.radio.full;
  const codeMap = codeToCharMap(signs);
  const charMap = charToCodeMap(signs);
  // Alla bokstäver i ordning, oberoende av ord.
  const letters = words.flatMap((w, wi) => w.map((code, li) => ({ wi, li, code, char: codeMap.get(code) })));

  const lettersEl = $('[data-letters]');
  const countEl = $('[data-letter-count]');
  const playBtn = $('[data-play]');
  const crackleBox = $('[data-crackle]');
  const guessBox = $('[data-guess-box]');
  const wholeEl = $('[data-guess-whole]');
  const choicesEl = $('[data-choices]');
  const guessInput = $('[data-guess-input]');
  const guessBtn = $('[data-guess]');
  const feedbackEl = $('[data-guess-feedback]');
  const decodeBtn = $('[data-decode]');
  const stepGroup = $('[data-step-mode]');
  const speedGroup = $('[data-speed-group]');

  attachMeter(audio, $('[data-meter]'));
  const tree = new MorseTree($('[data-tree]'), signs.tree);

  let player = null;
  let solved = 0;        // avkodade bokstäver i läget "En i taget"
  let revealed = false;
  let sending = false;

  // ---- Bokstavsrutorna ----
  const tiles = letters.map((l) => {
    const tile = document.createElement('span');
    tile.className = 'tele-tile';
    const ch = document.createElement('b');
    ch.className = 'tele-char';
    ch.textContent = '·';
    const code = document.createElement('span');
    code.className = 'tele-code';
    for (const s of l.code) {
      const sym = document.createElement('i');
      sym.className = s === '.' ? 'sym-dit' : 'sym-dah';
      code.appendChild(sym);
    }
    code.setAttribute('role', 'img');
    code.setAttribute('aria-label', l.code);
    tile.append(ch, code);
    return tile;
  });
  words.forEach((w, wi) => {
    const group = document.createElement('span');
    group.className = 'tele-word';
    letters.forEach((l, i) => { if (l.wi === wi) group.appendChild(tiles[i]); });
    lettersEl.appendChild(group);
  });
  if (!letters.length) lettersEl.textContent = t('(tomt telegram)');

  function fillTile(i) {
    tiles[i].classList.add('is-solved');
    tiles[i].firstChild.textContent = letters[i].char || '?';
  }
  // Rullar bara i rutan – sidan ska stå still.
  function showTile(i) {
    const t = tiles[i].getBoundingClientRect(), box = lettersEl.getBoundingClientRect();
    if (t.top < box.top || t.bottom > box.bottom) lettersEl.scrollTop += t.top - box.top - 4;
  }
  function clearMarks() {
    lettersEl.querySelectorAll('.is-playing, .is-played, .is-on').forEach(e => e.classList.remove('is-playing', 'is-played', 'is-on'));
  }
  // Markeringen följer signalen: rutan lyser och varje prick/streck tänds.
  function markElement(i, symbol) {
    if (!tiles[i].classList.contains('is-playing')) {
      lettersEl.querySelector('.is-playing')?.classList.replace('is-playing', 'is-played');
      tiles[i].classList.add('is-playing');
      showTile(i);
    }
    tiles[i].lastChild.children[symbol].classList.add('is-on');
  }

  // ---- Uppspelning ----
  const stepping = () => !revealed && stepMode() && canStep;
  // Tecken som saknas i kodboken går inte att välja – då spelas allt i ett.
  const canStep = letters.length > 0 && letters.every(l => l.char);

  function stop() {
    if (player) player.stop();
    player = null;
  }

  function play() {
    if (!letters.length) return;
    stop();
    clearMarks();
    if (stepping() && solved >= letters.length) { submitSteps(); return; }
    if (crackleBox.checked) audio.crackle(0.9);
    const first = stepping() ? solved : 0;
    const speed = speedGroup.querySelector('.is-active')?.dataset.speed;
    player = playSequence({
      audio, cfg, tree,
      words: stepping() ? [[letters[solved].code]] : words,
      timingKey: cfg.chat[speed] || cfg.chat.medium,
      lamp: {
        on: () => playBtn.classList.add('is-playing'),
        off: () => playBtn.classList.remove('is-playing'),
      },
      follow: {
        on: (ev) => markElement(first + letters.findIndex(l => l.wi === ev.wi && l.li === ev.li), ev.i),
        clear: clearMarks,
      },
      onDone: () => {
        player = null;
        if (stepping()) feedbackEl.textContent = t('Vilken bokstav var det?');
      },
    });
    if (stepping()) feedbackEl.textContent = t('Lyssna noga…');
  }
  playBtn.addEventListener('click', play);
  $('[data-stop]').addEventListener('click', stop);
  speedGroup.querySelectorAll('[data-speed]').forEach((b) => b.addEventListener('click', () => {
    speedGroup.querySelectorAll('[data-speed]').forEach(x => x.classList.toggle('is-active', x === b));
  }));

  // ---- En bokstav i taget ----
  function showStep() {
    tiles.forEach((t, i) => t.classList.toggle('is-current', stepping() && i === solved));
    if (countEl) countEl.textContent = stepping() ? `${solved}/${letters.length}` : '';
    if (!stepping() || solved >= letters.length) return;
    showTile(solved);
    renderChoices(choicesEl, buildChoiceSet([letters[solved].char], [...charMap.keys()], charMap, 6));
  }

  function syncMode() {
    stepGroup.classList.toggle('hidden', revealed || !canStep);
    stepGroup.querySelectorAll('[data-step]').forEach(b => b.classList.toggle('is-active', (b.dataset.step === '1') === stepMode()));
    wholeEl.classList.toggle('hidden', stepping());
    choicesEl.classList.toggle('hidden', !stepping());
    showStep();
  }
  stepGroup.querySelectorAll('[data-step]').forEach((b) => b.addEventListener('click', () => {
    stop();
    setStepMode(b.dataset.step === '1');
    feedbackEl.textContent = stepping() ? t('Tryck på Spela upp – en bokstav i taget.') : '';
    syncMode();
  }));

  choicesEl.addEventListener('click', (e) => {
    const b = e.target.closest('[data-choice]');
    if (!b || !stepping() || solved >= letters.length) return;
    if (b.dataset.choice !== letters[solved].char) {
      audio.blipErr();
      shake(b);
      feedbackEl.textContent = t('Inte riktigt – lyssna en gång till!');
      return;
    }
    stop();
    audio.blipOK();
    fillTile(solved++);
    showStep();
    if (solved >= letters.length) { submitSteps(); return; }
    feedbackEl.textContent = t('Rätt! Nästa bokstav…');
    const at = solved;
    setTimeout(() => { if (stepping() && solved === at && !player) play(); }, 600);
  });

  // Alla bokstäver är rätt: servern markerar telegrammet som avkodat.
  async function submitSteps() {
    if (sending) return;
    sending = true;
    const text = words.map(w => w.map(code => codeMap.get(code)).join('')).join(' ');
    try {
      let resp = await postJSON(`/api/messages/${id}/guess`, { text });
      // Skiljer sig den sparade texten från signalen ska barnet ändå inte fastna.
      if (!resp.correct) resp = await postJSON(`/api/messages/${id}/decode`, {});
      win(resp);
    } catch (e) {
      feedbackEl.textContent = t('{0} Tryck på Spela upp för att försöka igen.', e.message);
    } finally {
      sending = false;
    }
  }

  // ---- Hela telegrammet ----
  guessBtn.addEventListener('click', async () => {
    const text = guessInput.value.trim();
    if (!text) { feedbackEl.textContent = t('Skriv en gissning först!'); return; }
    try {
      const resp = await postJSON(`/api/messages/${id}/guess`, { text });
      if (resp.correct) { win(resp); return; }
      audio.blipErr();
      feedbackEl.textContent = t('Inte riktigt! Lyssna en gång till och försök igen.');
    } catch (e) {
      feedbackEl.textContent = e.message;
    }
  });
  guessInput.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') { e.preventDefault(); guessBtn.click(); }
  });

  decodeBtn.addEventListener('click', async () => {
    try {
      const resp = await postJSON(`/api/messages/${id}/decode`, {});
      stop();
      reveal(resp.text, resp.secret);
    } catch (e) {
      toast(e.message);
    }
  });

  function win({ text, secret }) {
    stop();
    celebrate(audio);
    reveal(text, secret);
    toast(secret ? t('Rätt avkodat! Men … går det att läsa?') : t('Rätt avkodat! Bra jobbat, agent!'));
  }

  function reveal(text, secret) {
    $('[data-crack-link]').classList.toggle('hidden', !secret);
    revealed = true;
    $('[data-reveal-box]').classList.remove('hidden');
    $('[data-reveal-text]').textContent = text;
    letters.forEach((_, i) => fillTile(i));
    guessBox.classList.add('hidden');
    $('[data-feedback-row]').classList.add('hidden');
    syncMode();
  }

  // Kom ihåg raus-inställningen.
  crackleBox.checked = localStorage.getItem('ht.crackle') === '1';
  crackleBox.addEventListener('change', () => {
    localStorage.setItem('ht.crackle', crackleBox.checked ? '1' : '0');
  });

  if (article.dataset.decoded === '1') reveal(article.dataset.revealed, article.dataset.secret === '1');
  else syncMode();
}
