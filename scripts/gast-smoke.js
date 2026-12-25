// gast-smoke.js – röktest av gästläget: på en server (/gast/) eller som
// fristående webbsida. Krav som i browser-smoke.js.
//
//	BASE=http://127.0.0.1:18082/gast/ node scripts/gast-smoke.js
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
