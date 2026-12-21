// telegram.js – spela upp inkommande telegram, gissa, visa facit.
import { parseMorse, postJSON } from './config.js';
import { MorseTree } from './tree.js';
import { AlphabetPanel } from './alphabet.js';
import { attachMeter } from './meter.js';
import { playSequence, makeLamp } from './playback.js';
import { celebrate, toast } from './fx.js';

export function init(cfg, audio) {
  const article = document.querySelector('[data-telegram]');
  if (!article || article.dataset.ready) return;
  article.dataset.ready = '1';

  const id = Number(article.dataset.id);
  const morseStr = article.dataset.morse;
  const decoded = article.dataset.decoded === '1';
  const words = parseMorse(morseStr); // [[kod,...],[kod,...]] per ord
  const letterCount = words.reduce((n, w) => n + w.length, 0);

  const morseDisplay = article.querySelector('[data-morse-display]');
  const treeContainer = article.querySelector('[data-tree]');
  const meterCanvas = article.querySelector('[data-meter]');
  const playBtn = article.querySelector('[data-play]');
  const stopBtn = article.querySelector('[data-stop]');
  const speedGroup = article.querySelector('[data-speed]');
  const crackleBox = article.querySelector('[data-crackle]');
  const guessBox = article.querySelector('[data-guess-box]');
  const guessInput = article.querySelector('[data-guess-input]');
  const guessBtn = article.querySelector('[data-guess]');
  const decodeBtn = article.querySelector('[data-decode]');
  const guessFeedback = article.querySelector('[data-guess-feedback]');
  const revealBox = article.querySelector('[data-reveal-box]');
  const revealText = article.querySelector('[data-reveal-text]');
  const revealMap = article.querySelector('[data-reveal-map]');

  if (meterCanvas) attachMeter(audio, meterCanvas);
  const tree = treeContainer ? new MorseTree(treeContainer, cfg.tree) : null;
  // Eget lamp-element för uppspelningen (phos-ramens prick).
  const lamp = makeLamp(morseDisplay);

  let player = null;

  function currentSpeedKey() {
    const active = speedGroup && speedGroup.querySelector('.seg.is-active');
    const v = active ? active.dataset.speed : 'medium';
    return cfg.chat[v] || cfg.chat.medium;
  }

  function wireSpeed() {
    if (!speedGroup) return;
    speedGroup.querySelectorAll('[data-speed]').forEach((b) => {
      b.addEventListener('click', () => {
        speedGroup.querySelectorAll('[data-speed]').forEach(x => x.classList.remove('is-active'));
        b.classList.add('is-active');
      });
    });
  }
  wireSpeed();

  function play() {
    if (player) player.stop();
    if (crackleBox && crackleBox.checked && localStorage.getItem('ht.crackle') !== '0') {
      audio.crackle(0.9);
    }
    player = playSequence({
      audio, words,
      timingKey: currentSpeedKey(),
      cfg, tree, lamp, alphabet: null, letterChars: null,
      onDone: () => { player = null; },
    });
  }

  if (playBtn) playBtn.addEventListener('click', play);
  if (stopBtn) stopBtn.addEventListener('click', () => { if (player) { player.stop(); player = null; } });

  // Kodboken uppe i sidan (om sidan har en) hjälper vid avkodning.
  const alphabetPanel = document.querySelector('[data-alphabet]');
  const alphabet = alphabetPanel
    ? new AlphabetPanel(alphabetPanel, cfg, audio, cfg.timing.profiles.pattern) : null;

  function reveal(text, morse) {
    if (revealBox) {
      revealBox.classList.remove('hidden');
      revealText.textContent = text;
      if (revealMap) {
        revealMap.innerHTML = '';
        const codeMap = new Map(cfg.alphabet.letters.map(l => [l.char, l.code]));
        const ws = text.split(/\s+/).filter(Boolean);
        ws.forEach((w, wi) => {
          if (wi > 0) {
            const sep = document.createElement('span');
            sep.className = 'text-stone-500 self-center';
            sep.textContent = '/';
            revealMap.appendChild(sep);
          }
          for (const ch of w) {
            const chip = document.createElement('span');
            chip.className = 'chip-letter';
            const letter = document.createElement('b');
            letter.className = 'cl-char';
            letter.textContent = ch;
            const code = document.createElement('span');
            code.className = 'cl-code';
            code.textContent = codeMap.get(ch) || '?';
            chip.append(letter, code);
            revealMap.appendChild(chip);
          }
        });
      }
    }
    if (guessBox) guessBox.classList.add('hidden');
    if (morseDisplay) morseDisplay.textContent = morse || morseStr;
  }

  if (decoded) {
    reveal(article.dataset.revealed, morseStr);
  } else if (guessBtn) {
    guessBtn.addEventListener('click', async () => {
      const text = guessInput.value.trim();
      if (!text) { guessFeedback.textContent = 'Skriv en gissning först!'; return; }
      try {
        const resp = await postJSON(`/api/messages/${id}/guess`, { text });
        if (resp.correct) {
          celebrate(audio);
          reveal(resp.text, resp.morse);
          toast('Rätt avkodat! Bra jobbat, agent!');
        } else {
          audio.blipErr();
          guessFeedback.textContent = 'Inte riktigt! Lyssna en gång till och försök igen.';
        }
      } catch (e) {
        guessFeedback.textContent = e.message;
      }
    });
    guessInput.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') { e.preventDefault(); guessBtn.click(); }
    });
  }

  if (decodeBtn) decodeBtn.addEventListener('click', async () => {
    try {
      const resp = await postJSON(`/api/messages/${id}/decode`, {});
      reveal(resp.text, resp.morse);
    } catch (e) {
      toast(e.message);
    }
  });

  // Kom ihåg raus-inställningen.
  if (crackleBox) {
    crackleBox.checked = localStorage.getItem('ht.crackle') === '1';
    crackleBox.addEventListener('change', () => {
      localStorage.setItem('ht.crackle', crackleBox.checked ? '1' : '0');
    });
  }

  if (letterCount === 0 && morseDisplay) {
    morseDisplay.textContent = '(tomt telegram)';
  }
}
