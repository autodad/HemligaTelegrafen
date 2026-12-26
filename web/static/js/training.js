// training.js – spelläge 1: träningsuppdrag med progression.
import { guest, codeToCharMap, charToCodeMap, keyerProfile, levelById, postJSON, getJSON } from './config.js';
import { TelegraphKey } from './keyer.js';
import { MorseTree } from './tree.js';
import { AlphabetPanel } from './alphabet.js';
import { attachMeter } from './meter.js';
import { playSequence, buildChoiceSet, renderChoices, stepMode, setStepMode } from './playback.js';
import { toast, celebrate, stars, shake, flash, placeHelpButtons } from './fx.js';
import { queueResult } from './results-queue.js';
import { t } from './i18n.js';

const root = document.querySelector('[data-training]');

export function init(cfg, audio) {
  if (!root) return;

  const treeContainer = document.querySelector('[data-tree]');
  let tree = null;
  if (treeContainer) tree = new MorseTree(treeContainer, cfg.tree);
  // Trädsektionen i fusk-panelen (göms när man nycklar bokstäver).
  const treePanel = document.querySelector('[data-tree-panel]');
  // Agent-svårighetsgraden har ingen fusk-panel – alphabet kan saknas.
  const alphaEl = document.querySelector('[data-alphabet]');
  const alphabet = alphaEl
    ? new AlphabetPanel(alphaEl, cfg, audio, cfg.timing.profiles.pattern, {
        onPick: (ch) => {
          // Kodbokens kort tänder bokstavens väg i avkodningsträdet.
          const code = alphaEl.querySelector(`[data-char="${ch}"]`)?.dataset.code;
          if (code && tree) tree.flashLetter(code, 260);
        },
      })
    : null;
  // Oscilloskop i kontrollzonen – syns även med öppen fusk-lapp.
  root.querySelectorAll('[data-meter]').forEach((c) => attachMeter(audio, c));

  const levelList = root.querySelector('[data-level-list]');
  const missionEl = root.querySelector('[data-mission]');
  const titleEl = root.querySelector('[data-mission-title]');
  const subEl = root.querySelector('[data-mission-sub]');
  const slotsEl = root.querySelector('[data-slots]');
  const answerSlotsEl = root.querySelector('[data-answer-slots]');
  const targetLabel = root.querySelector('[data-target-label]');
  const feedbackEl = root.querySelector('[data-feedback]');
  const listenTools = root.querySelector('[data-listen-tools]');
  const sendTools = root.querySelector('[data-send-tools]');
  const summaryEl = root.querySelector('[data-summary]');
  const taskArea = root.querySelector('[data-task-area]');
  const stripEl = root.querySelector('[data-input-strip]');
  const controlsEl = root.querySelector('[data-controls]');
  const sendStrip = root.querySelector('[data-send-strip]');
  const listenStrip = root.querySelector('[data-listen-strip]');
  const choicesEl = root.querySelector('[data-listen-choices-row]');
  const dotsEl = root.querySelector('[data-prompt-dots]');
  const backBtn = root.querySelector('[data-mission-back]');
  const playBtn = root.querySelector('[data-play]');

  let mission = null; // { stop } från initMissionFlow

  function setTopbarMission(on) {
    if (backBtn) backBtn.classList.toggle('hidden', !on);
    if (dotsEl) { dotsEl.classList.toggle('hidden', !on); dotsEl.classList.toggle('flex', on); }
    // Inne i ett spel gömmer sig bannern (CSS: body.in-game).
    document.body.classList.toggle('in-game', on);
  }

  // Nivå 8 har egna tecken: då visas dess träd och alla kort i kodboken.
  // Övriga nivåer och uppdragslistan har det vanliga trädet utan siffror.
  function useLevelAlphabet(level) {
    tree?.setRoot(level?.tree || cfg.tree);
    const own = !!level?.alphabet;
    alphaEl?.querySelector('[data-alpha-grid]')?.classList.toggle('alpha-wide', own);
    alphaEl?.querySelectorAll('[data-extra-char]').forEach((el) => el.classList.toggle('hidden', !own));
  }

  function backToList() {
    useLevelAlphabet(null);
    mission?.stop();
    missionEl.classList.add('hidden');
    levelList.classList.remove('hidden');
    summaryEl.classList.add('hidden');
    setTopbarMission(false);
    if (titleEl) titleEl.textContent = t('Träningsuppdrag');
    // Trädet och kodboken tillbaka i panelen när uppdraget är över.
    if (treePanel) { treePanel.classList.remove('hidden'); tree?.refreshCamera?.(); }
    document.querySelector('[data-alphabet]')?.classList.remove('hidden');
    placeHelpButtons();
    if (alphabet) { alphabet.setAllEnabled(); alphabet.setGuide(null); }
    refreshFromServer();
  }
  if (backBtn) backBtn.addEventListener('click', backToList);

  async function refreshFromServer() {
    try {
      const p = await getJSON('/api/progress');
      const byId = new Map(p.levels.map(l => [l.id, l]));
      levelList.querySelectorAll('[data-level-card]').forEach((card) => {
        const lvl = byId.get(Number(card.dataset.levelId));
        if (!lvl) return;
        const locked = !lvl.unlocked;
        card.dataset.locked = locked ? '1' : '0';
        card.classList.toggle('level-locked', locked);
        // Båda tillstånden finns alltid i kortet (mallen renderar chip OCH
        // knappar) – här växlas bara synligheten, så en nivå som låses upp
        // i farten får sina startknappar direkt utan omladdning.
        card.querySelectorAll('[data-start-mission]').forEach((b) => b.classList.toggle('hidden', locked));
        const chip = card.querySelector('[data-level-locked-chip]');
        if (chip) chip.classList.toggle('hidden', !locked);
        const sendEl = card.querySelector('[data-level-stars-send]');
        const listenEl = card.querySelector('[data-level-stars-listen]');
        if (sendEl) sendEl.textContent = stars(lvl.sendStars);
        if (listenEl) listenEl.textContent = stars(lvl.listenStars);
      });
    } catch (e) { /* tyst */ }
  }

  // ---- uppdragsflödet ligger i initMissionFlow nedan ----
  mission = initMissionFlow({
    cfg, audio, tree, alphabet, treePanel, useLevelAlphabet,
    els: { levelList, missionEl, titleEl, subEl, slotsEl, answerSlotsEl, targetLabel, feedbackEl,
      listenTools, sendTools, summaryEl, taskArea, stripEl, controlsEl,
      sendStrip, listenStrip, choicesEl, dotsEl, backBtn, playBtn },
    refreshFromServer,
    backToList,
    setTopbarMission,
  });
  // Gästens sida är ritad utan framsteg.
  if (guest) refreshFromServer();
}


// Kodord som betyder något på riktigt: förklaringen visas när de är lösta.
const SECRET_CODES = { 73: t('Hemligt kodord! 73 betyder ”vänliga hälsningar” på radiospråk.') };

function initMissionFlow(ctx) {
  const { cfg, audio, tree, alphabet, treePanel, useLevelAlphabet, els, refreshFromServer, backToList, setTopbarMission } = ctx;
  const { levelList, missionEl, titleEl, subEl, slotsEl, answerSlotsEl, targetLabel, feedbackEl,
    listenTools, sendTools, summaryEl, taskArea, stripEl, controlsEl,
    sendStrip, listenStrip, choicesEl, dotsEl, playBtn } = els;
  // Tecknen följer nivån som spelas (sätts i startMission).
  let codeMap = codeToCharMap(cfg);
  let charMap = charToCodeMap(cfg);
  const targetWordEl = root.querySelector('[data-target-word]');
  const keyerWordEl = root.querySelector('[data-keyer-word]');

  let key = null;
  let state = null;
  let player = null;
  let lastMission = null;
  const lastPrompt = new Map(); // nivå -> senaste ordet, även mellan uppdrag

  // Summeringsknapparna efter ett klart uppdrag.
  const summaryBack = document.querySelector('[data-summary-back]');
  const summaryAgain = document.querySelector('[data-summary-again]');
  if (summaryBack) summaryBack.addEventListener('click', backToList);
  if (summaryAgain) {
    summaryAgain.addEventListener('click', () => {
      if (lastMission) startMission(lastMission.levelId, lastMission.mode);
      else backToList();
    });
  }

  levelList.addEventListener('click', (e) => {
    const btn = e.target.closest('[data-start-mission]');
    if (!btn) return;
    startMission(btn.closest('[data-level-card]').dataset.levelId, btn.dataset.startMission);
  });

  function pickPrompts(level, count) {
    const pool = [...(level.words || [])];
    const out = [];
    let last = lastPrompt.get(level.id) ?? null;
    for (let i = 0; i < count && pool.length; i++) {
      let idx = Math.floor(Math.random() * pool.length);
      if (pool[idx] === last && pool.length > 1) idx = (idx + 1) % pool.length;
      const [word] = pool.splice(idx, 1);
      out.push(word);
      last = word;
    }
    lastPrompt.set(level.id, last);
    return out;
  }

  function updatePromptDots() {
    if (!dotsEl || !state) return;
    dotsEl.innerHTML = '';
    state.prompts.forEach((_, i) => {
      const d = document.createElement('span');
      d.className = 'prompt-dot' +
        (i < state.idx ? ' prompt-done' : i === state.idx ? ' prompt-current' : '');
      dotsEl.appendChild(d);
    });
  }

  // Summeringen ersätter spelytan (uppgift/inmatning/kontroller).
  function showSummary(show) {
    summaryEl?.classList.toggle('hidden', !show);
    taskArea?.classList.toggle('hidden', show);
    stripEl?.classList.toggle('hidden', show);
    feedbackEl?.classList.toggle('hidden', show);
    controlsEl?.classList.toggle('hidden', show);
  }

  function setStripMode(mode) {
    const send = mode === 'send';
    if (sendStrip) { sendStrip.classList.toggle('hidden', !send); sendStrip.classList.toggle('flex', send); }
    if (listenStrip) { listenStrip.classList.toggle('hidden', send); listenStrip.classList.toggle('flex', !send); }
  }

  function startMission(levelId, mode) {
    const level = levelById(cfg, levelId);
    if (!level) return;
    const card = levelList.querySelector(`[data-level-card][data-level-id="${levelId}"]`);
    if (card && card.dataset.locked === '1') { toast(t('Nivån är låst – klara föregående nivå först!')); return; }
    const prompts = pickPrompts(level, level.prompts || 5);
    if (!prompts.length) { toast(t('Nivån saknar ord just nu.')); return; }

    const signs = level.alphabet ? { alphabet: { letters: level.alphabet } } : cfg;
    codeMap = codeToCharMap(signs);
    charMap = charToCodeMap(signs);
    useLevelAlphabet(level);

    levelList.classList.add('hidden');
    missionEl.classList.remove('hidden');
    showSummary(false);
    feedbackEl.textContent = '';
    if (setTopbarMission) setTopbarMission(true);
    updatePromptDots();

    state = {
      level, mode,
      prompts,
      idx: 0, firstTry: 0, mistakes: 0,
      prompt: '', slotIndex: 0, promptMistakes: 0, choiceSets: new Map(),
    };
    lastMission = { levelId: level.id, mode };
    titleEl.textContent = t('Nivå {0} · {1} — {2}', level.id, level.name, mode === 'send' ? t('Skicka') : t('Lyssna'));
    // En kort prompt räcker: feedback-raden visar "Din tur!…" / "Lyssna noga…".
    subEl.textContent = '';

    if (mode === 'send') {
      listenTools.classList.add('hidden');
      sendTools.classList.remove('hidden');
      slotsEl?.classList.remove('hidden');
      setupKeyer(level);
    } else {
      sendTools.classList.add('hidden');
      listenTools.classList.remove('hidden');
      slotsEl?.classList.add('hidden'); // svaret byggs i inmatningsraden
      if (alphabet) alphabet.setEnabled(level.letters);
    }
    const listenChoices = root?.querySelector('[data-listen-choices]');
    if (listenChoices) listenChoices.classList.toggle('hidden', mode !== 'listen');
    setStripMode(mode);
    // Nybörjarvyn: när man ska nyckla bokstäver behövs inget avkodningsträd
    // – det tar för mycket plats så att nyckeln hamnar utanför skärmen.
    // Kodboken är kvar. I lyssna-läget är det tvärtom: trädet behövs som
    // stöd, men kodboken bara tar plats.
    if (treePanel && document.body.dataset.difficulty === 'nyborjare') {
      treePanel.classList.toggle('hidden', mode === 'send');
      tree?.refreshCamera?.();
    }
    const alphaPanelEl = document.querySelector('[data-alphabet]');
    if (alphaPanelEl && document.body.dataset.difficulty === 'nyborjare') {
      alphaPanelEl.classList.toggle('hidden', mode === 'listen');
    }
    placeHelpButtons();
    // I lyssna-läget är uppgiftsrutan tom (prompten står i feedbackraden)
    // – göm hela rutan i stället för att visa en tom box.
    taskArea?.classList.toggle('hidden', mode === 'listen');
    if (tree) tree.reset();
    nextPrompt();
  }

  function setupKeyer(level) {
    if (!key) {
      key = new TelegraphKey({
        root: document.querySelector('[data-keyer]'),
        audio,
        keyerProfile: keyerProfile(cfg, level.keyer || 'level1'),
        codeToChar: codeMap,
        callbacks: {
          onLetter: (ch) => handleKeyedLetter(ch),
          onUnknown: () => {
            audio.blipErr();
            feedbackEl.textContent = t('Okänd signal! Bufferten rensas – försök igen.');
          },
        },
      });
      key.attach();
    } else {
      // Toleranserna följer nivån som spelas.
      key.kp = keyerProfile(cfg, level.keyer || 'level1');
      key.codeToChar = codeMap;
    }
  }


  function handleKeyedLetter(ch) {
    if (!state || state.mode !== 'send') return;
    const expected = state.prompt[state.slotIndex];
    if (ch === expected) {
      audio.blipOK();
      fillSlot(slotsEl, state.slotIndex, ch, true);
      advanceSlot();
      renderTargets();
      updateGuide();
      if (state.slotIndex >= state.prompt.length) promptSolved();
    } else {
      audio.blipErr();
      state.mistakes++;
      state.promptMistakes++;
      feedbackEl.textContent = t('Hmm, det blev en annan signal. Försök igen!');
      shake(slotsEl);
    }
  }

  function updateGuide() {
    if (!state || state.mode !== 'send') return;
    if (state.slotIndex >= state.prompt.length) {
      key.setExpected(null);
      if (alphabet) alphabet.setGuide(null);
      return;
    }
    const expectedCh = state.prompt[state.slotIndex];
    key.setExpected(charMap.get(expectedCh));
    key.clear();
    if (alphabet) alphabet.setGuide(expectedCh);
  }

  function fillSlot(el, i, ch, ok) {
    const s = el && el.querySelector(`[data-i="${i}"]`);
    if (s) { s.textContent = ch; s.classList.add(ok ? 'slot-ok' : 'slot-bad'); }
  }

  // ---- Meningar (nivå 7) ----
  // slotIndex pekar in i prompten, där orden skiljs av mellanslag. Barnet
  // behöver aldrig sända mellanslaget: det hoppas över av sig självt, så
  // pausen mellan orden får vara hur kort eller lång som helst.
  const isSentence = () => state.prompt.includes(' ');
  const wordIndex = () => state.prompt.slice(0, state.slotIndex).split(' ').length - 1;

  function advanceSlot() {
    state.slotIndex++;
    if (state.prompt[state.slotIndex] === ' ') state.slotIndex++;
  }

  // Rutorna grupperas per ord, så att en mening radbryts mellan orden.
  function renderSlots(el, filled = '') {
    if (!el) return;
    el.innerHTML = '';
    el.classList.toggle('slots-sentence', isSentence());
    let i = 0;
    for (const word of state.prompt.split(' ')) {
      const group = document.createElement('span');
      group.className = 'slot-word';
      for (let n = 0; n < word.length; n++, i++) {
        const s = document.createElement('span');
        s.className = 'slot' + (filled[i] ? ' slot-filled' : '');
        s.dataset.i = i;
        s.textContent = filled[i] || '·';
        group.appendChild(s);
      }
      i++; // mellanslaget
      el.appendChild(group);
    }
  }

  // Målordet/meningen i sänd-läget; i en mening lyser ordet man är på.
  function renderTargets() {
    const sentence = isSentence();
    const current = wordIndex();
    for (const el of [targetWordEl, keyerWordEl]) {
      if (!el) continue;
      el.innerHTML = '';
      el.classList.toggle('target-sentence', sentence);
      state.prompt.split(' ').forEach((word, i) => {
        if (i) el.append(' ');
        const s = document.createElement('span');
        s.textContent = word;
        if (sentence && i === current) s.className = 'target-current';
        el.appendChild(s);
      });
      el.classList.remove('hidden');
    }
  }

  function nextPrompt() {
    if (!state) return;
    if (state.idx >= state.prompts.length) return finishMission();
    state.prompt = state.prompts[state.idx];
    state.slotIndex = 0;
    state.promptMistakes = 0;
    state.choiceSets.clear();
    feedbackEl.textContent = t('Uppdrag {0} av {1}!', state.idx + 1, state.prompts.length);
    updatePromptDots();
    if (state.mode === 'send') {
      // Målordet syns både i uppgiftszonen och (med öppen fusk-lapp) i nyckelzonen.
      targetLabel.textContent = isSentence()
        ? t('Nyckla meningen – en bokstav i taget:')
        : t('Nyckla detta ord – en bokstav i taget:');
      renderTargets();
      renderSlots(slotsEl);
      updateGuide();
    } else {
      // Prompten står i feedback-raden ("Din tur! Välj bokstaven du hörde.")
      targetLabel.textContent = '';
      // Ordet visas ALDRIG i lyssna-läget – då lyssnar man och följer
      // trädet/oscilloskopet i stället.
      if (targetWordEl) targetWordEl.classList.add('hidden');
      if (keyerWordEl) keyerWordEl.classList.add('hidden');
      renderSlots(answerSlotsEl);
      showChoices();
      playCurrent();
    }
  }


  // Lyssna-läget: en STABIL uppsättning bokstavsknappar per ord – samma
  // knappar på samma platser genom hela ordet (inget som hoppar runt).
  // Rätt bokstav är alltid med; distraktorer väljs helst med samma
  // kodelängd (förväxlingsbara).
  // Knapparna byggs EN gång per ord och byter aldrig plats inom ordet.
  function showChoices() {
    const wi = wordIndex();
    if (!state.choiceSets.has(wi)) {
      state.choiceSets.set(wi, buildChoiceSet(state.prompt.split(' ')[wi], state.level.letters, charMap, 4));
    }
    renderChoices(choicesEl, state.choiceSets.get(wi));
  }

  if (choicesEl) choicesEl.addEventListener('click', (e) => {
    const b = e.target.closest('[data-choice]');
    if (!b || !state || state.mode !== 'listen') return;
    const ch = b.dataset.choice;
    const target = state.prompt[state.slotIndex];
    if (ch === target) {
      audio.blipOK();
      fillSlot(answerSlotsEl, state.slotIndex, ch, true);
      const word = wordIndex();
      advanceSlot();
      if (state.slotIndex >= state.prompt.length) promptSolved();
      else {
        if (wordIndex() !== word) showChoices();
        if (stepMode()) playNextLetter();
      }
    } else {
      state.mistakes++;
      state.promptMistakes++;
      audio.blipErr();
      shake(b);
      feedbackEl.textContent = t('Inte riktigt – lyssna en gång till!');
    }
  });

  // I läget "En i taget" spelas nästa bokstav av sig själv efter rätt svar.
  function playNextLetter() {
    const current = state, at = state.slotIndex, prompt = state.prompt;
    feedbackEl.textContent = t('Rätt! Nästa bokstav…');
    setTimeout(() => {
      if (state === current && state.prompt === prompt && state.slotIndex === at && stepMode()) playCurrent();
    }, 600);
  }

  // markSlot låter en markering följa signalen genom svarsrutorna.
  function markSlot(i) {
    answerSlotsEl?.querySelectorAll('.is-playing').forEach(s => s.classList.remove('is-playing'));
    if (i !== null) answerSlotsEl?.querySelector(`[data-i="${i}"]`)?.classList.add('is-playing');
  }

  function playCurrent() {
    if (!state || state.slotIndex >= state.prompt.length) return;
    if (player) player.stop();
    // En mening spelas från ordet man är på, så att det går att ta om ett
    // ord i taget utan att lyssna igenom allt igen.
    const single = stepMode();
    let pos = single ? state.slotIndex : state.prompt.lastIndexOf(' ', state.slotIndex) + 1;
    const slots = []; // rutans nummer för varje spelad bokstav
    const words = (single ? [state.prompt[pos]] : state.prompt.slice(pos).split(' ')).map((word) => {
      slots.push([...word].map((_, n) => pos + n));
      pos += word.length + 1;
      return [...word].map(ch => charMap.get(ch));
    });
    player = playSequence({
      audio, words,
      timingKey: state.level.listen,
      cfg, tree, alphabet,
      follow: { on: (ev) => markSlot(slots[ev.wi][ev.li]), clear: () => markSlot(null) },
      letterChars: null, // lyssna-läge: svaret ska inte synas i kodboken
      lamp: {
        on: () => { if (playBtn) playBtn.classList.add('is-playing'); },
        off: () => { if (playBtn) playBtn.classList.remove('is-playing'); },
      },
      onDone: () => {
        player = null;
        if (feedbackEl.textContent === t('Lyssna noga…')) feedbackEl.textContent = t('Din tur! Välj bokstaven du hörde.');
      },
      onStopped: () => { player = null; },
    });
    feedbackEl.textContent = t('Lyssna noga…');
  }
  if (playBtn) playBtn.addEventListener('click', playCurrent);

  const stepBtn = root.querySelector('[data-step]');
  const syncStep = () => stepBtn?.setAttribute('aria-pressed', stepMode() ? 'true' : 'false');
  stepBtn?.addEventListener('click', () => {
    setStepMode(!stepMode());
    syncStep();
    if (state && state.mode === 'listen') playCurrent();
  });
  syncStep();

  // Ångra/rensa i inmatningsraden – lägeskänsligt (valknapparna är stabila).
  root.querySelectorAll('[data-undo-answer]').forEach((b) => b.addEventListener('click', () => {
    if (!state) return;
    if (state.mode === 'send') { if (key) key.backspace(); return; }
    if (state.slotIndex > 0) {
      const word = wordIndex();
      state.slotIndex--;
      if (state.prompt[state.slotIndex] === ' ') state.slotIndex--;
      renderSlots(answerSlotsEl, state.prompt.slice(0, state.slotIndex));
      if (wordIndex() !== word) showChoices();
    }
  }));
  root.querySelectorAll('[data-clear-answer]').forEach((b) => b.addEventListener('click', () => {
    if (!state) return;
    if (state.mode === 'send') { if (key) key.clear(); return; }
    state.slotIndex = 0;
    renderSlots(answerSlotsEl);
    showChoices();
  }));

  function promptSolved() {
    // En mening är lång: ett slarvfel per ordmellanrum räknas ändå som rätt
    // (för enstaka ord gäller noll fel, som förut).
    const clean = state.promptMistakes <= wordIndex();
    if (clean) state.firstTry++;
    audio.blipLock();
    if (player) { player.stop(); player = null; }
    const slotsNow = state.mode === 'send' ? slotsEl : answerSlotsEl;
    flash(slotsNow, 'flash-good');
    feedbackEl.textContent = clean
      ? (state.promptMistakes ? t('Meningen gick fram! Bra jobbat, agent!') : t('Rätt på första försöket! Bra jobbat, agent!'))
      : t('Klart! (Det behövdes några försök.)');
    const secret = SECRET_CODES[state.prompt];
    if (secret) feedbackEl.textContent = secret;
    state.idx++;
    if (key) key.setExpected(null);
    if (alphabet) alphabet.setGuide(null);
    updatePromptDots();
    const current = state; // backar man ut under pausen ska inget hända
    setTimeout(() => { if (state === current) nextPrompt(); }, secret ? 4000 : 900);
  }

  async function finishMission() {
    const firstTry = state.firstTry;
    const total = state.prompts.length;
    const level = state.level;
    const mode = state.mode;
    if (player) { player.stop(); player = null; }
    let resp = null;
    try {
      resp = await postJSON('/api/training/complete', { levelId: level.id, mode, firstTry, total });
    } catch (e) {
      if (e.network) {
        // Offline-träning: köa resultatet – det synkas automatiskt när
        // uppkopplingen är tillbaka (results-queue.js).
        queueResult({ levelId: level.id, mode, firstTry, total });
        showSummary(true);
        document.querySelector('[data-summary-title]').textContent =
          mode === 'send' ? t('Nivå {0} – skicka klar!', level.id) : t('Nivå {0} – lyssna klar!', level.id);
        document.querySelector('[data-summary-stars]').textContent = '···';
        document.querySelector('[data-summary-note]').textContent =
          t('Uppdraget klart! Resultatet sparas automatiskt när radiorummet är uppkopplat igen.');
        document.querySelector('[data-summary-badges]').textContent = '';
        state = null;
        return;
      }
      feedbackEl.textContent = t('Kunde inte spara resultatet: {0}', e.message);
      return;
    }
    showSummary(true);
    document.querySelector('[data-summary-title]').textContent =
      mode === 'send' ? t('Nivå {0} – skicka klar!', level.id) : t('Nivå {0} – lyssna klar!', level.id);
    document.querySelector('[data-summary-stars]').textContent = stars(resp.stars);
    const note = document.querySelector('[data-summary-note]');
    if (resp.stars >= 1) {
      note.textContent = firstTry === total
        ? t('Perfekt – allt rätt på första försöket!')
        : t('Du klarade {0} av {1} rätt på första försöket.', firstTry, total);
    } else {
      note.textContent = t('Nästan! Få minst {0} av {1} rätt på första försöket för att klara uppdraget.', Math.floor(total * 3 / 5), total);
    }
    const badgeEl = document.querySelector('[data-summary-badges]');
    const news = [];
    if (resp.progress.rankUp) {
      const side = '★'.repeat(resp.progress.rank.stars);
      news.push(t('Ny grad: {0}', `${side} ${resp.progress.rank.name} ${side}`));
    }
    if (resp.progress.newBadges?.length) news.push(t('Nytt märke: {0}', resp.progress.newBadges.map(b => b.name).join(', ')));
    badgeEl.textContent = news.join('\n');
    if (resp.stars >= 1) {
      celebrate(audio);
      refreshFromServer();
    }
    state = null;
  }

  // stop avbryter ett pågående uppdrag (Tillbaka): ljud, nyckel och tillstånd.
  function stop() {
    if (player) { player.stop(); player = null; }
    if (key) { key.clear(); key.setExpected(null); }
    state = null;
  }
  return { stop };
}