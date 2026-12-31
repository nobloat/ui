{
  let saved = ''; try { saved = localStorage.getItem('theme') ?? ''; } catch {}
  if (!/^(light|dark)$/.test(saved)) saved = 'auto';
  for (const r of document.querySelectorAll(`input[name="theme"][value="${saved}"]`)) r.checked = true;
  document.addEventListener('change', e => { if (e.target.name !== 'theme') return;
    try { e.target.value === 'auto' ? localStorage.removeItem('theme') : localStorage.setItem('theme', e.target.value); } catch {} });
  for (const b of document.querySelectorAll('[data-theme-next]')) {
    const icons = {auto: 'contrast', light: 'sun', dark: 'moon'}, all = Object.keys(icons);
    const now = () => nb.$('input[name=theme]:checked')?.value ?? 'auto', next = () => all[(all.indexOf(now()) + 1) % 3];
    const show = () => { b.title = `Theme: ${now()} (next: ${next()})`; b.setAttribute('aria-label', b.title); nb.$('i', b).className = 'icon-' + icons[now()]; };
    b.addEventListener('click', () => nb.$(`input[name=theme][value=${next()}]`)?.click());
    document.addEventListener('change', e => { if (e.target.name === 'theme') show(); });
    show();
  }
}
