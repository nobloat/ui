nb.confirm = (id, text, title) => new Promise(res => {
  const d = document.getElementById(id);
  if (!d) return res(confirm((title ? title + ': ' : '') + (text ?? '')));
  const p = d.querySelector('p'), h = document.getElementById(id + '-title');
  if (text != null && p) p.textContent = text;
  if (title != null && h) h.textContent = title;
  d.returnValue = '';
  d.addEventListener('close', () => res(!!d.returnValue), {once: true});
  d.showModal();
});
document.addEventListener('submit', e => {
  const b = e.submitter, d = b?.dataset.confirm && document.getElementById(b.dataset.confirm);
  if (!d) return;
  if (b.nbConfirmed) { b.nbConfirmed = false; return; }
  e.preventDefault(); e.stopImmediatePropagation();
  nb.confirm(b.dataset.confirm).then(ok => { if (ok) { b.nbConfirmed = true; e.target.requestSubmit(b); } });
}, true);
