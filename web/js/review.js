// Review table: DataTables in server-side mode. Filtering, search, sorting
// and paging run in MySQL; the browser holds one page.
(async function () {
  const text = DataTable.render.text();
  const filters = ['status', 'validation', 'change'];
  const selected = new Map(); // identity_id:locale -> row
  const key = row => row.identity_id + ':' + row.locale;
  let ctx = await lx.pickers(() => { selected.clear(); table.ajax.reload(); });
  if (!ctx) {
    document.getElementById('detail').querySelector('.card-body').textContent = 'No projects yet. Import a file through the API first.';
    return;
  }
  const p = lx.params();
  for (const f of filters) {
    const el = document.getElementById('f-' + f);
    el.value = p.get(f) || '';
    el.onchange = () => { lx.setParams({[f]: el.value}); selected.clear(); table.ajax.reload(); };
  }
  const base = () => `/api/projects/${encodeURIComponent(ctx.project.slug)}/releases/${encodeURIComponent(document.getElementById('f-release').value)}`;
  const locale = () => document.getElementById('f-locale').value;
  const pageLen = Number(p.get('len')) || 25;

  const table = new DataTable('#review', {
    serverSide: true,
    processing: true,
    searchDelay: 300,
    pageLength: pageLen,
    lengthMenu: [10, 25, 50, 100],
    displayStart: Number(p.get('start')) || 0,
    search: {search: p.get('q') || ''},
    order: [[1, 'asc']],
    ajax(data, callback) {
      data.locale = locale();
      for (const f of filters) data[f] = document.getElementById('f-' + f).value;
      $.getJSON(base() + '/review?' + $.param(data)).done(callback)
        .fail(x => { document.getElementById('bulk-result').textContent = 'Loading failed: ' + x.status; });
    },
    columns: [
      {data: null, orderable: false, className: 'sel', render: (d, t, row) => t === 'display' ? `<input type="checkbox" class="form-check-input row-sel" aria-label="Select row">` : ''},
      {data: 'ordinal', render: (d, t, row) => t === 'display' ? text.display(row.unit_id || '#' + row.ordinal) : d},
      {data: 'context', render: text},
      {data: 'source', className: 'mono pre', render: text},
      {data: 'target', className: 'mono pre', defaultContent: '', render: text},
      {data: 'locale', orderable: false, render: text},
      {data: 'status', render: (d, t) => t === 'display' ? lx.badge(d).outerHTML : d},
      {data: 'validation', render: (d, t) => t === 'display' ? lx.badge(d).outerHTML : d},
      {data: 'source_revision_id', render: text},
      {data: 'updated_at', render: (d, t) => t === 'display' ? text.display(lx.ago(d)) : d},
    ],
    columnDefs: [{targets: [8], visible: window.innerWidth > 1400}],
    rowCallback(tr, row) {
      tr.querySelector('.row-sel').checked = selected.has(key(row));
      tr.tabIndex = -1;
    },
  });
  // lx.badge builds elements with textContent, so its outerHTML is escaped.

  window.__table = table;
  table.on('draw', () => {
    if (!window.__firstDraw && table.rows().count()) window.__firstDraw = performance.now();
    const info = table.page.info();
    lx.setParams({start: info.start || '', len: info.length === 25 ? '' : info.length, q: table.search() || ''});
    document.getElementById('select-page').checked = false;
    updateBulk();
    if (cursor >= 0) highlight(Math.min(cursor, table.rows({page: 'current'}).count() - 1));
  });

  // Selection.
  function updateBulk() {
    const n = selected.size;
    document.getElementById('bulk-approve').disabled = !n;
    document.getElementById('bulk-reject').disabled = !n;
    document.getElementById('bulk-approve').textContent = n ? `Approve selected (${n})` : 'Approve selected';
  }
  function toggle(rowIdx, on) {
    const row = table.row(rowIdx).data();
    const tr = table.row(rowIdx).node();
    if (on ?? !selected.has(key(row))) selected.set(key(row), row); else selected.delete(key(row));
    tr.querySelector('.row-sel').checked = selected.has(key(row));
    updateBulk();
  }
  $('#review tbody').on('click', 'input.row-sel', function (e) {
    e.stopPropagation();
    toggle(table.row($(this).closest('tr')).index());
  });
  document.getElementById('select-page').onchange = e => {
    table.rows({page: 'current'}).every(function () { toggle(this.index(), e.target.checked); });
  };

  async function bulk(decision) {
    const items = [...selected.values()].filter(r => r.translation_revision_id).map(r => ({
      release_id: 0, locale: r.locale, identity_id: r.identity_id, source_revision_id: r.source_revision_id,
      translation_revision_id: r.translation_revision_id, version: r.version,
    }));
    const skipped = selected.size - items.length;
    const out = document.getElementById('bulk-result');
    if (!items.length) { out.textContent = 'Selected rows have no translation to decide on.'; return; }
    const rel = await releaseId();
    items.forEach(i => i.release_id = rel);
    const r = await lx.api(`/api/projects/${encodeURIComponent(ctx.project.slug)}/review/decide`, {method: 'POST', body: JSON.stringify({decision, items})});
    if (!r.ok) { out.textContent = 'Failed: ' + (r.body.error || r.status); return; }
    const reasons = {};
    for (const x of r.body.results) if (!x.ok) reasons[x.reason] = (reasons[x.reason] || 0) + 1;
    const parts = Object.entries(reasons).map(([k, v]) => `${v} ${k.replaceAll('_', ' ')}`);
    if (skipped) parts.push(`${skipped} without translation`);
    out.textContent = `${decision}: ${r.body.applied} applied` + (parts.length ? ', not applied: ' + parts.join(', ') : '');
    selected.clear();
    table.ajax.reload(null, false);
  }
  document.getElementById('bulk-approve').onclick = () => bulk('approve');
  document.getElementById('bulk-reject').onclick = () => bulk('reject');

  let relIds = {};
  async function releaseId() {
    const name = document.getElementById('f-release').value;
    if (!relIds[name]) relIds = Object.fromEntries(ctx.releases.map(r => [r.name, r.id]));
    return relIds[name];
  }

  // Keyboard navigation.
  let cursor = -1;
  function highlight(i) {
    const n = table.rows({page: 'current'}).count();
    if (!n) return false;
    cursor = Math.max(0, Math.min(i, n - 1));
    table.rows().nodes().each(tr => tr.classList.remove('table-active'));
    const tr = table.row(cursor).node();
    tr.classList.add('table-active');
    tr.focus({preventScroll: false});
    return true;
  }
  function focusRow(i) {
    if (highlight(i)) openDetail(table.row(cursor).data());
  }
  function turnPage(dir) {
    const info = table.page.info();
    if ((dir === 'next' && info.page + 1 >= info.pages) || (dir === 'previous' && info.page === 0)) return;
    table.one('draw', () => focusRow(dir === 'next' ? 0 : table.rows({page: 'current'}).count() - 1));
    table.page(dir).draw('page');
  }
  $('#review tbody').on('click', 'tr', function () { focusRow(table.row(this).index()); });
  document.addEventListener('keydown', e => {
    const typing = ['TEXTAREA', 'INPUT', 'SELECT'].includes(document.activeElement.tagName);
    if (e.key === 'Enter' && (e.ctrlKey || e.metaKey) && typing) { e.preventDefault(); act('save'); return; }
    if (e.key === 'Escape' && typing) { document.activeElement.blur(); return; }
    if (typing) return;
    const keys = {
      j: () => cursor + 1 >= table.rows({page: 'current'}).count() ? turnPage('next') : focusRow(cursor + 1),
      k: () => cursor <= 0 ? turnPage('previous') : focusRow(cursor - 1),
      x: () => cursor >= 0 && toggle(cursor),
      e: () => { const t = document.querySelector('#detail textarea'); if (t) { e.preventDefault(); t.focus(); } },
      a: () => act('approve'),
      r: () => act('reject'),
    };
    keys.ArrowDown = keys.j; keys.ArrowUp = keys.k;
    if (keys[e.key]) { e.preventDefault(); keys[e.key](); }
  });

  // Detail panel.
  let current = null;
  async function openDetail(row) {
    const q = new URLSearchParams({locale: row.locale, identity: row.identity_id});
    const r = await lx.api(base() + '/review/item?' + q);
    if (!r.ok) return;
    current = r.body;
    render(current);
  }

  function field(root, name) { return root.querySelector(`[data-f="${name}"]`); }

  function render(d) {
    const box = document.getElementById('detail');
    box.replaceChildren(document.getElementById('detail-tpl').content.cloneNode(true));
    const row = d.row;
    field(box, 'title').textContent = (row.unit_id || '#' + row.ordinal) + ' · ' + row.context;
    field(box, 'status').append(lx.badge(row.status), ' ', lx.badge(row.validation), ' ', lx.badge(row.change));
    field(box, 'rev').textContent = `rev ${row.source_revision_id} · v${row.version}`;
    field(box, 'source').textContent = row.source;
    if (d.previous) {
      field(box, 'previous-box').hidden = false;
      field(box, 'prev-rev').textContent = d.previous.source_revision_id;
      field(box, 'diff').append(lx.diff(d.previous.source, row.source));
      field(box, 'prev-tr').textContent = (d.previous.approved || []).join('\n‖ ') || '(none approved)';
    }
    const meta = d.meta || {};
    const notes = [];
    if (meta.comment) notes.push(['Disambiguation', meta.comment]);
    if (meta.extra_comment) notes.push(['Developer note', meta.extra_comment]);
    if (meta.locations && meta.locations.length) notes.push(['Location', meta.locations.map(l => (l.file || '') + ':' + (l.line || '')).join(', ')]);
    for (const [k, v] of notes) {
      const div = lx.el('div', 'text-body-secondary');
      div.append(lx.el('span', 'fw-semibold', k + ': '), document.createTextNode(v));
      field(box, 'meta').append(div);
    }
    // One editor per plural form, prefilled with the shown translation.
    const shown = d.translations.find(t => t.id === row.translation_revision_id);
    const forms = d.numerus ? d.plural_forms : ['Translation'];
    forms.forEach((name, i) => {
      if (forms.length > 1) field(box, 'editors').append(lx.el('div', 'text-body-secondary', name));
      const ta = lx.el('textarea', 'form-control form-control-sm mono mb-1');
      ta.rows = 2;
      ta.value = shown && shown.forms[i] != null ? shown.forms[i] : '';
      field(box, 'editors').append(ta);
    });
    const issues = shown ? shown.validation : [];
    if (!issues.length) field(box, 'issues').append(lx.el('li', 'text-body-secondary', shown ? 'No issues.' : 'No translation yet.'));
    for (const is of issues) {
      const li = lx.el('li');
      li.append(lx.badge(is.severity), ' ', lx.el('span', 'mono', is.rule), ' ', document.createTextNode(is.message));
      field(box, 'issues').append(li);
    }
    for (const t of d.translations) {
      const div = lx.el('div', 'border rounded p-1 mb-1' + (t.id === row.translation_revision_id ? ' border-primary' : ''));
      const head = lx.el('div', 'd-flex gap-1 align-items-center');
      head.append(lx.badge(t.status), lx.el('span', 'text-body-secondary', `${t.origin} · ${t.created_by} · #${t.id}`));
      if (t.status === 'candidate' && t.id !== row.translation_revision_id) {
        const b = lx.el('button', 'btn btn-link btn-sm p-0 ms-auto', 'approve this');
        b.onclick = () => decide('approve', t.id);
        head.append(b);
      }
      div.append(head, lx.el('div', 'mono pre', t.forms.join('\n‖ ')));
      if (t.provenance) {
        const pv = t.provenance;
        div.append(lx.el('div', 'text-body-secondary', `${pv.provider}/${pv.model} · prompt ${pv.prompt_version} · ${pv.input_tokens}+${pv.output_tokens} tokens · ${pv.latency_ms} ms`));
        if (pv.notes) div.append(lx.el('div', 'fst-italic', pv.notes));
      }
      field(box, 'candidates').append(div);
    }
    if (!d.translations.length) field(box, 'candidates').append(lx.el('div', 'text-body-secondary', d.job ? `Job #${d.job.id}: ${d.job.status}, attempt ${d.job.attempts}` + (d.job.last_error ? ` (${d.job.error_kind})` : '') : 'None.'));
    if (!d.examples.length) field(box, 'examples').append(lx.el('div', 'text-body-secondary', 'None.'));
    for (const ex of d.examples) {
      const div = lx.el('div', 'border-start ps-2 mb-1');
      div.append(lx.el('div', 'mono pre', ex.source), lx.el('div', 'mono pre text-success-emphasis', ex.forms.join(' ‖ ')),
        lx.el('div', 'text-body-secondary', `${ex.method} ${ex.score.toFixed(3)} · ${ex.context}` + (ex.still_approved ? '' : ' · no longer approved')));
      field(box, 'examples').append(div);
    }
    box.querySelector('[data-act="revoke"]').hidden = row.status !== 'approved';
    box.querySelectorAll('[data-act]').forEach(b => b.onclick = () => act(b.dataset.act));
  }

  function message(textValue, ok) {
    const m = document.querySelector('#detail [data-f="msg"]');
    if (m) { m.className = 'small ' + (ok ? 'text-success' : 'text-danger'); m.textContent = textValue; }
  }

  async function act(what) {
    if (!current) return;
    if (what === 'save') return save();
    const id = current.row.translation_revision_id;
    if (!id) return message('Nothing to ' + what + ' yet.', false);
    return decide(what, id);
  }

  async function save() {
    const row = current.row;
    const forms = [...document.querySelectorAll('#detail textarea')].map(t => t.value);
    const r = await lx.api(`/api/projects/${encodeURIComponent(ctx.project.slug)}/review/edit`, {method: 'POST', body: JSON.stringify({
      release_id: await releaseId(), locale: row.locale, identity_id: row.identity_id, source_revision_id: row.source_revision_id, version: row.version, forms,
    })});
    await afterChange(r, 'Saved as candidate.');
  }

  async function decide(decision, trId) {
    const row = current.row;
    const r = await lx.api(`/api/projects/${encodeURIComponent(ctx.project.slug)}/review/decide`, {method: 'POST', body: JSON.stringify({decision, items: [{
      release_id: await releaseId(), locale: row.locale, identity_id: row.identity_id, source_revision_id: row.source_revision_id,
      translation_revision_id: trId, version: row.version,
    }]})});
    const res = r.ok ? r.body.results[0] : {ok: false, reason: r.body.error};
    await afterChange({ok: res.ok, body: res}, decision === 'approve' ? 'Approved.' : decision === 'reject' ? 'Rejected.' : 'Approval revoked.');
  }

  async function afterChange(r, okText) {
    if (!r.ok || r.body.ok === false) {
      const reason = (r.body.reason || r.body.error || 'failed').replaceAll('_', ' ');
      message(reason === 'stale version' ? 'Someone changed this row since you opened it. Reloaded; check it again.' : 'Not saved: ' + reason, false);
      table.ajax.reload(null, false);
      return;
    }
    table.ajax.reload(null, false);
    await openDetail(current.row);
    message(okText, true);
  }
})();
