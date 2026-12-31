window.nb = window.nb || {};
nb.$ = (s, root = document) => root.querySelector(s);
nb.html = s => { const t = document.createElement('template'); t.innerHTML = s.trim(); return t.content.firstChild; };
nb.esc = s => String(s).replace(/[&<>"]/g, c => ({'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;'}[c]));

nb.save = async (el, name, value) => {
  const action = el.getAttribute('action') || el.closest('[data-action]')?.dataset.action;
  if (!action && document.documentElement.hasAttribute('data-demo'))
    return new Promise((ok, no) => setTimeout(() => String(value).includes('fail') || el.dataset.fail !== undefined ? no() : ok(), 900));
  if (!action) throw new Error(`nb.save: no action for ${name}`);
  const r = await fetch(action, {method: 'POST', body: new URLSearchParams({[name]: value}), credentials: 'same-origin'});
  if (!r.ok) throw new Error(`nb.save: ${r.status}`);
};
nb.each = (sel, init) => {
  const done = new WeakSet(), scan = root => { for (const el of [...(root.matches(sel) ? [root] : []), ...root.querySelectorAll(sel)]) if (!done.has(el)) { done.add(el); init(el); } };
  scan(document.documentElement);
  new MutationObserver(ms => { for (const m of ms) for (const n of m.addedNodes) if (n.nodeType === 1) scan(n); }).observe(document.documentElement, {childList: true, subtree: true});
};
nb.busy = '<i class="busy-dots" aria-hidden="true"></i>';
nb.tick = '<i class="icon-check" aria-hidden="true"></i>';

nb.morph = (a, b) => {
  if (a.nodeName !== b.nodeName) return a.replaceWith(b);
  if (a.nodeType !== 1) { if (a.nodeValue !== b.nodeValue) a.nodeValue = b.nodeValue; return; }
  const sel = a.classList.contains('sel');
  for (const {name} of [...a.attributes]) if (!b.hasAttribute(name) && name !== 'open') a.removeAttribute(name);
  for (const {name, value} of b.attributes) if (a.getAttribute(name) !== value) a.setAttribute(name, value);
  if (sel) a.classList.add('sel');
  if (/^(INPUT|TEXTAREA|SELECT)$/.test(a.tagName) && a !== document.activeElement) {
    if (a.type === 'checkbox' || a.type === 'radio') a.checked = b.checked; else a.value = b.value;
  }
  const ac = [...a.childNodes].filter(n => !n.hasAttribute?.('data-ui')), bc = [...b.childNodes];
  bc.forEach((n, i) => ac[i] ? nb.morph(ac[i], n) : a.append(n));
  ac.slice(bc.length).forEach(n => n.remove());
};
nb.refresh = async (sel = '#main') => {
  const r = await fetch(location.href, {credentials: 'same-origin'});
  if (!r.ok) return false;
  const next = new DOMParser().parseFromString(await r.text(), 'text/html').querySelector(sel), cur = document.querySelector(sel);
  if (!next || !cur) return false;
  nb.localTimes(next);
  nb.morph(cur, next);
  return true;
};
