{
  const line = (f, text) => { const s = f.querySelector(':scope > .saved'); if (s) s.textContent = text; };
  const fieldError = (el, msg, hint) => {
    const label = el?.closest('.field'); if (!label) return;
    label.querySelector(':scope > .field-error')?.remove();
    el.removeAttribute('aria-invalid');
    if (!msg) { const h = label.querySelector(':scope > .field-hint'); if (h) h.hidden = false; return; }
    const id = (el.name || 'field') + '-err';
    label.querySelector(':scope > .field-hint')?.setAttribute('hidden', '');
    label.append(nb.html(`<span class="field-error" id="${nb.esc(id)}"><i class="icon-error" aria-hidden="true"></i> ${nb.esc(msg)}${hint ? ` <span>${nb.esc(hint)}</span>` : ''}</span>`));
    el.setAttribute('aria-invalid', 'true'); el.setAttribute('aria-describedby', id);
  };
  const save = async (f, el) => {
    f.nbSaving = true;
    line(f, 'saving…');
    const multi = f.enctype === 'multipart/form-data' || f.querySelector('input[type=file]');
    const fd = new FormData(f);
    const r = await fetch(f.action, {method: 'POST', body: multi ? fd : new URLSearchParams(fd), headers: {Accept: 'application/json'}, credentials: 'same-origin'}).catch(() => null);
    const j = await r?.json().catch(() => ({})) || {};
    if (r?.ok) {
      if (f.elements.rev && j.rev) f.elements.rev.value = j.rev;
      fieldError(el);
      line(f, '✓ saved ' + new Date().toLocaleTimeString([], {hour: '2-digit', minute: '2-digit'}));
    } else {
      line(f, '');
      const msg = j.error || (r ? 'Could not save.' : 'No connection; not saved.');
      if (r?.status === 409) {
        const m = nb.html(`<div class="message" data-state="danger" role="alert"><i class="icon-error" aria-hidden="true"></i><span>${nb.esc(msg)} <a href="${nb.esc(location.href)}">Reload</a></span><button type="button" class="button icon-only" aria-label="Close" title="Close"><i class="icon-x" aria-hidden="true"></i></button></div>`);
        nb.toast(m);
      } else if (j.field && f.elements[j.field]) fieldError(f.elements[j.field], msg, j.hint);
      else nb.failed(el?.name || 'the form');
    }
    f.nbSaving = false;
    const next = f.nbNext; f.nbNext = null;
    if (next) save(f, next);
  };
  document.querySelectorAll('form[data-autosave]').forEach(f => f.classList.add('is-live'));
  document.addEventListener('change', e => {
    const el = e.target, f = el.form;
    if (!f?.matches('[data-autosave]') || !f.checkValidity()) return;
    if (f.nbSaving) f.nbNext = el; else save(f, el);
  });
}

nb.each('form[data-live]', f => {
  let timer, n = 0;
  const run = async () => {
    const u = new URL(f.action, location.href), my = ++n;
    u.search = new URLSearchParams(new FormData(f));
    const r = await fetch(u, {credentials: 'same-origin'});
    if (!r.ok || my !== n) return;
    const next = new DOMParser().parseFromString(await r.text(), 'text/html').querySelector('form[data-live]');
    if (!next) return;
    while (f.nextSibling) f.nextSibling.remove();
    f.after(...[...next.parentNode.childNodes].slice([...next.parentNode.childNodes].indexOf(next) + 1));
    history.replaceState(history.state, '', u);
  };
  f.addEventListener('input', e => { if (e.target.matches('input')) { clearTimeout(timer); timer = setTimeout(run, 150); } });
  f.addEventListener('change', e => { if (e.target.matches('select')) run(); });
  f.addEventListener('submit', e => { e.preventDefault(); clearTimeout(timer); run(); });
});

document.addEventListener('submit', e => {
  const f = e.target, now = Date.now();
  if (f.matches('[data-autosave]') || f.method === 'dialog') return;
  if (now - (f.nbSubmitted || 0) < 3000) return e.preventDefault();
  setTimeout(() => {
    if (e.defaultPrevented) return;
    f.nbSubmitted = now;
    const b = e.submitter || f.querySelector('[type=submit]');
    if (!b) return;
    const t = setTimeout(() => { b.setAttribute('aria-busy', 'true'); b.setAttribute('aria-disabled', 'true'); }, 100);
    addEventListener('pageshow', () => { clearTimeout(t); b.removeAttribute('aria-busy'); b.removeAttribute('aria-disabled'); f.nbSubmitted = 0; }, {once: true});
  });
});
