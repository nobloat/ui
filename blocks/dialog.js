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
nb.each('dialog.dialog', d => new MutationObserver(() => {
  const at = document.activeElement;
  if (!d.open || d.contains(at) && !at.matches('[command=close]')) return;
  [...d.querySelectorAll('input:not([type=hidden]), select, textarea, .editable button, footer button[type=submit]')].find(el => el.getClientRects().length)?.focus();
}).observe(d, {attributes: true, attributeFilter: ['open']}));
document.addEventListener('keydown', e => {
  if (e.key !== 'Enter' || e.isComposing) return;
  if (e.repeat && e.target.closest?.('dialog') && !e.target.matches('textarea')) return e.preventDefault();
  if (!(e.ctrlKey || e.metaKey) || e.altKey || e.shiftKey || e.repeat) return;
  const submit = nb.$('footer button[type=submit]', [...document.querySelectorAll('dialog[open]')].at(-1) ?? document.createElement('i'));
  if (submit) { e.preventDefault(); e.stopImmediatePropagation(); submit.click(); }
}, true);
