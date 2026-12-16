// Runs lexicon's checks in the page. Every string from a file or the
// gallery goes in as text, never as HTML.
(function () {
  const $ = id => document.getElementById(id);
  const el = (tag, cls, text) => {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text != null) e.textContent = text;
    return e;
  };
  const files = {main: null, old: null};
  let ready = false;
  let lastIssues = [];

  // Load the checker.
  const go = new Go();
  addEventListener('lexicon-ready', () => {
    ready = true;
    status('Ready. Files stay on this device.');
    if (files.main) run();
  });
  // Some static hosts serve .wasm without application/wasm, which
  // instantiateStreaming refuses; fall back to compiling the bytes.
  WebAssembly.instantiateStreaming(fetch('lexicon.wasm'), go.importObject)
    .catch(() => fetch('lexicon.wasm').then(r => r.arrayBuffer()).then(b => WebAssembly.instantiate(b, go.importObject)))
    .then(r => go.run(r.instance))
    .catch(e => status('Could not load the checker: ' + e.message, true));

  function status(text, error) {
    $('status').textContent = text;
    $('status').classList.toggle('error', !!error);
  }

  // File inputs and drag and drop.
  for (const slot of ['main', 'old']) {
    const input = $('file-' + slot), drop = $('drop-' + slot);
    input.addEventListener('change', () => input.files[0] && take(slot, input.files[0]));
    drop.addEventListener('dragover', e => { e.preventDefault(); drop.classList.add('over'); });
    drop.addEventListener('dragleave', () => drop.classList.remove('over'));
    drop.addEventListener('drop', e => {
      e.preventDefault();
      drop.classList.remove('over');
      const list = [...e.dataTransfer.files];
      if (slot === 'main' && list.length === 2) {
        // Two files dropped together: the second in name order is treated as the newer one.
        list.sort((a, b) => a.name.localeCompare(b.name, undefined, {numeric: true}));
        take('old', list[0]);
        take('main', list[1]);
      } else if (list[0]) take(slot, list[0]);
    });
  }

  async function take(slot, file) {
    if (file.size > 16 * 1024 * 1024) return status(file.name + ' is larger than 16 MB.', true);
    files[slot] = {name: file.name, bytes: new Uint8Array(await file.arrayBuffer())};
    $('name-' + slot).textContent = file.name;
    $('drop-' + slot).classList.add('has');
    if (files.main) run();
  }

  $('sample').addEventListener('click', async () => {
    const load = async name => ({name, bytes: new Uint8Array(await (await fetch('samples/' + name)).arrayBuffer())});
    files.old = await load('sample_de_1.0.ts');
    files.main = await load('sample_de_1.1.ts');
    $('name-old').textContent = files.old.name; $('drop-old').classList.add('has');
    $('name-main').textContent = files.main.name; $('drop-main').classList.add('has');
    run();
  });

  function run() {
    if (!ready) return status('Loading the checker…');
    const t0 = performance.now();
    const r = JSON.parse(lexiconCheck(files.main.bytes));
    if (!r.ok) {
      $('report').hidden = true;
      return status(files.main.name + ': ' + r.error, true);
    }
    let d = null;
    if (files.old) {
      d = JSON.parse(lexiconDiff(files.old.bytes, files.main.bytes));
      if (!d.ok) return status(d.error, true);
    }
    status(`Checked in ${Math.round(performance.now() - t0)} ms on this device.`);
    render(r, d);
  }

  function cards(target, items) {
    target.replaceChildren(...items.map(([num, lab, cls]) => {
      const c = el('div', 'card ' + (cls || ''));
      c.append(el('div', 'num', String(num)), el('div', 'lab', lab));
      return c;
    }));
  }

  function render(r, d) {
    $('report').hidden = false;
    $('report-name').textContent = files.main.name + (r.language ? ` · ${r.language}` : '');
    cards($('summary'), [
      [r.units, 'strings'], [r.translated, 'translated'],
      [r.counts.error || 0, 'errors', (r.counts.error ? 'err' : 'ok')],
      [r.counts.review || 0, 'need review', r.counts.review ? 'rev' : ''],
      [r.counts.warning || 0, 'warnings'],
    ]);
    $('diff').hidden = !d;
    if (d) {
      const items = [[d.added, 'new'], [d.modified, 'changed'], [d.unchanged, 'unchanged'], [d.removed, 'removed']];
      if (d.has_translations) items.push([d.reusable, 'translations reusable', 'ok'], [d.stale, 'translations now stale', d.stale ? 'rev' : ''], [d.need_work, 'strings need translating']);
      cards($('diff-cards'), items);
      $('diff-note').textContent = d.has_translations
        ? `${d.reusable} of ${d.unchanged} unchanged strings already have a finished translation in the previous release, so only ${d.need_work} need a translator.` + (d.modified_by_similarity ? ` ${d.modified_by_similarity === 1 ? '1 changed string was' : d.modified_by_similarity + ' changed strings were'} matched by similarity, since Qt keys messages without ids by their text.` : '')
        : 'The previous file has no finished translations, so this counts strings only.';
      const tb = $('diff-table').querySelector('tbody');
      tb.replaceChildren(...[...d.items, ...d.removed_items].slice(0, 1000).map(it => {
        const tr = el('tr');
        const src = it.kind === 'modified' ? `${it.previous}\n→ ${it.source}` : it.source;
        tr.append(el('td', 'mono', it.line ? String(it.line) : ''), el('td', '', it.kind + (it.stale ? ' (stale)' : '')), el('td', '', it.context), el('td', 'text', src));
        return tr;
      }));
    }
    lastIssues = r.issues;
    drawIssues();
    $('report').scrollIntoView({behavior: 'smooth', block: 'start'});
  }

  function drawIssues() {
    const on = new Set([...document.querySelectorAll('#sev-filter button.on')].map(b => b.dataset.sev));
    const rows = lastIssues.filter(i => on.has(i.severity)).slice(0, 2000);
    $('issues-empty').hidden = rows.length > 0;
    $('issues').querySelector('tbody').replaceChildren(...rows.map(i => {
      const tr = el('tr');
      const sev = el('td');
      sev.append(el('div', 'sev ' + i.severity, i.severity), el('div', 'mono small', i.rule));
      const cells = [el('td', 'mono', String(i.line)), sev, el('td', 'text', i.source), el('td', 'text', i.forms.join('\n‖ ')), el('td', '', i.message)];
      ['Line', 'Rule', 'Source', 'Translation', 'Why'].forEach((l, n) => cells[n].dataset.label = l);
      tr.append(...cells);
      return tr;
    }));
  }
  document.querySelectorAll('#sev-filter button').forEach(b => b.addEventListener('click', () => { b.classList.toggle('on'); drawIssues(); }));

  // Gallery of real projects.
  fetch('data/gallery.json').then(r => r.json()).then(g => {
    const tot = k => g.projects.reduce((a, p) => a + p[k], 0);
    $('projects-lead').textContent = `I ran these checks over the translation files ${g.projects.length} open-source Qt applications ship in a release: ` +
      `${tot('files').toLocaleString()} files, ${tot('translated').toLocaleString()} translated strings. ` +
      `Each finding below was then compiled with Qt ${g.qt}'s own lrelease and looked up through QTranslator, the way the app does, to see what users get. ` +
      `${tot('reportable').toLocaleString()} translated strings show users a raw placeholder, lose a value or fall back to English, are still used by the released code, and were still the same on each project's main branch when checked. ` +
      `Links go to the line in the released file.`;
    $('project-list').replaceChildren(...g.projects.filter(p => p.reportable).map(project));
  }).catch(() => { $('projects-lead').textContent = 'Could not load the project results.'; });

  function project(p) {
    const det = el('details', 'project');
    const sum = el('summary');
    const stat = (n, lab) => { const s = el('span', 'stat'); s.append(el('b', '', n.toLocaleString()), document.createTextNode(' ' + lab)); return s; };
    const h = el('h3');
    const a = el('a', '', p.name);
    a.href = `https://github.com/${p.repo}/tree/${p.commit}`;
    h.append(a, el('span', 'muted', ' ' + p.release));
    sum.append(h, stat(p.reportable, 'broken strings'), stat(p.languages, 'languages'), stat(p.files, 'files'), stat(p.translated, 'translations scanned'), el('span', 'stat', 'fixed on ' + p.platform));
    det.append(sum);
    det.addEventListener('toggle', () => {
      if (!det.open || det.querySelector('.body')) return;
      const body = el('div', 'body');
      const search = el('input');
      search.type = 'search';
      search.placeholder = 'Filter by language or text';
      const wrap = el('div', 'table-wrap');
      const table = el('table');
      table.innerHTML = '<thead><tr><th>Lang</th><th>Problem</th><th>English</th><th>What users see</th><th>Line</th></tr></thead><tbody></tbody>';
      const draw = () => {
        const q = search.value.trim().toLowerCase();
        // A language code filters by language; anything else searches the text.
        const isLocale = p.strings.some(s => s.locale.toLowerCase() === q);
        const rows = p.strings.filter(s => !q || (isLocale ? s.locale.toLowerCase() === q : (s.english + s.shown).toLowerCase().includes(q)));
        table.tBodies[0].replaceChildren(...rows.map(s => {
          const tr = el('tr');
          const link = el('a', 'mono', 'L' + s.line);
          link.href = s.url;
          link.rel = 'noopener';
          const td = el('td'); td.append(link);
          const cells = [el('td', 'mono', s.locale), el('td', '', s.problem), el('td', 'text', s.english), el('td', 'text', s.shown), td];
          ['Lang', 'Problem', 'English', 'What users see', 'Line'].forEach((l, i) => cells[i].dataset.label = l);
          tr.append(...cells);
          return tr;
        }));
      };
      search.addEventListener('input', draw);
      wrap.append(table);
      body.append(search, wrap);
      det.append(body);
      draw();
    });
    return det;
  }
})();
