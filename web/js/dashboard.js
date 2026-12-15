// Release dashboard. Every number comes from the stats endpoint, which
// reads the registry.
(async function () {
  const ctx = await lx.pickers(load);
  if (!ctx) {
    document.getElementById('tiles').append(lx.el('div', 'text-body-secondary', 'No projects yet.'));
    return;
  }
  load({project: ctx.project.slug, release: ctx.release});
  setInterval(() => load({project: ctx.project.slug, release: document.getElementById('f-release').value}), 15000);

  async function load(state) {
    const proj = state.project || ctx.project.slug;
    const base = `/api/projects/${encodeURIComponent(proj)}/releases/${encodeURIComponent(state.release)}`;
    const r = await lx.api(base + '/stats');
    if (!r.ok) return;
    const s = r.body;
    document.getElementById('nav-review').href = '/review?' + new URLSearchParams({project: proj, release: s.release});
    document.getElementById('updated').textContent = 'updated ' + new Date().toLocaleTimeString();

    const totalPairs = s.locales.reduce((a, l) => a + l.strings, 0);
    const approved = s.locales.reduce((a, l) => a + l.approved, 0);
    const reused = s.locales.reduce((a, l) => a + l.reused, 0);
    const pending = s.locales.reduce((a, l) => a + l.candidates, 0);
    const errors = s.locales.reduce((a, l) => a + l.validation_errors, 0);
    const pct = (a, b) => b ? (100 * a / b).toFixed(1) + '%' : '–';
    const tiles = [
      ['Source strings', s.strings, `${s.locales.length} locales`],
      ['Translation completion', pct(approved, totalPairs), `${approved} of ${totalPairs} approved`],
      ['Reused from earlier releases', pct(reused, totalPairs), `${reused} approved translations carried over`],
      ['Pending review', pending, 'candidates awaiting a decision'],
      ['Validation errors', errors, 'on shown translations'],
      ['Queue', s.queue.pending + s.queue.leased, `${s.queue.pending} pending · ${s.queue.leased} leased · oldest ${Math.round(s.queue.oldest_pending_seconds)}s`],
      ['Worker failures', s.queue.failed, `${s.queue.superseded} superseded · ${s.queue.cancelled} cancelled`],
      ['Model requests', s.llm.requests, Object.keys(s.llm.by_model).length
        ? Object.entries(s.llm.by_model).map(([m, n]) => `${m}: ${n}`).join(' · ') + ` · ${s.llm.input_tokens} in / ${s.llm.output_tokens} out tokens`
        : 'none yet'],
    ];
    document.getElementById('tiles').replaceChildren(...tiles.map(([label, value, sub]) => {
      const col = lx.el('div', 'col-6 col-md-3 col-xxl');
      const card = lx.el('div', 'card h-100');
      const body = lx.el('div', 'card-body py-2');
      body.append(lx.el('div', 'small text-body-secondary', label), lx.el('div', 'fs-4 fw-semibold', String(value)), lx.el('div', 'small text-body-secondary', sub));
      card.append(body); col.append(card);
      return col;
    }));

    const tbody = document.querySelector('#locales tbody');
    tbody.replaceChildren(...s.locales.map(l => {
      const tr = document.createElement('tr');
      const link = (status, n) => {
        if (!n) return lx.el('span', 'text-body-secondary', '0');
        const a = lx.el('a', '', String(n));
        a.href = '/review?' + new URLSearchParams({project: proj, release: s.release, locale: l.locale, ...status});
        return a;
      };
      const cells = [
        lx.el('span', 'mono', l.locale), String(l.strings), null,
        link({status: 'candidate'}, l.candidates), link({status: 'stale'}, l.stale), link({status: 'missing'}, l.missing),
        link({validation: 'error'}, l.validation_errors), String(l.reused), null,
      ];
      cells.forEach((c, i) => {
        const td = lx.el('td', [1, 3, 4, 5, 6, 7].includes(i) ? 'text-end' : '');
        if (i === 2) {
          const prog = lx.el('div', 'progress');
          prog.style.height = '0.9rem';
          const bar = lx.el('div', 'progress-bar bg-success', pct(l.approved, l.strings));
          bar.style.width = (l.strings ? 100 * l.approved / l.strings : 0) + '%';
          prog.append(bar); td.append(prog);
        } else if (i === 8) {
          td.append(l.export_ready ? lx.badge('ready') : lx.badge('blocked'));
          td.firstChild.className = 'badge text-bg-' + (l.export_ready ? 'success' : 'secondary');
          const a = lx.el('a', 'ms-2 small', l.export_ready ? 'export' : 'report');
          a.href = base + (l.export_ready ? '/export?' : '/validation?') + new URLSearchParams({resource: s.imports[0] ? s.imports[0].resource : '', locale: l.locale});
          td.append(a);
        } else td.append(c);
        tr.append(td);
      });
      return tr;
    }));

    const dl = (id, obj) => document.getElementById(id).replaceChildren(...Object.entries(obj).flatMap(([k, v]) =>
      [lx.el('dt', 'col-7 fw-normal', k.replaceAll('_', ' ')), lx.el('dd', 'col-5 text-end mb-0', String(v))]));
    dl('changes', s.changes);
    dl('attempts', Object.keys(s.queue.attempt_outcomes).length ? s.queue.attempt_outcomes : {none: 0});
    document.getElementById('imports').replaceChildren(...s.imports.slice(0, 12).map(i =>
      lx.el('li', '', `${i.role} ${i.locale} · ${(i.size / 1024).toFixed(0)} KB · ${Math.round(i.duration_ms)} ms`)));
  }
})();
