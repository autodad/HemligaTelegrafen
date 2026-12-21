// training.js – spelläge 1: träningsuppdrag med progression.
import { codeToCharMap, charToCodeMap, keyerProfile, levelById, postJSON, getJSON } from './config.js';
import { TelegraphKey } from './keyer.js';
import { MorseTree } from './tree.js';
import { AlphabetPanel } from './alphabet.js';
import { attachMeter } from './meter.js';
import { playSequence } from './playback.js';
import { toast, celebrate, stars, shake, flash } from './fx.js';
import { queueResult } from './results-queue.js';

const root = document.querySelector('[data-training]');

function shuffle(arr) {
  const a = [...arr];
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

export function init(cfg, audio) {
  if (!root) return;
  const codeMap = codeToCharMap(cfg);
  const charMap = charToCodeMap(cfg);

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
          const code = charMap.get(ch);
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

  let key = null;
  let state = null;

  function setTopbarMission(on) {
    if (backBtn) backBtn.classList.toggle('hidden', !on);
    if (dotsEl) { dotsEl.classList.toggle('hidden', !on); dotsEl.classList.toggle('flex', on); }
    // Inne i ett spel gömmer sig bannern (CSS: body.in-game).
    document.body.classList.toggle('in-game', on);
  }

  function backToList() {
    if (key) key.clear();
    missionEl.classList.add('hidden');
    levelList.classList.remove('hidden');
    summaryEl.classList.add('hidden');
    setTopbarMission(false);
    if (titleEl) titleEl.textContent = 'Träningsuppdrag';
    state = null;
    // Trädet och kodboken tillbaka i panelen när uppdraget är över.
    if (treePanel) { treePanel.classList.remove('hidden'); tree?.refreshCamera?.(); }
    document.querySelector('[data-alphabet]')?.classList.remove('hidden');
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
      const rankEl = document.querySelector('[data-home-rank]');
      if (rankEl) rankEl.textContent = p.rank.name;
    } catch (e) { /* tyst */ }
  }

  // ---- uppdragsflödet ligger i initMissionFlow nedan ----
  initMissionFlow({
    cfg, audio, codeMap, charMap, tree, alphabet, treePanel,
    els: { levelList, missionEl, titleEl, subEl, slotsEl, answerSlotsEl, targetLabel, feedbackEl,
      listenTools, sendTools, summaryEl, taskArea, stripEl, controlsEl,
      sendStrip, listenStrip, choicesEl, dotsEl, backBtn, playBtn },
    refreshFromServer,
    backToList,
    setTopbarMission,
  });
}


function initMissionFlow(ctx) {
  const { cfg, audio, codeMap, charMap, tree, alphabet, treePanel, els, refreshFromServer, backToList, setTopbarMission } = ctx;
  const { levelList, missionEl, titleEl, subEl, slotsEl, answerSlotsEl, targetLabel, feedbackEl,
    listenTools, sendTools, summaryEl, taskArea, stripEl, controlsEl,
    sendStrip, listenStrip, choicesEl, dotsEl, playBtn } = els;
  const targetWordEl = root.querySelector('[data-target-word]');
  const keyerWordEl = root.querySelector('[data-keyer-word]');

  let key = null;
  let state = null;
  let player = null;
  let lastMission = null;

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
    const pool = [...level.words];
    const out = [];
    let last = null;
    for (let i = 0; i < count && pool.length; i++) {
      let idx = Math.floor(Math.random() * pool.length);
      if (pool[idx] === last && pool.length > 1) idx = (idx + 1) % pool.length;
      const [word] = pool.splice(idx, 1);
      out.push(word);
      last = word;
    }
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
    if (card && card.dataset.locked === '1') { toast('Nivån är låst – klara föregående nivå först!'); return; }

    levelList.classList.add('hidden');
    missionEl.classList.remove('hidden');
    showSummary(false);
    feedbackEl.textContent = '';
    if (setTopbarMission) setTopbarMission(true);
    updatePromptDots();

    state = {
      level, mode,
      prompts: pickPrompts(level, cfg.mission.prompts),
      idx: 0, firstTry: 0, mistakes: 0,
      prompt: '', slotIndex: 0, listenAnswer: [], promptMistakes: 0,
    };
    lastMission = { levelId: level.id, mode };
    titleEl.textContent = `Nivå ${level.id} · ${level.name} — ${mode === 'send' ? 'Skicka' : 'Lyssna'}`;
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
            feedbackEl.textContent = 'Okänd signal! Bufferten rensas – försök igen.';
          },
        },
      });
      key.attach();
    } else {
      // Toleranserna följer nivån som spelas.
      key.kp = keyerProfile(cfg, level.keyer || 'level1');
    }
  }


  function handleKeyedLetter(ch) {
    if (!state || state.mode !== 'send') return;
    const expected = state.prompt[state.slotIndex];
    if (ch === expected) {
      audio.blipOK();
      fillSlot(slotsEl, state.slotIndex, ch, true);
      state.slotIndex++;
      updateGuide();
      if (state.slotIndex >= state.prompt.length) promptSolved();
    } else {
      audio.blipErr();
      state.mistakes++;
      state.promptMistakes++;
      feedbackEl.textContent = 'Hmm, det blev en annan signal. Försök igen!';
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
    const s = el && el.children[i];
    if (s) { s.textContent = ch; s.classList.add(ok ? 'slot-ok' : 'slot-bad'); }
  }

  function renderSlots(el, n, filled) {
    if (!el) return;
    el.innerHTML = '';
    for (let i = 0; i < n; i++) {
      const s = document.createElement('span');
      s.className = 'slot' + (filled && filled[i] ? ' slot-filled' : '');
      s.textContent = filled && filled[i] ? filled[i] : '·';
      el.appendChild(s);
    }
  }

  function nextPrompt() {
    if (state.idx >= state.prompts.length) return finishMission();
    state.prompt = state.prompts[state.idx];
    state.slotIndex = 0;
    state.promptMistakes = 0;
    state.listenAnswer = [];
    feedbackEl.textContent = `Uppdrag ${state.idx + 1} av ${state.prompts.length}!`;
    updatePromptDots();
    if (state.mode === 'send') {
      // Målordet syns både i uppgiftszonen och (med öppen fusk-lapp) i nyckelzonen.
      targetLabel.textContent = 'Nyckla detta ord – en bokstav i taget:';
      if (targetWordEl) {
        targetWordEl.textContent = state.prompt;
        targetWordEl.classList.remove('hidden');
      }
      if (keyerWordEl) {
        keyerWordEl.textContent = state.prompt;
        keyerWordEl.classList.remove('hidden');
      }
      renderSlots(slotsEl, state.prompt.length);
      updateGuide();
    } else {
      // Prompten står i feedback-raden ("Din tur! Välj bokstaven du hörde.")
      targetLabel.textContent = '';
      // Ordet visas ALDRIG i lyssna-läget – då lyssnar man och följer
      // trädet/oscilloskopet i stället.
      if (targetWordEl) targetWordEl.classList.add('hidden');
      if (keyerWordEl) keyerWordEl.classList.add('hidden');
      renderSlots(answerSlotsEl, state.prompt.length);
      // Knapparna byggs EN gång per ord och byter aldrig plats.
      renderChoices(buildChoiceSet(state.prompt, state.level.letters));
      playCurrent();
    }
  }


  // Lyssna-läget: en STABIL uppsättning bokstavsknappar per ord – samma
  // knappar på samma platser genom hela ordet (inget som hoppar runt).
  // Rätt bokstav är alltid med; distraktorer väljs helst med samma
  // kodelängd (förväxlingsbara).
  function buildChoiceSet(prompt, levelLetters) {
    const targets = [...new Set(prompt.split(''))];
    const pool = levelLetters.filter(ch => !targets.includes(ch));
    const lengths = new Set(targets.map(ch => (charMap.get(ch) || '').length));
    const sameLen = shuffle(pool.filter(ch => lengths.has((charMap.get(ch) || '').length)));
    const rest = shuffle(pool.filter(ch => !lengths.has((charMap.get(ch) || '').length)));
    return shuffle([...targets, ...sameLen, ...rest].slice(0, Math.max(4, targets.length)));
  }

  function renderChoices(letters) {
    if (!choicesEl) return;
    choicesEl.innerHTML = '';
    for (const ch of letters) {
      const b = document.createElement('button');
      b.type = 'button';
      b.className = 'choice-btn';
      b.dataset.choice = ch;
      b.textContent = ch;
      choicesEl.appendChild(b);
    }
  }

  if (choicesEl) choicesEl.addEventListener('click', (e) => {
    const b = e.target.closest('[data-choice]');
    if (!b || !state || state.mode !== 'listen') return;
    const ch = b.dataset.choice;
    const target = state.prompt[state.slotIndex];
    if (ch === target) {
      audio.blipOK();
      state.listenAnswer.push(ch);
      fillSlot(answerSlotsEl, state.slotIndex, ch, true);
      state.slotIndex++;
      if (state.slotIndex >= state.prompt.length) promptSolved();
    } else {
      state.mistakes++;
      state.promptMistakes++;
      audio.blipErr();
      shake(b);
      feedbackEl.textContent = 'Inte riktigt – lyssna en gång till!';
    }
  });

  function playCurrent() {
    if (!state) return;
    if (player) player.stop();
    const words = [state.prompt.split('').map(ch => charMap.get(ch))];
    player = playSequence({
      audio, words,
      timingKey: state.level.listen,
      cfg, tree, alphabet,
      letterChars: null, // lyssna-läge: svaret ska inte synas i kodboken
      lamp: {
        on: () => { if (playBtn) playBtn.classList.add('is-playing'); },
        off: () => { if (playBtn) playBtn.classList.remove('is-playing'); },
      },
      onDone: () => {
        player = null;
        if (feedbackEl.textContent === 'Lyssna noga…') feedbackEl.textContent = 'Din tur! Välj bokstaven du hörde.';
      },
      stopped: () => { player = null; },
    });
    feedbackEl.textContent = 'Lyssna noga…';
  }
  if (playBtn) playBtn.addEventListener('click', playCurrent);

  // Ångra/rensa i inmatningsraden – lägeskänsligt (valknapparna är stabila).
  root.querySelectorAll('[data-undo-answer]').forEach((b) => b.addEventListener('click', () => {
    if (!state) return;
    if (state.mode === 'send') { if (key) key.backspace(); return; }
    if (state.slotIndex > 0) {
      state.slotIndex--;
      state.listenAnswer = state.listenAnswer.slice(0, state.slotIndex);
      renderSlots(answerSlotsEl, state.prompt.length, state.listenAnswer);
    }
  }));
  root.querySelectorAll('[data-clear-answer]').forEach((b) => b.addEventListener('click', () => {
    if (!state) return;
    if (state.mode === 'send') { if (key) key.clear(); return; }
    state.listenAnswer = [];
    state.slotIndex = 0;
    renderSlots(answerSlotsEl, state.prompt.length);
  }));

  function promptSolved() {
    const clean = state.promptMistakes === 0;
    if (clean) state.firstTry++;
    audio.blipLock();
    if (player) { player.stop(); player = null; }
    const slotsNow = state.mode === 'send' ? slotsEl : answerSlotsEl;
    flash(slotsNow, 'flash-good');
    feedbackEl.textContent = clean ? 'Rätt på första försöket! Bra jobbat, agent!' : 'Klart! (Det behövdes några försök.)';
    state.idx++;
    if (key) key.setExpected(null);
    if (alphabet) alphabet.setGuide(null);
    updatePromptDots();
    setTimeout(nextPrompt, 900);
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
          `Nivå ${level.id} ${mode === 'send' ? '– skicka' : '– lyssna'} klar!`;
        document.querySelector('[data-summary-stars]').textContent = '···';
        document.querySelector('[data-summary-note]').textContent =
          'Uppdraget klart! Resultatet sparas automatiskt när radiorummet är uppkopplat igen.';
        document.querySelector('[data-summary-badges]').textContent = '';
        state = null;
        return;
      }
      feedbackEl.textContent = 'Kunde inte spara resultatet: ' + e.message;
      return;
    }
    showSummary(true);
    document.querySelector('[data-summary-title]').textContent =
      `Nivå ${level.id} ${mode === 'send' ? '– skicka' : '– lyssna'} klar!`;
    document.querySelector('[data-summary-stars]').textContent = stars(resp.stars);
    const note = document.querySelector('[data-summary-note]');
    if (resp.stars >= 1) {
      note.textContent = firstTry === total
        ? 'Perfekt – alla bokstäver rätt på första försöket!'
        : `Du klarade ${firstTry} av ${total} rätt på första försöket.`;
    } else {
      note.textContent = 'Nästan! Få minst 3 av 5 rätt på första försöket för att klara uppdraget.';
    }
    const badgeEl = document.querySelector('[data-summary-badges]');
    if (resp.progress.newBadges && resp.progress.newBadges.length) {
      badgeEl.textContent = 'Nytt märke: ' + resp.progress.newBadges.map(b => b.name).join(', ');
    } else {
      badgeEl.textContent = '';
    }
    const rankEl = document.querySelector('[data-home-rank]');
    if (rankEl) rankEl.textContent = resp.progress.rank.name;
    if (resp.stars >= 1) {
      celebrate(audio);
      refreshFromServer();
    }
    state = null;
  }
}

