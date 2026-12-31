{
  let saved = ''; try { saved = localStorage.getItem('theme') ?? ''; } catch {}
  if (!/^(light|dark)$/.test(saved)) saved = 'auto';
  for (const r of document.querySelectorAll(`input[name="theme"][value="${saved}"]`)) r.checked = true;
  document.addEventListener('change', e => { if (e.target.name !== 'theme') return;
    try { e.target.value === 'auto' ? localStorage.removeItem('theme') : localStorage.setItem('theme', e.target.value); } catch {} });
}
