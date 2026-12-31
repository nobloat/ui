for (const cal of document.querySelectorAll('.week[data-edit]')) {
  const snap = +cal.dataset.snap || 15, loaded = Date.now();
  const pad = n => String(n).padStart(2, '0'), hhmm = m => pad(Math.floor(m / 60)) + ':' + pad(m % 60);
  const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
  const minOf = (day, y) => { const r = day.getBoundingClientRect(); return clamp(Math.round((y - r.top) / r.height * 1440 / snap) * snap, 0, 1440); };
  const top = el => Math.round(parseFloat(el.style.top) / 100 * 1440), len = el => Math.round(parseFloat(el.style.height) / 100 * 1440);
  const place = (el, start, l) => { el.style.top = start / 14.4 + '%'; el.style.height = Math.max(l, snap) / 14.4 + '%'; };
  const fire = (type, detail) => cal.dispatchEvent(new CustomEvent('cal:' + type, {detail, cancelable: true, bubbles: true}));
  const span = (date, s, l) => ({date, start: hhmm(s), end: hhmm(Math.min(s + l, 1440))});
  let sel = cal.querySelector('.ev.sel');
  const select = ev => { cal.querySelectorAll('.ev.sel').forEach(e => e.classList.remove('sel')); sel = ev; ev?.classList.add('sel'); ev?.scrollIntoView({block: 'nearest'}); };
  const all = () => [...cal.querySelectorAll('.ev:not(.draw, .cont)')].sort((a, b) => a.closest('.day').dataset.date.localeCompare(b.closest('.day').dataset.date) || top(a) - top(b));
  const open = ev => { if (fire('open', {id: ev.dataset.id, el: ev})) location = ev.href; };
  const draft = (day, s, l) => {
    cal.querySelectorAll('.ev.draw').forEach(b => b.remove());
    const b = document.createElement('div');
    b.className = 'ev draw'; day.append(b); place(b, s, l);
    b.textContent = hhmm(s) + '–' + hhmm(Math.min(s + l, 1440));
  };
  const create = (day, s, l) => { draft(day, s, l); fire('create', span(day.dataset.date, s, l)); };
  const days = () => [...cal.querySelectorAll('.day')], W = 7 * 1440;
  const segs = ev => [...cal.querySelectorAll('.ev.cont')].filter(c => c.dataset.id === ev.dataset.id);
  const head = ev => ev.classList.contains('cont') ? [...cal.querySelectorAll('.ev:not(.cont)')].find(p => p.dataset.id === ev.dataset.id) : ev;
  const at = (day, y) => days().indexOf(day) * 1440 + minOf(day, y);
  const startOf = ev => days().indexOf(ev.closest('.day')) * 1440 + top(ev);
  const lenOf = ev => len(ev) + segs(ev).reduce((n, c) => n + len(c), 0);
  const paint = (ev, a, l) => {
    const ds = days(), from = Math.floor(a / 1440), to = Math.floor((a + l - 1) / 1440);
    if (a < 0 || a + l > W || ds.slice(from, to + 1).some(d => d.hasAttribute('data-closed'))) return false;
    segs(ev).forEach(c => c.remove()); ev.querySelector('.grip')?.remove();
    ds[from].append(ev); place(ev, a % 1440, Math.min(l, 1440 - a % 1440));
    let last = ev;
    for (let d = from + 1; d <= to; d++) {
      last = ev.cloneNode(true); last.classList.add('cont'); last.classList.remove('sel');
      ds[d].append(last); place(last, 0, Math.min(a + l - d * 1440, 1440));
    }
    const g = document.createElement('span'); g.className = 'grip'; g.setAttribute('aria-hidden', 'true'); last.append(g);
    return true;
  };
  const change = (ev, a, l) => {
    const ds = days(), e = a + l, ed = Math.min(Math.floor((e - 1) / 1440), 6);
    fire('change', {id: ev.dataset.id, el: ev, date: ds[Math.floor(a / 1440)].dataset.date, start: hhmm(a % 1440), end: hhmm(e - ed * 1440), endDate: ds[ed].dataset.date});
  };

  let drag = null;
  cal.addEventListener('pointerdown', e => {
    const day = e.target.closest('.day'), hit = e.target.closest('.ev:not(.draw)'), ev = hit && head(hit);
    if (e.button || !day || e.pointerType === 'touch') return;
    if (hit) {
      if (!ev || ev.hasAttribute('data-ro')) return;
      e.preventDefault();
      const a = startOf(ev);
      drag = {mode: e.target.classList.contains('grip') ? 'resize' : 'move', ev, day, x: e.clientX, y: e.clientY, offset: at(day, e.clientY) - a, start: a, len: lenOf(ev)};
    } else if (!day.hasAttribute('data-closed')) {
      e.preventDefault();
      drag = {mode: 'draw', day, x: e.clientX, y: e.clientY, from: minOf(day, e.clientY)};
    }
  });
  addEventListener('pointermove', e => {
    if (!drag || (!drag.moved && Math.hypot(e.clientX - drag.x, e.clientY - drag.y) < 5)) return;
    drag.moved = true;
    if (drag.mode === 'draw') {
      const m = minOf(drag.day, e.clientY);
      drag.start = Math.min(m, drag.from); drag.len = Math.max(Math.abs(m - drag.from), snap);
      draft(drag.day, drag.start, drag.len);
    } else {
      const day = document.elementFromPoint(e.clientX, e.clientY)?.closest('.day');
      if (day && cal.contains(day)) drag.day = day;
      const p = at(drag.day, e.clientY);
      const a = drag.mode === 'move' ? clamp(p - drag.offset, 0, W - drag.len) : drag.start, l = drag.mode === 'move' ? drag.len : Math.max(p - drag.start, snap);
      if (paint(drag.ev, a, l)) { drag.start = a; drag.len = l; }
    }
  });
  addEventListener('pointerup', () => {
    const d = drag; drag = null;
    if (!d) return;
    if (d.mode === 'draw') d.moved ? create(d.day, d.start, d.len) : create(d.day, Math.floor(d.from / 60) * 60, 60);
    else if (!d.moved) { select(d.ev); open(d.ev); }
    else change(d.ev, d.start, d.len);
  });
  cal.addEventListener('click', e => { if (e.target.closest('.ev:not([data-ro])')) e.preventDefault(); });

  const nav = dir => { const l = all(), i = l.indexOf(sel); if (l.length) select(l[i < 0 ? (dir > 0 ? 0 : l.length - 1) : clamp(i + dir, 0, l.length - 1)]); };
  const nudge = (ds, dl) => {
    if (!sel || sel.hasAttribute('data-ro')) return;
    const l = clamp(lenOf(sel) + dl, snap, W - startOf(sel)), a = clamp(startOf(sel) + ds, 0, W - l);
    if (paint(sel, a, l)) change(sel, a, l);
  };
  const grid = () => cal.getClientRects().length > 0;
  const when = f => e => grid() ? f(e) : false;
  window.pageKeys = Object.assign(window.pageKeys || {}, Object.fromEntries(Object.entries({
    j: () => nav(1), k: () => nav(-1),
    J: () => nudge(snap, 0), K: () => nudge(-snap, 0), 'A-j': () => nudge(0, snap), 'A-k': () => nudge(0, -snap),
    Enter: () => sel ? open(sel) : false,
    Delete: () => sel && !sel.hasAttribute('data-ro') ? fire('delete', {id: sel.dataset.id, el: sel}) : false,
    Backspace: () => sel && !sel.hasAttribute('data-ro') ? fire('delete', {id: sel.dataset.id, el: sel}) : false,
    c: () => {
      const today = cal.querySelector('.hd.today'), day = cal.querySelector(today ? `.day[data-date="${today.dataset.date}"]` : '.day:not([data-closed])');
      if (!day || day.hasAttribute('data-closed')) return false;
      const m = Math.min(+cal.dataset.now + Math.floor((Date.now() - loaded) / 60000), 1439);
      create(day, today ? Math.min(Math.floor(m / snap) * snap, 1380) : 540, 60);
      cal.querySelector('.ev.draw')?.scrollIntoView({block: 'center'});
    },
    Escape: () => { const d = cal.querySelector('.ev.draw'); if (d) d.remove(); else if (sel) select(null); else return false; },
  }).map(([k, f]) => [k, when(f)])));
  if (sel) sel.scrollIntoView({block: 'center'});
}
