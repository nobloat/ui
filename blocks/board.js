for (const board of document.querySelectorAll('.col-track[data-edit]')) {
  const cols = () => [...board.querySelectorAll(':scope > .column')];
  const cardsOf = col => [...col.querySelectorAll(':scope > div > [data-id]')];
  const all = () => cols().flatMap(cardsOf);
  const recount = col => { const n = col.querySelector('.count'); if (n) n.textContent = cardsOf(col).length; };
  const put = (card, col, index) => {
    const from = card.closest('.column'), rest = cardsOf(col).filter(c => c !== card);
    col.querySelector(':scope > div').insertBefore(card, rest[index] || null);
    recount(from); recount(col);
    return from;
  };
  const fire = (card, from, fromIndex) => {
    const col = card.closest('.column'), index = cardsOf(col).indexOf(card);
    if (col === from && index === fromIndex) return;
    board.dispatchEvent(new CustomEvent('board:move', {detail: {id: card.dataset.id, from: from.id, to: col.id, index, el: card}, cancelable: true, bubbles: true}));
  };
  let sel = board.querySelector('[data-id].sel');
  const select = card => { board.querySelectorAll('[data-id].sel').forEach(c => c.classList.remove('sel')); sel = card; card?.classList.add('sel'); card?.scrollIntoView({block: 'nearest', inline: 'nearest'}); };
  const name = card => (card.querySelector('a')?.textContent || card.dataset.id).trim();

  all().forEach(c => { if (!c.hasAttribute('data-ro')) c.draggable = true; });
  const line = Object.assign(document.createElement('div'), {className: 'dropline'});
  let drag = null, hold = null, lift = null;
  const start = card => { const from = card.closest('.column'); drag = {card, from, index: cardsOf(from).indexOf(card)}; card.classList.add('drag'); board.classList.add('dragging'); };
  const place = (x, y) => {
    const col = document.elementFromPoint(x, y)?.closest('.column');
    cols().forEach(c => c.classList.toggle('over', c === col));
    if (!col || !board.contains(col)) { line.remove(); return null; }
    const after = cardsOf(col).filter(c => c !== drag.card).find(c => { const r = c.getBoundingClientRect(); return y < r.top + r.height / 2; });
    col.querySelector(':scope > div').insertBefore(line, after || null);
    return col;
  };
  const end = drop => {
    const d = drag; drag = null;
    if (!d) return;
    d.card.classList.remove('drag'); board.classList.remove('dragging');
    cols().forEach(c => c.classList.remove('over'));
    if (drop && line.parentNode) {
      line.replaceWith(d.card);
      const to = d.card.closest('.column');
      recount(d.from); recount(to); select(d.card);
      fire(d.card, d.from, d.index);
    }
    line.remove();
  };
  board.addEventListener('dragstart', e => {
    const card = e.target.closest('[data-id]');
    if (!card || card.hasAttribute('data-ro') || e.target.closest('input, button, select, textarea')) { e.preventDefault(); return; }
    const r = card.getBoundingClientRect();
    e.dataTransfer.effectAllowed = 'move';
    e.dataTransfer.setData('text/plain', card.dataset.id);
    e.dataTransfer.setDragImage(card, e.clientX - r.left, e.clientY - r.top);
    setTimeout(() => start(card));
  });
  board.addEventListener('dragover', e => { if (drag && place(e.clientX, e.clientY)) { e.preventDefault(); e.dataTransfer.dropEffect = 'move'; } });
  board.addEventListener('drop', e => { if (drag) { e.preventDefault(); end(true); } });
  document.addEventListener('dragend', () => end(false));

  board.addEventListener('pointerdown', e => {
    const card = e.target.closest('[data-id]');
    if (e.pointerType !== 'touch' || !card || card.hasAttribute('data-ro') || e.target.closest('a, button, input, select, textarea')) return;
    const x = e.clientX, y = e.clientY;
    hold = setTimeout(() => {
      hold = null; start(card);
      lift = card.cloneNode(true); lift.classList.remove('drag', 'sel'); lift.classList.add('lift'); lift.style.width = card.offsetWidth + 'px';
      lift.style.left = x - 20 + 'px'; lift.style.top = y - 20 + 'px';
      document.body.append(lift); navigator.vibrate?.(20);
    }, 350);
  });
  addEventListener('touchmove', e => { if (lift) e.preventDefault(); }, {passive: false});
  addEventListener('pointermove', e => {
    if (hold && e.pointerType === 'touch') { clearTimeout(hold); hold = null; }
    if (!lift) return;
    lift.style.left = e.clientX - 20 + 'px'; lift.style.top = e.clientY - 20 + 'px';
    place(e.clientX, e.clientY);
  });
  const up = drop => { clearTimeout(hold); hold = null; if (!lift) return; lift.remove(); lift = null; end(drop); };
  addEventListener('pointerup', () => up(true));
  addEventListener('pointercancel', () => up(false));

  const nav = dir => { const l = all(), i = l.indexOf(sel); if (l.length) select(l[i < 0 ? (dir > 0 ? 0 : l.length - 1) : Math.min(l.length - 1, Math.max(0, i + dir))]); };
  const mine = () => sel && !sel.hasAttribute('data-ro');
  const shift = (dcol, drow) => {
    if (!mine()) return false;
    const from = sel.closest('.column'), l = cols(), i = l.indexOf(from) + dcol, index = cardsOf(from).indexOf(sel);
    if (i < 0 || i >= l.length) return;
    const to = l[i], n = cardsOf(to).length - (to === from ? 1 : 0), at = Math.min(Math.max(0, index + drow), n);
    if (to === from && at === index) return;
    put(sel, to, at); sel.scrollIntoView({block: 'nearest', inline: 'nearest'});
    fire(sel, from, index);
    nb.toast?.(name(sel) + ' → ' + to.querySelector('.name').textContent + ' ' + (at + 1) + '/' + (n + 1), true);
  };
  const shown = f => e => board.getClientRects().length > 0 ? f(e) : false;
  window.pageKeys = Object.assign(window.pageKeys || {}, Object.fromEntries(Object.entries({
    j: () => nav(1), k: () => nav(-1),
    H: () => shift(-1, 0), L: () => shift(1, 0), J: () => shift(0, 1), K: () => shift(0, -1),
    Enter: () => sel?.querySelector('a[href]')?.click() ?? false,
    Escape: () => { if (sel) select(null); else return false; },
  }).map(([k, f]) => [k, shown(f)])));
}
