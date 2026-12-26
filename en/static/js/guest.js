// guest.js – gästläget: det servern annars gör (sparar framsteg och räknar
// grad och märken) sker här i stället, och allt ligger i localStorage.
// Reglerna kommer från konfigurationen (cfg.guest), så att de är desamma som på
// servern; browser-smoke.js jämför de två.
import { loadConfig } from './config.js';
import * as letter from './letter.js';
import { t } from './i18n.js';

const KEY = 'ht.guest';

function load() {
  let saved = null;
  try { saved = JSON.parse(localStorage.getItem(KEY)); } catch { /* trasig data: börja om */ }
  return { difficulty: 'nyborjare', avatar: '', name: '', progress: {}, badges: [], ...saved };
}

function save(state) {
  try {
    localStorage.setItem(KEY, JSON.stringify(state));
  } catch {
    throw new Error(t('Webbläsaren tillåter inte att spelet sparar något (privat läge?).'));
  }
}

const track = (state, difficulty) => state.progress[difficulty] || {};
const starsOf = (state, difficulty, level, mode) => track(state, difficulty)[level]?.[mode]?.stars || 0;

function cleared(cfg, state, difficulty) {
  return cfg.levels.reduce((n, l) => n + ['send', 'listen']
    .filter((m) => starsOf(state, difficulty, l.id, m) >= 1).length, 0);
}

const profession = (cfg, avatar) => cfg.guest.professions[avatar.split('_').pop()] || t('Agent');

function rankFor(cfg, state) {
  let best = { key: 'beginner', name: cfg.guest.beginner, stars: 0 };
  cfg.guest.ranks.forEach((track, i) => {
    const done = cleared(cfg, state, track.difficulty);
    for (const step of track.steps) {
      if (done >= step.missions) {
        best = { key: step.key, name: step.name.replace('%s', profession(cfg, state.avatar).toLowerCase()).replace('%S', profession(cfg, state.avatar)), stars: i + 1 };
      }
    }
  });
  return best;
}

function progress(cfg, state, extra = {}) {
  let unlocked = true;
  const levels = cfg.levels.map((l) => {
    const view = {
      id: l.id,
      sendStars: starsOf(state, state.difficulty, l.id, 'send'),
      listenStars: starsOf(state, state.difficulty, l.id, 'listen'),
      unlocked,
    };
    unlocked = view.sendStars >= 1 && view.listenStars >= 1;
    return view;
  });
  return {
    rank: rankFor(cfg, state), rankUp: false, levels, badges: state.badges, newBadges: [], unread: 0,
    completedLevels: levels.filter((l) => l.sendStars >= 1 && l.listenStars >= 1).length, ...extra,
  };
}

function starsFor(firstTry, total) {
  if (firstTry >= total) return 3;
  if (firstTry >= total - 1) return 2;
  return firstTry >= Math.floor(total * 3 / 5) ? 1 : 0;
}

function complete(cfg, state, { levelId, mode, firstTry, total }) {
  const stars = starsFor(firstTry, total);
  const before = rankFor(cfg, state).key;
  const newBadges = [];
  const grant = (key) => {
    if (state.badges.includes(key)) return;
    state.badges.push(key);
    const badge = cfg.badges.find((b) => b.key === key);
    if (badge) newBadges.push(badge);
  };
  if (stars >= 1) {
    const levels = state.progress[state.difficulty] ||= {};
    const level = levels[levelId] ||= {};
    const run = level[mode] ||= { runs: 0, stars: 0 };
    run.runs++;
    run.stars = Math.max(run.stars, stars);

    grant(mode === 'listen' ? 'listener' : 'first_contact');
    if (stars === 3) grant('star_shooter');
    const done = (l) => ['send', 'listen'].every((m) => starsOf(state, state.difficulty, l, m) >= 1);
    if (done(levelId)) {
      grant(`level${levelId}`);
      if (cfg.levels.every((l) => done(l.id))) {
        grant('master_agent');
        grant(`medal_${state.difficulty}`);
      }
    }
    const runs = (level.send?.runs || 0) + (level.listen?.runs || 0);
    for (const m of cfg.guest.milestones) if (m.level === levelId && runs >= m.count) grant(m.badge);
    save(state);
  }
  const rankUp = rankFor(cfg, state).key !== before;
  return { stars, progress: progress(cfg, state, { newBadges, rankUp }) };
}

// api svarar på samma adresser som servern (se postJSON och getJSON).
export async function api(url, body) {
  const cfg = await loadConfig();
  const state = load();
  const message = url.match(/^\/api\/messages\/0\/([a-z]+)$/);
  if (message) return letter.read(cfg, message[1], body);
  switch (url) {
    case '/api/messages': {
      const sent = letter.send(cfg, state, body);
      if (sent.link) {
        state.name = sent.from;
        try { save(state); } catch { /* länken fungerar ändå */ }
      }
      return sent;
    }
    case '/api/progress':
      return progress(cfg, state);
    case '/api/training/complete':
      return complete(cfg, state, body);
    case '/api/settings/avatar':
      state.avatar = body.avatar;
      save(state);
      showRank(cfg, state);
      return { avatar: state.avatar };
    case '/api/settings/difficulty':
      state.difficulty = body.difficulty;
      save(state);
      return { difficulty: state.difficulty };
    default:
      throw new Error(t('Det går inte som gäst.'));
  }
}

// Graden och namnet på den svåraste graden följer avatarens yrke.
function showRank(cfg, state) {
  const chip = document.querySelector('[data-rank]');
  if (!chip) return;
  const rank = rankFor(cfg, state);
  const name = document.createElement('span');
  name.textContent = rank.name;
  const side = () => {
    const s = document.createElement('span');
    s.className = 'rank-stars';
    s.setAttribute('aria-hidden', 'true');
    s.textContent = '★'.repeat(rank.stars);
    return s;
  };
  chip.replaceChildren(...(rank.stars ? [side(), name, side()] : [name]));
  const hardest = document.querySelector('[data-set-difficulty="agent"] .diff-name');
  if (hardest) hardest.textContent = profession(cfg, state.avatar);
  const open = document.querySelector('[data-diff-open]');
  const current = document.querySelector(`[data-set-difficulty="${state.difficulty}"] .diff-name`);
  if (open && current) {
    open.textContent = current.textContent;
    open.setAttribute('aria-label', t('Svårighetsgrad: {0}. Tryck för att byta.', current.textContent));
  }
}

function showHome(cfg, state) {
  const has = (key) => state.badges.includes(key);
  document.querySelectorAll('[data-gadget][data-badge]').forEach((el) => {
    if ((el.dataset.gadget === '1') !== has(el.dataset.badge)) el.remove();
  });
  document.querySelectorAll('[data-badge-card]').forEach((el) => el.classList.toggle('badge-earned', has(el.dataset.badgeCard)));

  const done = cleared(cfg, state, state.difficulty);
  document.querySelector('[data-missions-done]').textContent = t('{0} av {1}', done, 2 * cfg.levels.length);
  document.querySelectorAll('[data-missions] .mission-bar i').forEach((el, i) => el.classList.toggle('is-done', i < done));
  document.querySelectorAll('[data-missions], [data-diff-open]').forEach((el) => {
    el.classList.remove('diff-tone-nyborjare');
    el.classList.add(`diff-tone-${state.difficulty}`);
  });
  document.querySelectorAll('[data-set-difficulty]').forEach((el) => {
    const active = el.dataset.setDifficulty === state.difficulty;
    el.classList.toggle('diff-active', active);
    el.setAttribute('aria-pressed', active ? 'true' : 'false');
  });

  const card = state.avatar && document.querySelector(`[data-avatar-picker] [data-avatar="${state.avatar}"]`);
  if (card) {
    card.classList.add('avatar-active');
    card.setAttribute('aria-pressed', 'true');
    for (const [sel, size] of [['[data-avatar-hero]', 'avatar-hero'], ['[data-avatar-preview]', 'avatar-big']]) {
      const img = document.createElement('img');
      img.src = `/HemligaTelegrafen/en/static/img/avatar/${state.avatar}.png`;
      img.alt = '';
      img.className = `msg-avatar ${size}`;
      document.querySelector(sel).replaceChildren(img);
    }
  }
  showRank(cfg, state);
  document.querySelector('[data-guest-reset]').addEventListener('click', () => {
    localStorage.removeItem(KEY);
    location.reload();
  });
}

const trainPath = (difficulty) => (difficulty === 'nyborjare' ? '/HemligaTelegrafen/en/trana/' : `/HemligaTelegrafen/en/trana/${difficulty}/`);

// boot fyller i sidan med gästens framsteg, innan resten av appen startar.
export async function boot() {
  const { page, difficulty } = document.body.dataset;
  const state = load();
  if (page === 'training' && difficulty !== state.difficulty) {
    location.replace(trainPath(state.difficulty));
    await new Promise(() => {}); // starta inget mer, sidan byts ut
  }
  document.querySelectorAll('[data-train-link]').forEach((a) => a.setAttribute('href', trainPath(state.difficulty)));
  if (page === 'home') showHome(await loadConfig(), state);
  if (['secret', 'telegram', 'crack'].includes(page)) {
    document.body.dataset.difficulty = state.difficulty;
    if (page === 'secret') document.querySelector('[data-from]').value = state.name;
    else letter.show(await loadConfig(), page);
  }
  navigator.storage?.persist?.().catch(() => {}); // be webbläsaren att inte städa bort framstegen
}
