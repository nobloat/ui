let copySaid;
document.addEventListener('click', e => {
  const b = e.target.closest('button[data-copy]');
  if (!b) return;
  navigator.clipboard?.writeText(b.dataset.copy).then(() => {
    const i = b.querySelector('i');
    i?.classList.replace('icon-copy', 'icon-check');
    setTimeout(() => i?.classList.replace('icon-check', 'icon-copy'), 1200);
    if (!copySaid) { copySaid = document.createElement('output'); copySaid.className = 'copy-said'; copySaid.setAttribute('aria-live', 'polite'); document.body.append(copySaid); }
    copySaid.textContent = '';
    setTimeout(() => { copySaid.textContent = 'Copied'; }, 50);
  }, () => {});
});
