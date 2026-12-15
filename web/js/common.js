// Shared helpers. Every string from the server is inserted as text.
const lx = {
  params() { return new URLSearchParams(location.search); },

  setParams(obj) {
    const p = lx.params();
    for (const [k, v] of Object.entries(obj)) {
      if (v === '' || v == null) p.delete(k); else p.set(k, v);
    }
    history.replaceState(null, '', location.pathname + (p.toString() ? '?' + p : ''));
  },

  api(path, opts = {}) {
    const headers = {'Content-Type': 'application/json'};
    const reviewer = localStorage.getItem('reviewer');
    if (reviewer) headers['X-Reviewer'] = reviewer;
    return fetch(path, {...opts, headers}).then(async r => {
      const body = await r.json().catch(() => ({}));
      return {ok: r.ok, status: r.status, body};
    });
  },

  el(tag, cls, text) {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text != null) e.textContent = text;
    return e;
  },

  badge(value, kind) {
    const colors = {
      approved: 'success', candidate: 'primary', stale: 'warning', missing: 'secondary', rejected: 'danger',
      ok: 'success', warning: 'warning', review: 'info', error: 'danger', none: 'light',
      added: 'info', modified: 'warning', unchanged: 'light',
    };
    const b = lx.el('span', 'badge text-bg-' + (colors[value] || 'light'), value);
    if (kind) b.dataset.kind = kind;
    return b;
  },

  // fillSelect replaces options; values and labels are set as text.
  fillSelect(sel, items, current) {
    sel.replaceChildren(...items.map(it => {
      const o = document.createElement('option');
      o.value = it.value; o.textContent = it.label ?? it.value;
      if (String(it.value) === String(current)) o.selected = true;
      return o;
    }));
  },

  // Project and release pickers shared by both pages.
  async pickers(onChange) {
    const projSel = document.getElementById('f-project');
    const relSel = document.getElementById('f-release');
    const locSel = document.getElementById('f-locale');
    const p = lx.params();
    const projects = (await lx.api('/api/projects')).body || [];
    if (!projects.length) return null;
    const proj = projects.find(x => x.slug === p.get('project')) || projects[0];
    lx.fillSelect(projSel, projects.map(x => ({value: x.slug, label: x.name})), proj.slug);
    const releases = (await lx.api(`/api/projects/${encodeURIComponent(proj.slug)}/releases`)).body || [];
    const rel = releases.find(x => x.name === p.get('release')) || releases[releases.length - 1];
    lx.fillSelect(relSel, releases.map(x => ({value: x.name})), rel && rel.name);
    if (locSel) {
      // An empty locale means every locale of the release.
      const locs = proj.locales;
      const want = p.get('locale');
      const loc = want === '' || locs.includes(want) ? want : (locs[0] || '');
      lx.fillSelect(locSel, [{value: '', label: 'all'}, ...locs.map(x => ({value: x}))], loc);
    }
    const state = () => ({project: projSel.value, release: relSel.value, locale: locSel ? locSel.value : ''});
    projSel.onchange = () => { lx.setParams({project: projSel.value, release: '', locale: ''}); location.reload(); };
    relSel.onchange = () => { lx.setParams({release: relSel.value}); onChange(state()); };
    if (locSel) locSel.onchange = () => {
      const q = lx.params();
      q.set('locale', locSel.value);
      history.replaceState(null, '', location.pathname + '?' + q);
      onChange(state());
    };
    const st = state();
    lx.setParams({project: st.project, release: st.release});
    if (locSel) {
      const q = lx.params();
      q.set('locale', st.locale);
      history.replaceState(null, '', location.pathname + '?' + q);
    }
    return {...st, project: proj, releases};
  },

  ago(iso) {
    const s = (Date.now() - new Date(iso).getTime()) / 1000;
    if (s < 60) return Math.round(s) + 's ago';
    if (s < 3600) return Math.round(s / 60) + 'm ago';
    if (s < 86400) return Math.round(s / 3600) + 'h ago';
    return new Date(iso).toISOString().slice(0, 10);
  },

  // Word-level diff of two strings as DOM nodes.
  diff(a, b) {
    const A = a.split(/(\s+)/), B = b.split(/(\s+)/);
    const n = A.length, m = B.length;
    const dp = Array.from({length: n + 1}, () => new Int32Array(m + 1));
    for (let i = n - 1; i >= 0; i--) for (let j = m - 1; j >= 0; j--)
      dp[i][j] = A[i] === B[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1]);
    const out = document.createDocumentFragment();
    let i = 0, j = 0;
    while (i < n || j < m) {
      if (i < n && j < m && A[i] === B[j]) { out.append(document.createTextNode(A[i])); i++; j++; }
      else if (j < m && (i >= n || dp[i][j + 1] >= dp[i + 1][j])) { out.append(lx.el('ins', '', B[j])); j++; }
      else { out.append(lx.el('del', '', A[i])); i++; }
    }
    return out;
  },
};
