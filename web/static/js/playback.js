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

// words är [[kod,kod],[kod]] (ett ord per sublist). letterChars är valfri
// lista med bokstäverna i ordning (om de är kända) för kodbokspuls.
export function playSequence({ audio, words, timingKey, cfg, tree, lamp, alphabet, letterChars, onLetterDone, onDone }) {
  const timing = timingProfile(cfg, timingKey);
  const help = helpLevel(); // full | last | off
  if (tree) tree.reset();
  let curWi = -1, curLi = -1;
  return audio.playWords(words, timing, {
    onElement(ev) {
      if (lamp) lamp.on();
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
      if (tree && help !== 'off') tree.showFinal(code);
      if (alphabet && letterChars) alphabet.pulse(letterChars[ev.li] || '', 800);
      if (onLetterDone) onLetterDone(ev, letterChars ? letterChars[ev.li] : null);
    },
    done() {
      if (lamp) lamp.off();
      if (alphabet) alphabet.setActive(null);
      if (onDone) onDone();
    },
    stopped() {
      if (lamp) lamp.off();
      if (alphabet) alphabet.setActive(null);
    },
  });
}
