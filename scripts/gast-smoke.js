// gast-smoke.js – röktest av gästläget: på en server (/gast/) eller som
// fristående webbsida. Krav som i browser-smoke.js.
//
//	BASE=http://127.0.0.1:18082/gast/ node scripts/gast-smoke.js
//
// SHOTS=mapp sparar skärmbilder av hemliga telegram.
const { chromium } = require('playwright-core');

const BASE = process.env.BASE || 'http://127.0.0.1:18082/gast/';
let failed = false;
function ok(name, cond, extra) {
  if (!cond) failed = true;
  console.log(`${cond ? 'PASS' : 'FAIL'} ${name}${extra ? ' :: ' + extra : ''}`);
}

(async () => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM || '/usr/bin/chromium-browser',
    args: ['--no-sandbox', '--disable-dev-shm-usage'],
  });
  const ctx = await browser.newContext({ viewport: { width: 393, height: 852 } });
  const P = await ctx.newPage();
  P.on('pageerror', (e) => ok('inga skriptfel', false, e.message));
  P.on('dialog', (d) => d.accept());
  const missing = [];
  P.on('response', (r) => { if (r.status() >= 400) missing.push(`${r.status()} ${r.url()}`); });
  const outside = [];
  P.on('request', (r) => { if (!r.url().startsWith(new URL(BASE).origin)) outside.push(r.url()); });
  const ready = () => P.waitForSelector('body[data-ready]', { timeout: 8000 });

  await P.goto(BASE);
  await ready();
  ok('Hem visas för gästen', await P.locator('#main').isVisible());
  ok('ny gäst: bara siluetter', await P.locator('[data-gadget]').count() === 9
    && await P.locator('[data-gadget="1"]').count() === 0);

  // Ljudknappen byter symbol direkt och minns valet.
  const icon = () => P.getAttribute('[data-nav-sound-img]', 'src');
  await P.click('#btn-mute');
  const off = await icon();
  await P.reload();
  await ready();
  const kept = await icon();
  await P.click('#btn-mute');
  ok('ljudknappen byter symbol', off.endsWith('nav_sound_off.png') && kept === off && (await icon()).endsWith('nav_sound.png'));

  // Avatar och svårighetsgrad sparas.
  await P.click('[data-avatar-toggle]');
  await P.click('[data-avatar="grynet_ghost"]');
  await P.waitForSelector('[data-avatar-hero] img');
  await P.click('[data-diff-open]');
  ok('svåraste graden följer avataren', (await P.textContent('[data-set-difficulty="agent"] .diff-name')) === 'Spökjägare');
  await Promise.all([P.waitForEvent('load'), P.click('[data-set-difficulty="aspirant"]')]);
  await ready();
  ok('val finns kvar efter omladdning', (await P.textContent('[data-diff-open]')) === 'Aspirant'
    && (await P.getAttribute('[data-avatar-hero] img', 'src')).includes('grynet_ghost'));

  // Ett helt uppdrag: nyckla nivå 1 med mellanslag.
  await P.click('header [data-train-link]');
  await ready();
  ok('träningen har fusk-lappen som aspirant', await P.locator('[data-drawer-toggle]').count() === 1, P.url());
  ok('bara nivå 1 är öppen', await P.locator('[data-level-card][data-locked="0"]').count() === 1);
  await P.click('[data-level-id="1"] [data-start-mission="send"]');
  for (let i = 0; i < 60; i++) {
    const step = await Promise.race([
      P.waitForSelector('[data-summary]:not(.hidden)', { timeout: 6000 }).then(() => 'klar', () => null),
      P.waitForSelector('.alpha-card.is-guide', { timeout: 6000, state: 'attached' }).then(() => 'bokstav', () => null),
    ]);
    if (step === 'klar') break;
    const code = await P.locator('.alpha-card.is-guide').first().getAttribute('data-code').catch(() => '');
    for (const sym of code || '') {
      await P.keyboard.down('Space');
      await P.waitForTimeout(sym === '.' ? 70 : 420);
      await P.keyboard.up('Space');
      await P.waitForTimeout(2300);
    }
  }
  ok('uppdraget ger stjärnor', (await P.textContent('[data-summary-stars]')) === '★★★');
  const news = await P.textContent('[data-summary-badges]');
  ok('uppdraget ger grad och märken', news.includes('Signalist') && news.includes('Första kontakten'), news);

  await P.goto(BASE);
  await ready();
  ok('Hem räknar uppdraget', (await P.textContent('[data-missions-done]')).startsWith('1 av 16')
    && await P.locator('[data-gadget="1"]').count() === 2);
  ok('alla filer finns', missing.length === 0, missing.join(' '));
  ok('inga anrop utanför sidan', outside.length === 0, outside.join(' '));

  // Offline: allt ska fungera efter första besöket.
  const worker = await P.evaluate(() => Promise.race([
    navigator.serviceWorker.ready.then(() => true), new Promise(r => setTimeout(r, 15000, false))]));
  ok('tjänstearbetaren är igång', worker);
  await P.reload();
  await ready();
  await P.waitForTimeout(1500);
  await ctx.setOffline(true);
  await P.reload();
  await ready();
  ok('offline: Hem har kvar framstegen', (await P.textContent('[data-missions-done]')).startsWith('1 av 16'));
  await P.click('header [data-train-link]');
  await ready();
  await P.click('[data-level-id="1"] [data-start-mission="listen"]');
  ok('offline: ett uppdrag startar', await P.locator('[data-play]').isVisible());
  await P.goto(BASE);
  await ready();
  await Promise.all([P.waitForEvent('load'), P.click('[data-guest-reset]')]);
  await ready();
  ok('börja om nollställer allt', (await P.textContent('[data-missions-done]')).startsWith('0 av 16'));

  // ---- Hemligt telegram: skriv, få en länk och knäck den på en annan telefon ----
  const shot = async (page, name) => { if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/${name}.png`, fullPage: true }); };
  const phone = async (difficulty) => {
    const c = await browser.newContext({ viewport: { width: 375, height: 667 } });
    await c.addInitScript((d) => localStorage.getItem('ht.guest') || localStorage.setItem('ht.guest', JSON.stringify({ difficulty: d, avatar: 'redpanda_spion' })), difficulty);
    const p = await c.newPage();
    p.on('pageerror', (e) => ok('inga skriptfel', false, e.message));
    p.on('request', (r) => { if (!r.url().startsWith(new URL(BASE).origin)) outside.push(r.url()); });
    p.on('response', (r) => { if (r.status() >= 400) missing.push(`${r.status()} ${r.url()}`); });
    return p;
  };
  const isReady = (p) => p.waitForSelector('body[data-ready]', { timeout: 8000 });
  const fits = (p) => p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);
  const S = await phone('nyborjare');
  await S.goto(BASE);
  await isReady(S);
  await shot(S, 'g0-hem');
  await S.setViewportSize({ width: 360, height: 560 });
  ok('låg skärm: Hemligt telegram syns på Hem', await S.evaluate(() => document.querySelector('.quicklink[data-secret-link]').getBoundingClientRect().bottom <= window.innerHeight));
  await S.setViewportSize({ width: 375, height: 667 });
  await S.click('[data-secret-link]');
  await isReady(S);
  await S.fill('[data-from]', 'örn 7');
  await S.fill('[data-text]', 'BQ B'); // blir ET E med tre steg
  await shot(S, 'g1-skriv');
  await S.click('.cipher-card[data-cipher="kodord"]');
  await S.click('[data-next]');
  ok('kodord krävs', await S.waitForFunction(() => document.querySelector('[data-feedback]').textContent.includes('nyckeln'), null, { timeout: 3000 }).then(() => true, () => false));
  await S.click('[data-view="2"] [data-back]');
  await S.click('.cipher-card[data-cipher="caesar"]');
  await S.click('[data-next]');
  await S.waitForSelector('[data-view="3"]:not(.hidden)');
  // Android med webbläsarens fält och systemknapparna framme.
  const low = (sel) => S.evaluate((q) => q.every((s) => { const b = document.querySelector(s).getBoundingClientRect(); return b.height > 0 && b.bottom <= window.innerHeight; }), sel);
  await S.setViewportSize({ width: 360, height: 560 });
  ok('låg skärm: nyckeln och Sänd syns utan rullning', await low(['.keyer-hit', '[data-send]']));
  await shot(S, 'g1b-lag-skarm');
  await S.setViewportSize({ width: 375, height: 667 });
  await S.evaluate(() => document.activeElement.blur());
  for (const ms of [70, 450, 70]) {
    await S.keyboard.down('Space'); await S.waitForTimeout(ms); await S.keyboard.up('Space'); await S.waitForTimeout(1800);
  }
  await S.click('[data-send]');
  await S.waitForSelector('[data-view="4"]:not(.hidden)');
  const link = await S.inputValue('[data-link]');
  ok('telegrammet blir en länk', link.startsWith(BASE + 'telegram/#') && !/BQ|ET/.test(link.split('#')[0]), link);
  await S.click('[data-copy-link]');
  ok('länken går att kopiera', (await S.waitForFunction(() => /kopierad/.test(document.getElementById('toast').textContent), null, { timeout: 3000 }).then(() => true, () => false)));
  ok('QR-koden är ritad', await S.evaluate(() => document.querySelector('.qr-image').naturalWidth > 200));
  ok('delningen ryms på bredden', await fits(S));
  await S.waitForTimeout(3000);
  await shot(S, 'g2-dela');
  await S.emulateMedia({ media: 'print' });
  ok('utskriften visar bara pappret', await S.locator('[data-print]').isVisible() && !(await S.locator('[data-secret-radio]').isVisible()));
  const paper = await S.textContent('[data-print]');
  ok('utskriften avslöjar inget', paper.includes('ÖRN 7') && !paper.includes('BQ') && !paper.includes('Caesar'));
  await shot(S, 'g3-papper');
  await S.emulateMedia({ media: 'screen' });
  await S.reload();
  await isReady(S);
  ok('agentnamnet finns kvar', (await S.inputValue('[data-from]')) === 'ÖRN 7');

  const R = await phone('aspirant');
  const sentUrls = [];
  R.on('request', (r) => sentUrls.push(r.url() + (r.postData() || '')));
  await R.goto(link);
  await isReady(R);
  ok('mottagaren ser avsändaren', (await R.textContent('h1')).includes('ÖRN 7') && (await R.getAttribute('[data-telegram] .msg-avatar', 'src')).includes('redpanda_spion'));
  ok('ett länktelegram ryms utan rullning', await R.evaluate(() => document.documentElement.scrollHeight <= window.innerHeight));
  await shot(R, 'g4-telegram');
  await R.click('[data-step="0"]');
  await R.fill('[data-guess-input]', 'fel');
  await R.click('[data-guess]');
  await R.waitForFunction(() => document.querySelector('[data-guess-feedback]').textContent.includes('Inte riktigt'));
  await R.fill('[data-guess-input]', 'et e');
  await R.click('[data-guess]');
  await R.waitForSelector('[data-crack-link]:not(.hidden)');
  await R.click('[data-crack-link]');
  await isReady(R);
  ok('kodknäckaren har den hemliga texten', (await R.textContent('[data-coded-text]')) === 'ET E');
  for (let i = 0; i < 3; i++) await R.click('[data-key-step="1"]');
  await R.click('[data-solve]');
  await R.waitForSelector('[data-solved]:not(.hidden)');
  ok('koden är knäckt', (await R.textContent('[data-plain-text]')) === 'BQ B');
  await R.waitForTimeout(3000);
  await shot(R, 'g5-knackt');
  await R.click('[data-keep-hash]');
  await isReady(R);
  ok('avkodningen minns', await R.locator('[data-crack-link]').isVisible());
  const secret = link.split('#')[1];
  ok('telegrammet skickas aldrig till servern', !sentUrls.some((u) => u.split('#')[0].includes(secret) || /BQ/.test(u)));
  await R.goto(link.slice(0, -4));
  await isReady(R);
  ok('avklippt länk ger ett begripligt fel', (await R.textContent('#main')).includes('gick inte att läsa'));
  ok('hemliga telegram: alla filer finns', missing.length === 0, missing.join(' '));
  ok('hemliga telegram: inga anrop utanför sidan', outside.length === 0, outside.join(' '));

  // Nätet hackar till medan sidan laddas: den räddar sig själv, eller så går
  // det att försöka igen utan att tappa telegrammet i länken.
  for (const file of ['config.js', 'guest.js', 'telegram.js', 'config.json', 'app.css']) {
    const c = await browser.newContext({ serviceWorkers: 'block', viewport: { width: 360, height: 560 } });
    let left = 1;
    await c.route('**/' + file, (r) => (left-- > 0 ? r.abort() : r.continue()));
    const p = await c.newPage();
    await p.goto(link).catch(() => {});
    ok(`hackigt nät: sidan laddar om sig själv (${file})`, await p.waitForFunction(() => document.body?.dataset.ready && document.querySelector('h1').textContent.includes('ÖRN 7') && !document.querySelector('.boot-help').offsetHeight, null, { timeout: 8000 }).then(() => left < 0, () => false));
    await c.close();
  }
  const weak = await browser.newContext({ serviceWorkers: 'block', viewport: { width: 360, height: 560 } });
  let down = true;
  await weak.route('**/js/config.js', (r) => (down ? r.abort() : r.continue()));
  const W = await weak.newPage();
  await W.goto(link).catch(() => {});
  ok('dåligt nät: Försök igen visas', await W.waitForSelector('html[data-failed] [data-boot-retry]', { state: 'visible', timeout: 8000 }).then(() => true, () => false));
  await shot(W, 'g6-svag-signal');
  down = false;
  await W.click('[data-boot-retry]');
  ok('dåligt nät: telegrammet finns kvar efter Försök igen', await W.waitForSelector('body[data-ready]', { timeout: 8000 }).then(async () => (await W.textContent('h1')).includes('ÖRN 7'), () => false));
  // Kommer inte ens boot.js fram visas rutan ändå, efter tio sekunder.
  await weak.route('**/js/*.js', (r) => r.abort());
  await W.goto('about:blank');
  await W.goto(link).catch(() => {});
  ok('inga skript alls: rutan visas ändå', await W.waitForSelector('.boot-help', { state: 'visible', timeout: 14000 }).then(() => true, () => false));

  // Långsamt nät: det första trycket får inte gå förlorat.
  const slow = await browser.newContext({ serviceWorkers: 'block' });
  await slow.route('**/training.js', async (r) => { await new Promise(f => setTimeout(f, 1500)); await r.continue(); });
  const L = await slow.newPage();
  await L.goto(BASE + 'trana/');
  await L.click('[data-level-id="1"] [data-start-mission="listen"]');
  ok('långsamt nät: första trycket räknas', await L.waitForSelector('[data-play]', { timeout: 3000 }).then(() => true, () => false));

  await browser.close();
  process.exit(failed ? 1 : 0);
})().catch((e) => { console.error('CRASH ' + e.message); process.exit(2); });
