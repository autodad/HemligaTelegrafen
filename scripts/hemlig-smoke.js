// hemlig-smoke.js – röktest av hemliga radion och kodknäckaren. Krav och
// miljövariabler som i browser-smoke.js. SHOTS=mapp sparar skärmbilder.
const { chromium } = require('playwright-core');

const BASE = process.env.BASE || 'http://127.0.0.1:18082';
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
  async function agent(user, pw, difficulty) {
    const ctx = await browser.newContext({ viewport: { width: 375, height: 667 } });
    const page = await ctx.newPage();
    page.on('pageerror', (e) => ok('inga skriptfel', false, e.message));
    await page.goto(BASE + '/login');
    await page.fill('input[name=username]', user);
    await page.fill('input[name=password]', pw);
    await page.click('button[type=submit]');
    await page.waitForURL('**/hem');
    await page.evaluate(async (difficulty) => {
      const { postJSON } = await import('/static/js/config.js');
      await postJSON('/api/settings/difficulty', { difficulty });
    }, difficulty);
    return page;
  }
  const A = await agent('agent1', process.env.PW1, 'nyborjare');
  const B = await agent('agent2', process.env.PW2, 'aspirant');
  const shot = async (page, name) => { if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/${name}.png`, fullPage: true }); };
  const fits = (page) => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);

  // Klienten och servern kodar likadant, och klienten kan avkoda allt.
  const parity = await A.evaluate(async () => {
    const { postJSON } = await import('/static/js/config.js');
    const { encode, decode } = await import('/static/js/cipher.js');
    const bad = [];
    let n = 0;
    const keys = { spegel: [''], kodord: ['SOL', 'ÖRN', 'HEMLIGT'] };
    for (const text of ['VI SES VID EKEN', 'ÅÄÖ 73 ABCDEF', 'MÖT MIG KLOCKAN 7 VID DEN GAMLA BRYGGAN']) {
      for (const [id, min, max] of [['caesar', 1, 28], ['skytale', 2, 8], ['staket', 2, 6], ['spegel'], ['kodord']]) {
        for (const key of keys[id] || Array.from({ length: max - min + 1 }, (_, i) => String(min + i))) {
          const mine = encode(id, key, text);
          const r = await postJSON('/api/messages', { to: 'agent2', text, cipher: id, key, check: true }).catch((e) => ({ coded: e.message }));
          const back = decode(id, key, mine);
          n++;
          if (r.coded !== mine || back.replaceAll(' ', '') !== text.replaceAll(' ', '')) bad.push(`${id} ${key}: ${mine} / ${r.coded}`);
        }
      }
    }
    return { n, bad };
  });
  ok('klienten och servern kodar likadant', parity.n === 132 && !parity.bad.length, parity.bad[0] || String(parity.n));

  // ---- Sända ----
  await A.goto(BASE + '/radio');
  await A.waitForSelector('[data-compose][data-ready]');
  await shot(A, '1-radio');
  await A.click('.rivet');
  await A.waitForSelector('[data-cipher]');
  ok('lampan öppnar hemliga radion', A.url().endsWith('/radio/hemlig') && await A.locator('.cipher-card').count() === 5);
  await A.click('.cipher-card[data-cipher="caesar"]');
  ok('utan text händer inget', await A.locator('[data-view="1"]').isVisible());

  await A.fill('[data-text]', 'vi ses vid eken!');
  ok('texten städas', (await A.inputValue('[data-text]')) === 'VI SES VID EKEN');
  await shot(A, '2-skriv');
  for (const id of ['caesar', 'skytale', 'spegel', 'staket', 'kodord']) {
    await A.click(`.cipher-card[data-cipher="${id}"]`);
    if (id === 'kodord') await A.fill('[data-keyword]', 'sol');
    if (id === 'skytale') {
      for (let i = 0; i < 4; i++) await A.click('[data-key-step="1"]');
      await shot(A, '3-skytale-tjock');
      for (let i = 0; i < 4; i++) await A.click('[data-key-step="-1"]');
    }
    await shot(A, `3-${id}`);
    ok(`${id} ryms på bredden`, await fits(A));
    await A.click('[data-view="2"] [data-back]');
  }

  await A.fill('[data-text]', 'DIN IDIOT');
  await A.click('.cipher-card[data-cipher="caesar"]');
  await A.click('[data-next]');
  await A.waitForFunction(() => document.querySelector('[data-feedback]').textContent);
  ok('ordfiltret stoppar före nycklingen', await A.locator('[data-view="2"]').isVisible(), await A.textContent('[data-feedback]'));
  await A.click('[data-view="2"] [data-back]');

  await A.selectOption('[data-recipient]', 'agent2');
  await A.fill('[data-text]', 'BQ B'); // blir ET E med tre steg
  await A.click('.cipher-card[data-cipher="caesar"]');
  await A.waitForTimeout(300);
  const wheel = await A.locator('.cipher-wheel').boundingBox();
  const cx = wheel.x + wheel.width / 2, cy = wheel.y + wheel.height / 2, r = wheel.width * 0.3;
  await A.mouse.move(cx, cy - r);
  await A.mouse.down();
  for (let d = 0; d <= 38; d += 2) await A.mouse.move(cx + r * Math.sin(d * Math.PI / 180), cy - r * Math.cos(d * Math.PI / 180));
  await A.mouse.up();
  ok('skivan går att vrida med fingret', (await A.textContent('[data-key-value]')) === '0', await A.textContent('[data-key-value]'));
  for (let i = 0; i < 3; i++) await A.click('[data-key-step="1"]');
  ok('förhandsvisningen är kodad', (await A.textContent('.cipher-out')) === 'ET E');
  await A.click('[data-next]');
  await A.waitForSelector('[data-view="3"]:not(.hidden)');
  await shot(A, '4-nyckla');
  ok('nycklingen ryms utan rullning', await A.evaluate(() => document.documentElement.scrollHeight <= window.innerHeight));
  const press = async (ms) => {
    await A.keyboard.down('Space'); await A.waitForTimeout(ms); await A.keyboard.up('Space'); await A.waitForTimeout(1800);
  };
  await A.evaluate(() => document.activeElement.blur());
  await press(450);
  ok('fel bokstav räknas inte', (await A.textContent('[data-key-feedback]')).includes('Nyckla E')
    && await A.locator('.tele-tile.is-solved').count() === 0);
  await press(70); await press(450);
  ok('Sänd är låst tills allt är nycklat', await A.locator('[data-send]').isDisabled());
  await press(70);
  await A.click('[data-send]');
  await A.waitForSelector('[data-view="1"]:not(.hidden)');
  ok('hemligt telegram skickat', (await A.inputValue('[data-text]')) === '');
  await A.goto(BASE + '/radio');
  const sent = await A.textContent('[data-sent-list] li:first-child');
  ok('skickade visar klartext och kod', sent.includes('BQ B') && sent.includes('ET E') && sent.includes('Caesar'));

  // ---- Ta emot och knäcka ----
  await B.goto(BASE + '/inkorg');
  await B.click('.inbox-item >> nth=0');
  await B.waitForSelector('[data-telegram][data-ready]');
  ok('luppen syns inte före avkodningen', !(await B.locator('[data-crack-link]').isVisible()));
  await B.click('[data-step="0"]');
  await B.fill('[data-guess-input]', 'ET E');
  await B.click('[data-guess]');
  await B.waitForSelector('[data-crack-link]:not(.hidden)');
  ok('klartexten läcker inte', !(await B.content()).includes('BQ B'));
  await B.waitForTimeout(3000);
  await shot(B, '5-telegram');
  await B.click('[data-crack-link]');
  await B.waitForSelector('.cipher-wheel');
  ok('aspiranten får inte chiffret gratis', (await B.textContent('[data-feedback]')) === '');
  await B.click('[data-solve]');
  await B.waitForFunction(() => document.querySelector('[data-feedback]').textContent);
  ok('fel inställning godkänns inte', !(await B.locator('[data-solved]').isVisible()));
  for (const id of ['skytale', 'spegel', 'staket', 'kodord']) await B.click(`.crack-tab[data-cipher="${id}"]`);
  await B.click('[data-hint]');
  await B.waitForSelector('.crack-tab.is-active[data-cipher="caesar"]');
  ok('ledtråden visar chiffret men inte nyckeln', (await B.textContent('[data-key-value]')) === '0');
  for (let i = 0; i < 3; i++) await B.click('[data-key-step="1"]');
  await shot(B, '6-knackaren');
  ok('kodknäckaren ryms på bredden', await fits(B));
  ok('kodknäckaren ryms utan rullning', await B.evaluate(() => document.documentElement.scrollHeight <= window.innerHeight),
    String(await B.evaluate(() => document.documentElement.scrollHeight)));
  await B.click('[data-solve]');
  await B.waitForSelector('[data-solved]:not(.hidden)');
  ok('koden knäckt', (await B.textContent('[data-plain-text]')) === 'BQ B');
  await B.goto(BASE + '/inkorg');
  ok('inkorgen visar att koden är knäckt', (await B.textContent('.inbox-item >> nth=0')).includes('Koden knäckt'));
  await B.click('.inbox-item >> nth=0');
  await B.click('[data-crack-link]');
  await B.waitForSelector('[data-solved]:not(.hidden)');
  ok('lösningen finns kvar', (await B.textContent('.cipher-out')) === 'BQ B');

  await browser.close();
  process.exit(failed ? 1 : 0);
})().catch((e) => { console.error('CRASH ' + e.message); process.exit(2); });
