// crack.js – kodknäckaren: prova verktygen tills den hemliga texten går att läsa.
import { postJSON } from './config.js';
import { mountTool } from './ciphertool.js';
import { celebrate, shake } from './fx.js';
import { t } from './i18n.js';

export async function init(cfg, audio) {
  const root = document.querySelector('[data-crack]');
  if (!root) return;
  const $ = (sel) => root.querySelector(sel);
  const { id, coded } = root.dataset;
  const feedback = $('[data-feedback]');
  const hintBtn = $('[data-hint]');
  let output = '', hints = 0;

  const tabs = cfg.ciphers.map((c) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'crack-tab';
    b.textContent = c.name;
    b.dataset.cipher = c.id;
    b.addEventListener('click', () => open(c.id));
    return b;
  });
  $('[data-tabs]').append(...tabs);

  function open(cipherId, key) {
    tabs.forEach((t) => {
      t.classList.toggle('is-active', t.dataset.cipher === cipherId);
      t.setAttribute('aria-pressed', t.dataset.cipher === cipherId ? 'true' : 'false');
    });
    mountTool($('[data-tool]'), cfg.ciphers.find((c) => c.id === cipherId), {
      mode: 'decode', text: coded, key, onChange: (r) => { output = r.output; },
    });
  }

  function solved({ text, cipher, key }) {
    open(cipher, key);
    $('[data-plain-text]').textContent = text;
    $('[data-solved]').classList.remove('hidden');
    $('[data-actions]').classList.add('hidden');
    feedback.textContent = '';
  }

  const post = (path, body) => postJSON(`/api/messages/${id}/${path}`, body);

  // Ledtrådarna kommer en i taget: chiffret, nyckeln och till sist facit.
  async function hint() {
    if (hints >= 2) { solved(await post('solve', { giveUp: true })); return; }
    const h = await post('hint', { step: hints + 1 });
    hints++;
    open(h.cipher, h.key);
    const name = cfg.ciphers.find((c) => c.id === h.cipher).name;
    feedback.textContent = hints === 1 ? t('Avsändaren använde {0}.', name)
      : h.key ? t('Nyckeln är {0}. Se hur texten blir!', h.key) : t('Det här chiffret har ingen nyckel. Texten är redan klar!');
    hintBtn.textContent = hints === 1 ? t('Mer hjälp') : t('Visa facit');
  }
  const guarded = (fn) => async () => {
    try { await fn(); } catch (e) { feedback.textContent = e.message; }
  };
  hintBtn.addEventListener('click', guarded(hint));

  $('[data-solve]').addEventListener('click', guarded(async () => {
    const resp = await post('solve', { text: output });
    if (!resp.correct) {
      audio.blipErr();
      shake($('[data-tool]'));
      feedback.textContent = t('Inte riktigt än. Ändra verktyget eller prova ett annat!');
      return;
    }
    solved(resp);
    celebrate(audio);
  }));

  if (root.dataset.plain) {
    solved({ text: root.dataset.plain, cipher: root.dataset.cipher, key: root.dataset.key || undefined });
    return;
  }
  open(cfg.ciphers[0].id);
  // Nybörjare får veta vilket chiffer det är direkt.
  if (document.body.dataset.difficulty === 'nyborjare') await guarded(hint)();
}
