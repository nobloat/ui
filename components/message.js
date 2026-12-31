const closeMessage = m => { m.classList.add('closing'); setTimeout(() => m.remove(), parseFloat(getComputedStyle(m).transitionDuration) * 1000); };
document.addEventListener('click', e => { const m = e.target.closest('.message > .button')?.parentElement; if (m) closeMessage(m); });
document.addEventListener('animationend', e => { if (e.animationName === 'message-stay') closeMessage(e.target); });
const toasts = () => document.querySelector('.toasts') || document.body.appendChild(nb.html('<div class="toasts" role="status"></div>'));
nb.toast = (msg, ok) => {
  const box = toasts();
  const m = typeof msg === 'string' ? nb.html(`<div class="message" data-state="${ok ? 'ok' : 'danger'}" role="${ok ? 'status' : 'alert'}"${ok ? ' data-auto' : ''}><i class="icon-${ok ? 'ok' : 'error'}" aria-hidden="true"></i><span>${nb.esc(msg)}</span><button type="button" class="button icon-only" aria-label="Close" title="Close"><i class="icon-x" aria-hidden="true"></i></button></div>`) : msg;
  box.append(m);
  return m;
};
nb.failed = name => {
  const box = toasts();
  box.append(nb.html(`<div class="message" role="alert" style="--c:var(--danger)"><i class="icon-error" aria-hidden="true"></i><span>Could not save ${nb.esc(name)}. Try again.</span><button type="button" class="button icon-only" aria-label="Close" title="Close"><i class="icon-x" aria-hidden="true"></i></button></div>`));
};
