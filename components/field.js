nb.each('.picker', box => {
  const text = box.querySelector('.input'), native = box.querySelector('input[type=date], input[type=time]'), button = box.querySelector('button');
  if (!text || !native?.showPicker || !button) return;
  const isDate = native.type === 'date';
  const toNative = v => { const m = isDate ? v.match(/^(\d{2})\.(\d{2})\.(\d{4})$/) : v.match(/^(\d{2}):(\d{2})$/); return m ? (isDate ? `${m[3]}-${m[2]}-${m[1]}` : v) : ''; };
  const fromNative = v => isDate ? v.split('-').reverse().join('.') : v;
  button.hidden = false;
  button.addEventListener('click', () => { native.value = toNative(text.value); native.showPicker(); });
  native.addEventListener('change', () => { if (native.value) { text.value = fromNative(native.value); text.dispatchEvent(new Event('change', {bubbles: true})); } });
});

document.addEventListener('paste', e => {
  const el = e.target.closest?.('input[autocomplete="one-time-code"]'); if (!el) return;
  e.preventDefault(); el.value = (e.clipboardData.getData('text').match(/\d/g) || []).join('').slice(0, 6);
  el.dispatchEvent(new Event('input', {bubbles: true}));
});
document.addEventListener('input', e => {
  const el = e.target.closest?.('input[autocomplete="one-time-code"]'); if (!el) return;
  const v = el.value.replace(/\D/g, '').slice(0, 6); if (v !== el.value) el.value = v;
});
