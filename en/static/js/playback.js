// playback.js – gemensam uppspelning med lampa, träd, kodbok och VU.
// Används av träning (lyssna) och telegramuppspelning.
import { timingProfile } from './config.js';
import { helpLevel } from './fx.js';

export function makeLamp(el) {
  return {
    on() { el && el.classList.add('is-on'); },
    off() { el && el.classList.remove('is-on'); },
  };
}

function shuffle(arr) {
  const a = [...arr];
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

// buildChoiceSet ger bokstavsknapparna för ett svar: rätt bokstäver är alltid
// med, distraktorer väljs helst med samma kodlängd (förväxlingsbara).
export function buildChoiceSet(answers, letters, charMap, min) {
  const targets = [...new Set(answers)];
  const len = (ch) => (charMap.get(ch) || '').length;
  const pool = letters.filter(ch => !targets.includes(ch));
  const lengths = new Set(targets.map(len));
  const sameLen = shuffle(pool.filter(ch => lengths.has(len(ch))));
  const rest = shuffle(pool.filter(ch => !lengths.has(len(ch))));
  return shuffle([...targets, ...sameLen, ...rest].slice(0, Math.max(min, targets.length)));
}

export function renderChoices(el, letters) {
  if (!el) return;
  el.replaceChildren(...letters.map((ch) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'choice-btn';
    b.dataset.choice = ch;
    b.textContent = ch;
    return b;
  }));
}

// "En i taget": en bokstav spelas och besvaras innan nästa. Valet delas
// mellan träningen och telegrammen.
export const stepMode = () => localStorage.getItem('ht.step') === '1';
export const setStepMode = (on) => localStorage.setItem('ht.step', on ? '1' : '0');

// words är [[kod,kod],[kod]] (ett ord per sublist). letterChars är valfri
// lista med bokstäverna i ordning (om de är kända) för kodbokspuls. follow
// får { on(ev), letter(ev), clear() } och låter en markering följa signalen.
export function playSequence({ audio, words, timingKey, cfg, tree, lamp, alphabet, letterChars, onLetterDone, onDone, onStopped, follow }) {
  const timing = timingProfile(cfg, timingKey);
  const help = helpLevel(); // full | last | off
  if (tree) tree.reset();
  let curWi = -1, curLi = -1;
  return audio.playWords(words, timing, {
    onElement(ev) {
      if (lamp) lamp.on();
      if (follow) follow.on(ev);
      if (ev.wi !== curWi || ev.li !== curLi) {
        curWi = ev.wi; curLi = ev.li;
        if (tree && help === 'full') tree.beginLetter(words[ev.wi][ev.li]);
        if (alphabet && letterChars) alphabet.setActive(letterChars[ev.li] || null);
      }
      if (tree && help === 'full') tree.highlightStep(ev.i, ev.symbol);
    },
    offElement(ev) {
      if (tree && help === 'full') tree.litNode(ev.i);
    },
    onLetter(ev) {
      const code = words[ev.wi][ev.li];
      if (follow && follow.letter) follow.letter(ev);
      if (tree && help !== 'off') tree.showFinal(code);
      if (alphabet && letterChars) alphabet.pulse(letterChars[ev.li] || '', 800);
      if (onLetterDone) onLetterDone(ev, letterChars ? letterChars[ev.li] : null);
    },
    done() {
      if (follow) follow.clear();
      if (lamp) lamp.off();
      if (alphabet) alphabet.setActive(null);
      if (onDone) onDone();
    },
    stopped() {
      if (follow) follow.clear();
      if (onStopped) onStopped();
      if (lamp) lamp.off();
      if (alphabet) alphabet.setActive(null);
    },
  });
}
