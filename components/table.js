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
