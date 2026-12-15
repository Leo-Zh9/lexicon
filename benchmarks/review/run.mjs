// Experiment E: naive client-side review table against server-side
// processing, in headless Chrome. See docs/evaluation-protocol.md.
//
//   node benchmarks/review/run.mjs --project keepassxc-e --release 2.8.0 --out results/raw/review-table.json
import puppeteer from 'puppeteer-core';
import fs from 'node:fs';
import os from 'node:os';

const args = Object.fromEntries(process.argv.slice(2).reduce((a, v, i, all) => (v.startsWith('--') ? [...a, [v.slice(2), all[i + 1]]] : a), []));
const base = args.api || 'http://127.0.0.1:8080';
const runs = Number(args.runs || 5);
const chrome = args.chrome || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const q = new URLSearchParams({project: args.project, release: args.release, locale: args.locale ?? ''});
const pages = {
  naive: `${base}/static/bench/review-naive.html?${q}`,
  server: `${base}/review?${q}`,
};

const median = v => { const s = [...v].sort((a, b) => a - b); return s[Math.floor(s.length / 2)]; };

async function measure(browser, url) {
  const page = await browser.newPage();
  await page.setViewport({width: 1600, height: 1000});
  const cdp = await page.createCDPSession();
  await cdp.send('Network.enable');
  await cdp.send('Performance.enable');
  await cdp.send('Network.setCacheDisabled', {cacheDisabled: true});
  const data = {bytes: 0, serverDbMs: null};
  const reqs = new Map();
  cdp.on('Network.responseReceived', e => {
    if (e.response.url.includes('/review')) {
      reqs.set(e.requestId, true);
      const st = e.response.headers['server-timing'] || e.response.headers['Server-Timing'];
      const m = st && /dur=([\d.]+)/.exec(st);
      if (m && data.serverDbMs === null) data.serverDbMs = Number(m[1]);
    }
  });
  cdp.on('Network.loadingFinished', e => { if (reqs.has(e.requestId)) data.bytes += e.encodedDataLength; });
  await page.goto(url, {waitUntil: 'domcontentloaded'});
  await page.waitForFunction('window.__firstDraw', {timeout: 120000, polling: 50});
  const firstDraw = await page.evaluate('window.__firstDraw');
  await cdp.send('HeapProfiler.collectGarbage');
  const metrics = Object.fromEntries((await cdp.send('Performance.getMetrics')).metrics.map(m => [m.name, m.value]));
  const timed = fn => page.evaluate(`new Promise(done => {
    const t = window.__table, t0 = performance.now();
    t.one('draw', () => done(performance.now() - t0));
    ${fn}
  })`);
  const searchMs = await timed(`t.search('database').draw();`);
  const sortMs = await timed(`t.order([3, 'desc']).draw();`);
  const rows = await page.evaluate('window.__table.page.info().recordsDisplay');
  await page.close();
  return {firstDrawMs: firstDraw, responseBytes: data.bytes, serverDbMs: data.serverDbMs, jsHeapBytes: metrics.JSHeapUsedSize,
    domNodes: metrics.Nodes, searchMs, sortMs, rowsAfterSearch: rows};
}

const browser = await puppeteer.launch({executablePath: chrome, headless: true, args: ['--no-first-run', '--js-flags=--expose-gc']});
const version = await browser.version();
const out = {date: new Date().toISOString(), chrome: version, node: process.version, cpu: os.cpus()[0].model, cpus: os.cpus().length,
  memoryGB: Math.round(os.totalmem() / 2 ** 30), workload: Object.fromEntries(q), runs: {}};
for (const [name, url] of Object.entries(pages)) {
  out.runs[name] = [];
  await measure(browser, url); // warm-up, not recorded
  for (let i = 0; i < runs; i++) out.runs[name].push(await measure(browser, url));
}
await browser.close();
out.median = Object.fromEntries(Object.entries(out.runs).map(([k, rs]) => [k, Object.fromEntries(
  Object.keys(rs[0]).map(f => [f, median(rs.map(r => r[f]))]))]));
fs.writeFileSync(args.out, JSON.stringify(out, null, 1) + '\n');
console.log(JSON.stringify(out.median, null, 1));
