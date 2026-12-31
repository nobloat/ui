{
  const shown = s => [...document.querySelectorAll(s)].filter(el => el.getClientRects().length);
  const rowSel = 'main :is(tbody > tr, .row-list > li)';
  const rows = () => shown(rowSel).filter(r => r.matches('[data-href]') || r.querySelector('a[href], [data-key], [data-row-key]'));
  let picked = '';
  const go = a => { if (!a?.href) return false; location = a.href; };
  const mark = r => { document.querySelectorAll('main .sel').forEach(x => x.classList.remove('sel')); r.classList.add('sel'); picked = r.id; if (r.id) history.replaceState(history.state, '', '#' + r.id); };
  try { const r = location.hash && document.getElementById(decodeURIComponent(location.hash.slice(1))); if (r?.matches('tr, .row-list > li')) { r.classList.add('sel'); r.scrollIntoView({block: 'center'}); } } catch {}
  const main = nb.$('main');
  const rowKeys = () => {
    if (picked && !nb.$('.sel', main)) document.getElementById(picked)?.classList.add('sel');
    for (const el of main.querySelectorAll(':is(tbody > tr, .row-list > li) :is([data-key], [data-row-key])')) {
      const on = el.closest('tr, li').classList.contains('sel');
      if (on && !el.dataset.key) el.dataset.key = el.dataset.rowKey;
      if (!on && el.dataset.key) { el.dataset.rowKey = el.dataset.key; delete el.dataset.key; }
    }
  };
  if (main) { rowKeys(); new MutationObserver(rowKeys).observe(main, {subtree: true, childList: true, attributes: true, attributeFilter: ['class', 'data-key']}); }
  const turn = i => {
    const own = nb.$('main .sel')?.closest('table')?.previousElementSibling, nav = own?.matches('.table-pages') ? own : shown('main .table-pages')[0];
    if (!nav) return false;
    nav.querySelectorAll('button')[i].click();
  };
  const help = document.getElementById('nb-help');
  const own = () => {
    const dl = help.querySelector('.key-help');
    dl.querySelectorAll('[data-own]').forEach(r => r.remove());
    const seen = new Set([...dl.querySelectorAll('kbd:only-child')].map(k => k.textContent));
    document.querySelectorAll('main [data-key], .menu[popover] [data-key], .dialog:not(#nb-help) [data-key]').forEach(el => {
      const k = el.dataset.key; if (seen.has(k)) return; seen.add(k);
      const c = el.cloneNode(true); c.querySelectorAll('kbd').forEach(x => x.remove());
      const label = (el.getAttribute('aria-label') || el.labels?.[0]?.textContent || c.textContent).replace(/\s*\(.\)$/, '').trim();
      const row = document.createElement('div'); row.dataset.own = '';
      if (!el.closest('.menu[popover]')) row.dataset.needs = `[data-key="${CSS.escape(k)}"]`;
      row.innerHTML = '<dt><kbd class="kbd"></kbd></dt><dd></dd>'; row.querySelector('kbd').textContent = k; row.querySelector('dd').textContent = label;
      dl.append(row);
    });
  };
  const needs = () => { own(); help.querySelectorAll('[data-needs]').forEach(r => { r.hidden = !shown(r.dataset.needs).length; }); };
  help?.addEventListener('command', needs);
  let g = false;
  if (document.querySelector('.app-header, body[data-keys]')) document.addEventListener('keydown', async e => {
    if (e.defaultPrevented || document.querySelector('dialog[open], :popover-open')) return;
    const k = (e.ctrlKey || e.metaKey ? 'C-' : '') + (e.altKey ? 'A-' + e.code.replace(/^Key/, '').toLowerCase() : e.key);
    if (e.target.closest('input, select, textarea, [contenteditable]')) {
      if (k === 'Escape') { e.preventDefault(); e.target.blur(); }
      else if (/^[AC]-/.test(k) && window.pageKeys?.[k]) { e.preventDefault(); window.pageKeys[k](e); }
      return;
    }
    if (k === 'C-,') { const a = document.querySelector('#nb-user a[href]'); if (a) { e.preventDefault(); go(a); } return; }
    if (k === 'Enter' && e.target.closest('a[href], button, summary')) return;
    if (window.pageKeys?.[k]) { e.preventDefault(); if (await window.pageKeys[k](e) !== false) return; }
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (g) { g = false; if (go(document.querySelector(`a[data-g="${CSS.escape(e.key)}"]`)) !== false) e.preventDefault(); return; }
    const sel = `[data-key="${CSS.escape(e.key)}"]`, el = shown(sel)[0] || document.querySelector(`.menu[popover] ${sel}`);
    if (el) { e.preventDefault(); if (!e.repeat) el.matches('input, select, textarea') ? el.focus() : el.click(); return; }
    const r = rows(), i = r.findIndex(x => x.classList.contains('sel'));
    const tabs = shown('main .tab-bar a'), cur = tabs.findIndex(a => a.hasAttribute('aria-current'));
    const step = d => { const n = r[Math.max(0, Math.min(i + d, r.length - 1))]; if (!n) return false; mark(n); n.scrollIntoView({block: 'nearest'}); };
    const act = {
      g: () => { g = true; },
      '?': () => { if (!help) return false; needs(); help.showModal(); },
      '/': () => { const q = shown('main input[type=search]')[0]; if (!q) return false; q.focus(); },
      j: () => step(1), k: () => step(-1),
      Enter: () => { const href = r[i] && (r[i].dataset.href || nb.$('a[href]', r[i])?.href); if (!href) return false; location = href; },
      h: () => go(tabs[cur - 1]), l: () => go(tabs[cur + 1]),
      p: () => go(shown('main .page-nav a[rel=prev]')[0]) === false ? turn(0) : undefined, n: () => go(shown('main .page-nav a[rel=next]')[0]) === false ? turn(1) : undefined,
      s: () => { const th = 'th :is(a, button)', el = nb.$(th, nb.$('main .sel')?.closest('table') ?? document.head) || shown('main ' + th)[0]; if (!el) return false; el.focus(); },
      Escape: () => go(shown('main .breadcrumbs a').pop()),
    }[e.key] || (/^[1-9]$/.test(e.key) && (() => go(shown('main .filter-chip')[e.key - 1])));
    if (act && act() !== false) e.preventDefault();
  });
  document.addEventListener('click', e => {
    const r = e.target.closest('main :is(tr, .row-list > li)[data-href]');
    if (r && !e.target.closest('a, button, input, select, textarea, label, summary')) location = r.dataset.href;
  });
}
