// Screenshots of the running app for the README. Needs the compose stack
// with the evaluation data loaded (benchmarks/retrieval/setup.sh and the
// keepassxc-e project).
import puppeteer from 'puppeteer-core';

const base = 'http://127.0.0.1:8080';
const browser = await puppeteer.launch({executablePath: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', headless: true});
const page = await browser.newPage();
await page.setViewport({width: 1600, height: 1000, deviceScaleFactor: 2});

async function shot(url, file, after) {
  await page.goto(base + url, {waitUntil: 'networkidle0'});
  if (after) await after();
  await new Promise(r => setTimeout(r, 400));
  await page.screenshot({path: `docs/screenshots/${file}`});
}

await shot('/?project=keepassxc-e&release=2.8.0', 'dashboard.png');
// A modified string: previous source, diff and the old approved translation.
await shot('/review?project=keepassxc-eval&release=2.8.0&locale=de&change=modified', 'review-modified.png', async () => {
  await page.waitForSelector('#review tbody tr');
  await page.click('#review tbody tr:nth-child(1) td:nth-child(4)');
  await page.waitForSelector('#detail [data-f="diff"]');
});
// Shipped Arabic strings the validator blocks.
await shot('/review?project=keepassxc-e&release=2.8.0&locale=ar&validation=error', 'review-errors.png', async () => {
  await page.waitForSelector('#review tbody tr');
  await page.click('#review tbody tr:nth-child(1) td:nth-child(4)');
  await page.waitForSelector('#detail [data-f="issues"] li');
});
await browser.close();
