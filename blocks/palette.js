const fuzzy = (q, text) => {
  const t = text.toLowerCase(), at = []; let score = 0, from = 0;
  const fits = (rest, k) => { for (const c of rest) { k = t.indexOf(c, k) + 1; if (!k) return false; } return true; };
  for (const [n, ch] of [...q].entries()) {
    let i = -1;
    for (let j = from; j < t.length; j++) if (t[j] === ch && (j === 0 || t[j - 1] === ' ') && fits(q.slice(n + 1), j + 1)) { i = j; break; }
    if (i < 0) i = t.indexOf(ch, from);
    if (i < 0) return null;
    score += 1 + (i === 0 || t[i - 1] === ' ' ? 3 : 0) + (at.length && i === at.at(-1) + 1 ? 2 : 0);
    at.push(i); from = i + 1;
  }
  return {score: score - t.length / 100, at};
};
for (const dlg of document.querySelectorAll('.command-palette')) {
  const input = dlg.querySelector('input'), list = dlg.querySelector('.menu'), empty = list.querySelector('.no-match');
  const rows = [...list.querySelectorAll(':scope > :is(a, button)')];
  const groups = [];
  for (const el of list.children) {
    if (el.matches('.group')) groups.push({head: el, rows: []});
    else if (el.matches('a, button')) { if (!groups.length) groups.push({head: null, rows: []}); groups.at(-1).rows.push(el); }
  }
  rows.forEach((r, i) => { r.id ||= `${dlg.id}-row-${i}`; r.setAttribute('role', 'option'); r.tabIndex = -1; r.dataset.order = i;
    const l = r.querySelector('span'); l.dataset.text = l.textContent; });
  const shown = () => [...list.querySelectorAll(':scope > [role=option]:not([hidden])')];
  const select = r => { rows.forEach(x => x.removeAttribute('aria-selected')); r?.setAttribute('aria-selected', 'true');
    r ? input.setAttribute('aria-activedescendant', r.id) : input.removeAttribute('aria-activedescendant');
    r?.scrollIntoView({block: 'nearest', container: 'nearest'}); };
  const filter = () => {
    const q = input.value.trim().toLowerCase().replace(/\s+/g, ' ');
    for (const g of groups) {
      const ranked = g.rows.map(r => {
        const l = r.querySelector('span'), m = q ? fuzzy(q, l.dataset.text) : {score: 0, at: []};
        r.hidden = !m;
        l.replaceChildren(...(m ? [...l.dataset.text].map((c, i) => m.at.includes(i) ? Object.assign(document.createElement('mark'), {textContent: c}) : c) : [l.dataset.text]));
        return {r, s: m ? m.score : -1};
      });
      ranked.sort((a, b) => q ? b.s - a.s : a.r.dataset.order - b.r.dataset.order);
      let after = g.head;
      for (const {r} of ranked) { after ? after.after(r) : list.prepend(r); after = r; }
      if (g.head) g.head.hidden = ranked.every(x => x.r.hidden);
    }
    if (empty) { empty.hidden = shown().length > 0; empty.querySelector('q').textContent = input.value.trim(); }
    select(shown()[0]);
  };
  input.addEventListener('input', filter);
  input.addEventListener('keydown', e => {
    const s = shown(), i = s.findIndex(r => r.hasAttribute('aria-selected'));
    if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') && s.length) { e.preventDefault(); select(s[(i + (e.key === 'ArrowDown' ? 1 : -1) + s.length) % s.length]); }
    else if (e.key === 'Enter') { e.preventDefault(); if (s[i]) { s[i].click(); dlg.close(); } }
  });
  const press = keys => { let mod = {}; for (const k of keys.split(' ')) {
    if (/^(Ctrl|Alt|Shift)$/.test(k)) { mod[k.toLowerCase() + 'Key'] = true; continue; }
    document.body.dispatchEvent(new KeyboardEvent('keydown', {key: k === 'Esc' ? 'Escape' : k, code: /^[a-z]$/i.test(k) ? 'Key' + k.toUpperCase() : '', bubbles: true, cancelable: true, ...mod}));
    mod = {}; } };
  list.addEventListener('click', e => { const r = e.target.closest('[role=option]'); if (!r) return; dlg.close(); if (r.dataset.press) press(r.dataset.press); });
  dlg.addEventListener('close', () => { input.value = ''; filter(); });
  document.addEventListener('keydown', e => { if ((e.ctrlKey || e.metaKey) && !e.altKey && (e.code === 'KeyK' || e.key.toLowerCase() === 'k')) { e.preventDefault(); dlg.showModal(); } });
  filter();
}
