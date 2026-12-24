// browser-smoke.js – automatiserat röktest av Hemliga Telegrafen.
//
// Krav: node + playwright-core (npm i playwright-core) och chromium.
// Servern startas separat, t.ex.:
//
//	HT_DB=/tmp/smoke.db HT_ADDR=:18082 ./bin/telegrafen &
//	agentctl create agent1 / agent2 mot samma databas
//
//	Kör: PW1=... PW2=... BASE=http://127.0.0.1:18082 node scripts/browser-smoke.js
const { chromium } = require('playwright-core');

const BASE = process.env.BASE || 'http://127.0.0.1:18082';
const results = [];
function ok(name, cond, extra) {
  const line = `${cond ? 'PASS' : 'FAIL'} ${name}${extra ? ' :: ' + extra : ''}`;
  results.push(line);
  console.log(line);
}

(async () => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM || '/usr/bin/chromium-browser',
    args: ['--no-sandbox', '--disable-dev-shm-usage'],
  });

  const ctxA = await browser.newContext();
  const ctxB = await browser.newContext();
  const A = await ctxA.newPage();
  const B = await ctxB.newPage();
  A.on('pageerror', e => results.push('PAGEERROR-A ' + e.message));
  B.on('pageerror', e => results.push('PAGEERROR-B ' + e.message));

  const PW1 = process.env.PW1, PW2 = process.env.PW2;

  async function login(page, user, pw) {
    await page.goto(BASE + '/login');
    await page.fill('input[name=username]', user);
    await page.fill('input[name=password]', pw);
    await page.click('button[type=submit]');
    await page.waitForURL('**/hem');
  }

  await login(A, 'agent1', PW1);
  await login(B, 'agent2', PW2);
  ok('inloggning agent1 + agent2', true);

  // Svårighetsgrad: aspirant (fusk-lapp-knapp + stängbar panel) för hela flödet.
  async function setDifficulty(page, diff) {
    await page.evaluate(async (diff) => {
      const csrf = document.querySelector('meta[name="csrf-token"]').content;
      const res = await fetch('/api/settings/difficulty', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf },
        body: JSON.stringify({ difficulty: diff }),
      });
      if (!res.ok) throw new Error('difficulty ' + res.status);
    }, diff);
  }
  await setDifficulty(A, 'aspirant');
  await setDifficulty(B, 'aspirant');
  ok('svårighetsgrad satt: aspirant', true);

  // --- Radio: knappa in "ET A" och sänd ---
  await A.goto(BASE + '/radio');
  await A.waitForSelector('[data-keyer]');
  const keyer = A.locator('[data-keyer-button-el]');
  await keyer.click(); // aktiverar AudioContext
  const audioState = await A.evaluate(() => window.__htAudio ? window.__htAudio.ctx.state : 'saknas');
  ok('AudioContext running efter klick', audioState === 'running', audioState);

  await A.keyboard.down('Space');
  await A.waitForTimeout(70);   // kort tryck = prick -> E
  await A.keyboard.up('Space');
  await A.waitForTimeout(1900); // auto-låsning ~1,4 s -> bokstaven låses
  await A.keyboard.down('Space');
  await A.waitForTimeout(500);  // långt tryck = streck -> T
  await A.keyboard.up('Space');
  await A.waitForTimeout(1900);
  let composed = await A.textContent('[data-compose-text]');
  ok('nyckel: E + T', composed.trim() === 'ET', JSON.stringify(composed));

  await A.click('[data-insert-space]');
  // Öppna fusk-lappen och klicka på A i kodboken
  await A.click('[data-drawer-toggle]');
  await A.waitForSelector('.drawer-sheet.is-open');
  await A.click('.alpha-card[data-char="A"]');
  await A.waitForTimeout(300);
  composed = await A.textContent('[data-compose-text]');
  ok('mellanslag + klick på A', composed.trim() === 'ET A', JSON.stringify(composed));
  await A.click('[data-drawer-close]');
  await A.waitForTimeout(500);
  const drawerBottom = await A.locator('.drawer-sheet').evaluate(el => el.getBoundingClientRect().bottom);
  ok('stängd fusk-lapp helt utanför skärmen', drawerBottom <= 0, String(drawerBottom));

  const morsePreview = await A.textContent('[data-compose-morse]');
  ok('morse-förhandsvisning', morsePreview.trim() === '. - / .-', morsePreview.trim());

  await A.selectOption('[data-recipient]', 'agent2');
  await A.click('[data-send]');
  await A.waitForTimeout(600);
  const sentList = await A.textContent('[data-sent-list]');
  ok('skickat listat', sentList.includes('ET A'), sentList.slice(0, 80));

  // --- Inkorg hos agent2 ---
  await B.goto(BASE + '/inkorg');
  ok('oläst-lampa i inkorg', await B.locator('.inbox-new').count() === 1);
  await B.click('.inbox-item');
  await B.waitForSelector('[data-telegram]');
  // En ruta per bokstav, grupperade per ord; koden ritas som prickar/streck.
  const readTiles = (page) => page.locator('.tele-word').evaluateAll(words => words
    .map(w => [...w.querySelectorAll('.tele-code')]
      .map(c => [...c.children].map(s => (s.classList.contains('sym-dit') ? '.' : '-')).join('')).join(' '))
    .join(' / '));
  const morseShown = await readTiles(B);
  ok('morse visas för mottagaren', morseShown === '. - / .-', morseShown);
  const hiddenChars = await B.locator('.tele-char').allTextContents();
  ok('bokstäverna är dolda före avkodning', hiddenChars.join('') === '···', hiddenChars.join(''));
  const noLeak = (await B.content()).indexOf('data-revealed') === -1;
  ok('ingen klartext-läcka', noLeak);

  const nodeCount = await B.locator('.tree-node').count();
  ok('träd renderat', nodeCount >= 27, String(nodeCount));

  // Väntan startas före klicket, så att korta blink inte missas.
  const appears = (page, sel) => page.waitForSelector(sel, { timeout: 8000, state: 'attached' })
    .then(() => true, () => false);
  const [treeLit, playLit, tileLit, symLit] = await Promise.all([
    appears(B, '.tree-node.is-lit, .tree-node.is-final'),
    appears(B, '[data-play].is-playing'),
    appears(B, '.tele-tile.is-playing'),
    appears(B, '.tele-code i.is-on'),
    B.click('[data-play]'),
  ]);
  ok('träd tänder under uppspelning', treeLit);
  ok('uppspelningsknappen lyser i takt', playLit);
  ok('bokstavsrutan och tecknet lyser i takt', tileLit && symLit);
  // Markeringarna släcks när signalen är slut.
  await B.waitForFunction(() => !document.querySelector('.tele-tile.is-playing, .tele-tile.is-played'),
    null, { timeout: 15000 });

  await B.fill('[data-guess-input]', 'HELLO');
  await B.click('[data-guess]');
  await B.waitForTimeout(400);
  const feedback = await B.textContent('[data-guess-feedback]');
  ok('fel gissning hanteras', feedback.length > 0, feedback.trim());
  await B.fill('[data-guess-input]', 'ET A');
  await B.click('[data-guess]');
  await B.waitForTimeout(600);
  const revealed = await B.textContent('[data-reveal-text]');
  ok('rätt gissning avslöjar text', revealed.trim() === 'ET A', revealed.trim());
  const solvedChars = await B.locator('.tele-tile.is-solved .tele-char').allTextContents();
  ok('rutorna fylls med bokstäverna', solvedChars.join('') === 'ETA', solvedChars.join(''));

  // --- Radio: Å, Ä, Ö framme, siffrorna bakom knappen 0–9 ---
  await A.click('[data-drawer-toggle]');
  await A.waitForSelector('.drawer-sheet.is-open');
  const digit7 = A.locator('.alpha-card[data-char="7"]');
  ok('radio: Å framme, siffrorna dolda',
    await A.locator('.alpha-card[data-char="Å"]').isVisible() && !(await digit7.isVisible()));
  await A.click('.alpha-card[data-char="Ö"]');
  await A.click('[data-digits-toggle]');
  const radioNodes = await A.locator('.tree-node text').allTextContents();
  ok('radio: 0–9 visar siffrorna i kodbok och träd', await digit7.isVisible() && radioNodes.includes('7'));
  await digit7.click();
  await A.click('[data-digits-toggle]');
  ok('radio: 0–9 döljer siffrorna igen', !(await digit7.isVisible()));
  await A.click('[data-drawer-close]');
  await A.waitForTimeout(500);
  await A.selectOption('[data-recipient]', 'agent2');
  await A.click('[data-send]');
  await A.waitForTimeout(600);
  await B.goto(BASE + '/inkorg');
  await B.click('.inbox-new');
  await B.waitForSelector('[data-telegram]');
  const signNodes = await B.locator('.tree-node text').allTextContents();
  ok('telegram med siffra: trädet har Ö och 7', signNodes.includes('Ö') && signNodes.includes('7'));
  await B.fill('[data-guess-input]', 'ö7');
  await B.click('[data-guess]');
  await B.waitForSelector('[data-reveal-box]:not(.hidden)', { timeout: 5000 });
  const signText = await B.textContent('[data-reveal-text]');
  ok('telegram med Ö och siffra avkodat', signText.trim() === 'Ö7', signText.trim());

  // --- Telegram i läget "En i taget": välj bokstav för bokstav ---
  await A.click('[data-drawer-toggle]');
  await A.waitForSelector('.drawer-sheet.is-open');
  await A.click('.alpha-card[data-char="T"]');
  await A.click('.alpha-card[data-char="E"]');
  await A.click('[data-drawer-close]');
  await A.waitForTimeout(500);
  await A.selectOption('[data-recipient]', 'agent2');
  await A.click('[data-send]');
  await A.waitForTimeout(600);
  await B.goto(BASE + '/inkorg');
  await B.click('.inbox-new');
  await B.waitForSelector('[data-telegram]');
  await B.click('[data-step="1"]');
  ok('En i taget: bokstavsval i stället för textfält',
    await B.locator('[data-choices]').isVisible() && !(await B.locator('[data-guess-whole]').isVisible()));
  await B.click('[data-choices] [data-choice]:not([data-choice="T"])');
  ok('En i taget: fel bokstav avslöjar inget', await B.locator('.tele-tile.is-solved').count() === 0);
  await B.click('[data-choice="T"]');
  ok('En i taget: rätt bokstav fyller rutan', await B.locator('.tele-tile.is-solved').count() === 1);
  await B.click('[data-choice="E"]');
  await B.waitForSelector('[data-reveal-box]:not(.hidden)', { timeout: 5000 });
  const stepText = await B.textContent('[data-reveal-text]');
  ok('En i taget: hela telegrammet avkodat', stepText.trim() === 'TE', stepText.trim());

  // --- Träning: lyssna-uppdrag på nivå 1 ---
  await A.goto(BASE + '/trana');
  await A.waitForSelector('[data-level-card]');
  const firstCard = A.locator('[data-level-card][data-level-id="1"]');
  const newLetters = await A.locator('[data-level-id="4"] .new-letter').allTextContents();
  ok('nivå 4 visar sina nya bokstäver', newLetters.join('') === 'RKDU', newLetters.join(' '));
  ok('nivå 1 olåst', await firstCard.getAttribute('data-locked') === '0');
  await firstCard.locator('[data-start-mission="listen"]').click();
  await A.waitForSelector('[data-mission]:not(.hidden)');
  await A.click('[data-play]');
  await A.waitForTimeout(9000);
  const finalNodes = await A.locator('.tree-node.is-final').count();
  ok('avkodningsträdet visar bokstav (sista nod)', finalNodes > 0, String(finalNodes));

  // --- Klarat uppdrag: summering + knappar ---
  // Hjälpfunktion: läs guidad bokstav ur kodboken och nyckla den.
  async function keyGuideLetter(page) {
    const card = page.locator('.alpha-card.is-guide').first();
    const code = await card.getAttribute('data-code');
    for (const sym of code) {
      await page.keyboard.down('Space');
      await page.waitForTimeout(sym === '.' ? 70 : 420);
      await page.keyboard.up('Space');
      await page.waitForTimeout(2300); // paus 2000 ms -> bokstaven låses
    }
  }
  async function completeSendMission(page) {
    await page.waitForSelector('[data-mission]:not(.hidden)', { timeout: 5000 });
    // Nyckla tills uppdraget är klart: vänta antingen på nästa guidade
    // bokstav eller på summeringen (som kan komma emellan).
    for (let i = 0; i < 40; i++) {
      const step = await Promise.race([
        page.waitForSelector('[data-summary]:not(.hidden)', { timeout: 6000 })
          .then(() => 'summary').catch(() => null),
        page.waitForSelector('.alpha-card.is-guide', { timeout: 6000, state: 'attached' })
          .then(() => 'guide').catch(() => null),
      ]);
      if (step === 'summary') break;
      if (step === 'guide') {
        await keyGuideLetter(page);
        await page.waitForTimeout(120);
      }
    }
    await page.waitForSelector('[data-summary]:not(.hidden)', { timeout: 20000 });
  }

  await A.locator('[data-mission-back]').click();
  await A.waitForTimeout(300);
  await firstCard.locator('[data-start-mission="send"]').click();
  await completeSendMission(A);
  const starsText = await A.textContent('[data-summary-stars]');
  ok('summering visar stjärnor', starsText.trim().length === 3, starsText.trim());

  // "Till uppgiftslistan" ska tillbaka till listan (rapporterad bugg).
  await A.click('[data-summary-back]');
  await A.waitForSelector('[data-level-list]:not(.hidden)', { timeout: 5000 });
  const missionHidden = await A.locator('[data-mission]').evaluate(el => el.classList.contains('hidden'));
  ok('Till uppgiftslistan fungerar', missionHidden);

  // "Nytt uppdrag (samma nivå)" ska starta om uppdraget.
  await firstCard.locator('[data-start-mission="send"]').click();
  await completeSendMission(A);
  await A.click('[data-summary-again]');
  await A.waitForTimeout(600);
  const feedbackAgain = await A.textContent('[data-feedback]');
  ok('Nytt uppdrag startar om', feedbackAgain.includes('Uppdrag 1 av 5'), feedbackAgain.trim());
  await A.locator('[data-mission-back]').click();
  await A.waitForSelector('[data-level-list]:not(.hidden)', { timeout: 5000 });

  // --- Bilder: nyckel + bakgrund ---
  await A.goto(BASE + '/radio');
  await A.waitForSelector('.keyer-img');
  const keyerImg = await A.evaluate(() => {
    const img = document.querySelector('.keyer-img');
    return img ? (img.complete && img.naturalWidth > 0 ? img.naturalWidth : 0) : -1;
  });
  ok('nyckelbild laddad', keyerImg > 0, String(keyerImg));
  const bg = await A.evaluate(() => getComputedStyle(document.body).backgroundImage);
  ok('bakgrundsbild satt', bg.includes('bakgrund.jpeg'), bg.slice(0, 60));

  // --- Nybörjarläget: panelen alltid framme + ordet syns i lyssna-läget ---
  await A.goto(BASE + '/hem');
  await setDifficulty(A, 'nyborjare');
  await A.goto(BASE + '/trana');
  await A.waitForSelector('[data-level-card]');
  const toggleCount = await A.locator('[data-drawer-toggle]').count();
  ok('nybörjare: ingen fusk-lapp-knapp', toggleCount === 0, String(toggleCount));
  ok('nybörjare: panelen alltid framme', await A.locator('.fusk-inline').isVisible());
  await firstCard.locator('[data-start-mission="listen"]').click();
  await A.waitForSelector('[data-mission]:not(.hidden)');
  await A.waitForTimeout(2500);
  const wordHidden = await A.evaluate(() => {
    const el = document.querySelector('[data-target-word]');
    return el ? el.classList.contains('hidden') : false;
  });
  ok('nybörjare: ordet visas INTE i lyssna-läget', wordHidden);

  // --- iPhone: plats för klockan och inga textmarkeringar på nyckeln ---
  const phone = await browser.newContext({ viewport: { width: 393, height: 852 }, hasTouch: true, isMobile: true });
  const P = await phone.newPage();
  P.on('pageerror', e => results.push('PAGEERROR-P ' + e.message));
  await login(P, 'agent1', PW1);
  // Chromium saknar iPhones säkra yta, så måttet sätts för hand.
  const SAFE = 59;
  const safeTop = () => P.evaluate(px => document.documentElement.style.setProperty('--safe-top', `${px}px`), SAFE);
  const topOf = (sel) => P.locator(sel).first().evaluate(el => el.getBoundingClientRect().top);
  for (const [path, sel] of [['/hem', 'header a'], ['/radio', 'header a'], ['/inkorg', 'header a'], ['/offline', '#main section']]) {
    await P.goto(BASE + path);
    await safeTop();
    const top = await topOf(sel);
    ok(`iPhone: ${path} går fri från klockan`, top >= SAFE, String(top));
  }
  await P.goto(BASE + '/trana');
  await safeTop();
  await P.locator('[data-level-id="1"] [data-start-mission="send"]').tap();
  await P.waitForSelector('[data-mission]:not(.hidden)');
  const backTop = await topOf('[data-mission-back]');
  ok('iPhone: uppdraget går fritt från klockan', backTop >= SAFE, String(backTop));
  const fits = await P.evaluate(() => document.documentElement.scrollHeight <= innerHeight);
  ok('iPhone: uppdraget ryms utan rullning', fits);

  // --- Förstoringsglaset över avataren, även när man byter avatar ---
  await P.goto(BASE + '/hem');
  const centerOf = async (sel) => {
    const b = await P.locator(sel).first().boundingBox();
    return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
  };
  const heroMid = await centerOf('[data-avatar-hero]');
  await P.locator('[data-lens-rest]').tap();
  const lensMid = await centerOf('.lens');
  await P.mouse.move(lensMid.x, lensMid.y);
  await P.mouse.down();
  await P.mouse.move(heroMid.x, heroMid.y, { steps: 5 });
  await P.mouse.up();
  const lensLabel = await P.textContent('.lens-label');
  ok('förstoringsglaset ligger kvar på avataren',
    await P.locator('.lens').isVisible() && lensLabel.includes('Det här är du'), lensLabel);
  const zoomed = await centerOf('.lens-hero');
  ok('avataren är mitt i glaset', Math.hypot(zoomed.x - heroMid.x, zoomed.y - heroMid.y) < 3, JSON.stringify(zoomed));
  await P.evaluate(() => document.querySelector('[data-avatar="dino_agent"]').click());
  const bigAvatar = await P.waitForFunction(() => {
    const img = document.querySelector('.lens-hero img');
    return img && img.src.endsWith('/avatar/stor/dino_agent.webp') && img.naturalWidth === 800;
  }, null, { timeout: 5000 }).then(() => true, () => false);
  ok('ny avatar visas skarp i glaset', bigAvatar);

  // --- Hem: bilderna på tavlan och väggen laddas ---
  const broken = await P.locator('[data-gadget]').evaluateAll(imgs => imgs
    .filter(i => !(i.complete && i.naturalWidth > 0)).map(i => i.src));
  ok('alla prylar har en bild', broken.length === 0, broken.join(' '));

  await P.goto(BASE + '/radio');
  await P.evaluate(() => {
    window.touchStopped = [];
    document.addEventListener('touchstart', e => window.touchStopped.push(e.defaultPrevented));
  });
  // Riktiga touch-händelser: tap() är kortare än nyckelns gräns på 30 ms.
  const cdp = await phone.newCDPSession(P);
  const box = await P.locator('[data-keyer-button-el]').boundingBox();
  const finger = [{ x: box.x + box.width / 2, y: box.y + box.height / 2 }];
  for (let i = 0; i < 2; i++) {
    await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: finger });
    await P.waitForTimeout(70);
    await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
    await P.waitForTimeout(90);
  }
  await P.waitForTimeout(1900);
  const tapped = (await P.textContent('[data-compose-text]')).trim();
  ok('iPhone: två snabba tryck blir I', tapped === 'I', JSON.stringify(tapped));
  const guarded = await P.evaluate(() => window.touchStopped.length === 2 && window.touchStopped.every(Boolean)
    && getComputedStyle(document.querySelector('.hint, h1')).userSelect === 'none');
  ok('iPhone: trycken markerar ingen text', guarded);

  // --- Offline-läget: träna utan server, resultatet synkas efteråt ---
  await B.goto(BASE + '/trana');
  await B.evaluate(() => navigator.serviceWorker.ready);
  await B.reload(); // nu hämtas sidan genom tjänstearbetaren och sparas
  await B.waitForTimeout(1500);
  await ctxB.setOffline(true);
  await B.reload();
  await B.click('[data-level-id="1"] [data-start-mission="listen"]');
  ok('offline: ett uppdrag startar', await B.locator('[data-play]').isVisible());
  const refused = await B.evaluate(async () => {
    const { postJSON } = await import('/static/js/config.js');
    const result = { levelId: 1, mode: 'listen', firstTry: 5, total: 5 };
    const err = await postJSON('/api/training/complete', result).catch(e => e);
    if (err.network) window.__htQueue.queue(result);
    return err.network === true && window.__htQueue.count() === 1;
  });
  ok('offline: resultatet köas', refused);
  await ctxB.setOffline(false);
  await B.goto(BASE + '/trana');
  await B.waitForFunction(() => window.__htQueue && window.__htQueue.count() === 0, null, { timeout: 8000 }).catch(() => {});
  await B.reload();
  const synced = await B.textContent('[data-level-id="1"] [data-level-stars-listen]');
  ok('offline: resultatet synkas när servern är tillbaka', synced === '★★★', synced);

  // --- Gästläget räknar grad och märken precis som servern ---
  const guestCtx = await browser.newContext();
  const G = await guestCtx.newPage();
  await G.goto(BASE + '/gast/');
  await G.waitForSelector('body[data-ready]');
  await B.goto(BASE + '/hem');
  const runs = [];
  for (const difficulty of ['aspirant', 'nyborjare', 'agent']) {
    runs.push(['/api/settings/difficulty', { difficulty }]);
    for (let levelId = 1; levelId <= 8; levelId++) {
      const total = levelId === 7 ? 3 : 5;
      for (let i = 0; i < 11; i++) {
        const firstTry = Math.min(total, 1 + (i * 3 + levelId) % 5);
        runs.push(['/api/training/complete', { levelId, mode: i % 2 ? 'listen' : 'send', firstTry, total }]);
      }
    }
  }
  // Samma utgångsläge: uppdraget som synkades ovan.
  runs.unshift(['/api/settings/difficulty', { difficulty: 'aspirant' }]);
  await G.evaluate(async () => {
    const { postJSON } = await import('/static/js/config.js');
    await postJSON('/api/settings/difficulty', { difficulty: 'aspirant' });
    await postJSON('/api/training/complete', { levelId: 1, mode: 'listen', firstTry: 5, total: 5 });
  });
  const play = (page) => page.evaluate(async (runs) => {
    const { postJSON } = await import('/static/js/config.js');
    await postJSON('/api/settings/avatar', { avatar: 'dino_detektiv' });
    const out = [];
    for (const [url, body] of runs) {
      const r = await postJSON(url, body);
      if (!r.progress) continue;
      const p = r.progress;
      // Första kontakten ges för telegram på servern, men för träning hos gästen.
      const own = (k) => k !== 'first_contact';
      out.push(JSON.stringify([r.stars, p.rank.key, p.rank.name, p.rank.stars, p.rankUp, p.completedLevels,
        p.levels.map(l => [l.id, l.sendStars, l.listenStars, l.unlocked]),
        (p.badges || []).filter(own).sort(), p.newBadges.map(b => b.key).filter(own).sort()]));
    }
    return out;
  }, runs);
  const [onServer, asGuest] = [await play(B), await play(G)];
  const differs = onServer.findIndex((s, i) => s !== asGuest[i]);
  ok('gästläget räknar som servern', onServer.length === 264 && differs === -1,
    differs === -1 ? String(onServer.length) : `${onServer[differs]} != ${asGuest[differs]}`);

  const exitCode = results.some(r => r.startsWith('FAIL') || r.startsWith('PAGEERROR')) ? 1 : 0;
  // Säkerhetsnät: browser.close() kan i sällsynda fall hänga – tvinga exit.
  setTimeout(() => process.exit(exitCode), 4000).unref();
  await browser.close();
  process.exit(exitCode);
})().catch(e => { console.error('CRASH ' + e.message); process.exit(2); });
