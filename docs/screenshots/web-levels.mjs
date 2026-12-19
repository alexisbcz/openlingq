// The guided course screens added with the levels up to C1: levels, a B2 and a C1 lesson,
// courses for French and Spanish speakers. Usage: node new.mjs <outdir> <first number>
import { chromium } from 'playwright';
const out = process.argv[2];
let n = Number(process.argv[3]) - 1;
const B = process.env.OLQ_URL;
const browser = await chromium.launch();

async function ctx(opts = {}) {
    const c = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, locale: 'en-US', ...opts });
    await c.addInitScript(() => localStorage.setItem('openlingq:onboarding-folded', '1'));
    await c.addInitScript(() => {
        const voices = ['en-US', 'es-ES', 'fr-FR', 'de-DE', 'it-IT', 'ru-RU', 'uk-UA', 'el-GR'].map((lang) => ({ lang, name: lang, voiceURI: lang, localService: true, default: lang === 'en-US' }));
        if (window.speechSynthesis) window.speechSynthesis.getVoices = () => voices;
    });
    return c;
}
async function shot(page, name, { full = false, url } = {}) {
    if (url) await page.goto(B + url, { waitUntil: 'networkidle' });
    await page.waitForTimeout(1500);
    const file = `${out}/${String(++n).padStart(2, '0')}-${name}.png`;
    await page.screenshot({ path: file, fullPage: full });
    console.log('ok', file);
}
async function login(c) {
    const p = await c.newPage();
    await p.goto(B + '/login', { waitUntil: 'networkidle' });
    await p.fill('input[type=email]', 'test@example.com');
    await p.fill('input[type=password]', 'password');
    await Promise.all([p.waitForURL('**/dashboard'), p.press('input[type=password]', 'Enter')]);
    return p;
}
async function startNext(p, slug) {
    await p.goto(`${B}/guided/courses/${slug}`, { waitUntil: 'networkidle' });
    const button = p.getByRole('button', { name: /^(Start|Commencer|Empezar)\s?: / });
    await Promise.all([p.waitForURL('**/guided/attempts/*'), button.first().click()]);
    await p.reload({ waitUntil: 'networkidle' });
}
async function begin(p) {
    await p.locator('main button').filter({ hasText: /^(Begin|Commencer|Empezar)$/ }).click();
    await p.waitForTimeout(300);
}
async function lesson(p, slug, name) {
    await startNext(p, slug);
    await shot(p, `guided-${name}-intro`);
    await begin(p);
    await shot(p, `guided-${name}-exercise`);
}

const only = process.env.ONLY;
const en = await ctx();
const p = await login(en);
if (!only || only === 'en') {
    await shot(p, 'guided-levels', { url: '/guided/courses/es-en' });
    await lesson(p, 'es-en', 'b2');
    await lesson(p, 'de-en', 'c1');
}
await en.close();
for (const [locale, slug, name] of [['fr-FR', 'it-fr', 'fr'], ['es-ES', 'de-es', 'es']]) {
    if (only && only !== name) continue;
    const c = await ctx({ locale });
    const q = await login(c);
    await shot(q, `guided-courses-${name}`, { url: '/guided', full: true });
    await shot(q, `guided-path-${slug}`, { url: `/guided/courses/${slug}` });
    await lesson(q, slug, slug);
    await c.close();
}
await browser.close();
