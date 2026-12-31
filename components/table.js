{
  const sizes = [10, 25, 50, 100], pagers = new Set();
  let size = 10;
  try { const n = +localStorage.getItem('table-rows'); if (sizes.includes(n)) size = n; } catch {}
  nb.each('table[data-pages]', table => {
    const options = sizes.map(n => `<option>${n}</option>`).join('');
    const nav = nb.html(`<nav class="table-pages" data-ui aria-label="Table pages"><output></output><label>Rows per page<span class="select"><select class="input">${options}</select></span></label><button type="button" class="button"><i class="icon-arrow-left" aria-hidden="true"></i><span>Previous</span></button><button type="button" class="button"><i class="icon-arrow-right" aria-hidden="true"></i><span>Next</span></button></nav>`);
    const count = nb.$('output', nav), pick = nb.$('select', nav), steps = nav.querySelectorAll('button'), home = table.parentElement;
    let page = 0;
    const draw = () => {
      if (!table.isConnected) { nav.remove(); watch.disconnect(); pagers.delete(draw); return; }
      const rows = table.tBodies[0]?.rows ?? [], paged = rows.length > sizes[0], last = paged ? Math.ceil(rows.length / size) - 1 : 0;
      page = Math.max(0, Math.min(page, last));
      const from = page * size, to = paged ? Math.min(from + size, rows.length) : rows.length;
      [...rows].forEach((r, i) => { const hide = i < from || i >= to; if (r.hidden !== hide) r.hidden = hide; });
      if (!paged) return nav.remove();
      const text = `${from + 1}–${to} of ${rows.length}`;
      if (count.textContent !== text) count.textContent = text;
      pick.value = size;
      steps[0].setAttribute('aria-disabled', page === 0);
      steps[1].setAttribute('aria-disabled', page === last);
      if (table.previousElementSibling !== nav) table.before(nav);
    };
    const first = () => { page = 0; draw(); };
    steps.forEach((b, i) => b.addEventListener('click', () => { if (b.getAttribute('aria-disabled') !== 'true') { page += i ? 1 : -1; draw(); } }));
    pick.addEventListener('change', () => { size = +pick.value; try { localStorage.setItem('table-rows', size); } catch {} pagers.forEach(d => d.first()); });
    table.addEventListener('table:first', first);
    draw.first = first;
    pagers.add(draw);
    const watch = new MutationObserver(ms => { if (ms.some(m => !m.target.closest?.('.table-pages'))) draw(); });
    watch.observe(home, {childList: true, subtree: true, attributes: true, attributeFilter: ['hidden']});
    draw();
  });
}
{
  const words = new Intl.Collator(undefined, {numeric: true, sensitivity: 'base'}), kept = new WeakMap();
  const heads = t => [...t.tHead?.rows[0]?.cells ?? []];
  const value = cell => {
    const text = cell?.textContent.trim() ?? '', at = cell?.querySelector('time[datetime]')?.dateTime.match(/^(.+T\d\d:\d\d:\d\d)(?:\.(\d{1,9}))?(Z|[+-]\d\d:\d\d)$/);
    if (at) return {time: BigInt(Date.parse(at[1] + at[3])) * 1000000n + BigInt((at[2] ?? '').padEnd(9, '0'))};
    if (/^[—–-]?$/.test(text)) return {};
    const n = text.match(/^([+-]?\d+(\.\d+)?)(?: \/ .*|( [^\d\s]+))?$/);
    return {text, num: n && (n[2] ? Number(n[1]) : BigInt(n[1])), unit: n?.[3]};
  };
  nb.each('table:has(th > .sort)', table => {
    const home = table.parentElement, names = heads(table).map(th => th.textContent).join('|'), states = kept.get(home) ?? new Map();
    kept.set(home, states);
    const sort = () => {
      const {column, way} = states.get(names) ?? {};
      if (!way) return;
      heads(table).forEach((th, i) => {
        const to = i !== column ? null : way > 0 ? 'ascending' : 'descending';
        if (th.getAttribute('aria-sort') !== to) to ? th.setAttribute('aria-sort', to) : th.removeAttribute('aria-sort');
      });
      const body = table.tBodies[0], rows = [...body?.rows ?? []].map(row => ({row, ...value(row.cells[column])}));
      const full = rows.filter(r => r.time != null || r.text), by = full.some(r => r.time != null) ? 'time' : full.every(r => r.num != null && r.unit === full[0].unit) ? 'num' : 'text';
      const compare = (a, b) => a[by] == null || b[by] == null ? (a[by] == null) - (b[by] == null) : way * (by === 'text' ? words.compare(a.text, b.text) : a[by] < b[by] ? -1 : +(a[by] > b[by]));
      const sorted = rows.toSorted(compare);
      if (sorted.some((r, i) => r !== rows[i])) body.append(...sorted.map(r => r.row));
    };
    const watch = () => new MutationObserver(sort).observe(table, {subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ['datetime', 'aria-sort']});
    if (states.has(names)) { sort(); watch(); }
    table.addEventListener('click', e => {
      const th = e.target.closest('th > .sort')?.parentElement;
      if (!th) return;
      const old = states.get(names), fresh = !old;
      states.set(names, {column: th.cellIndex, way: old?.column === th.cellIndex ? -old.way : 1});
      sort();
      if (fresh) watch();
      table.dispatchEvent(new Event('table:first'));
    });
  });
}
