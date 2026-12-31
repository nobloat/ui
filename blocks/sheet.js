document.addEventListener('pointerdown', e => {
  const grip = e.target.closest?.('.sheet-grip');
  if (!grip || getComputedStyle(grip).display === 'none') return;
  const sheet = grip.closest('dialog, [popover]'), y0 = e.clientY;
  let dy = 0;
  const move = ev => { dy = Math.max(0, ev.clientY - y0); sheet.style.translate = `0 ${dy}px`; };
  const stop = c => c.preventDefault();
  const up = () => {
    document.removeEventListener('pointermove', move); document.removeEventListener('pointerup', up); document.removeEventListener('pointercancel', up);
    sheet.style.translate = '';
    if (dy > sheet.offsetHeight / 4) sheet.matches('dialog') ? sheet.close() : sheet.hidePopover();
    else if (dy > 4) { grip.addEventListener('click', stop, { capture: true, once: true }); setTimeout(() => grip.removeEventListener('click', stop, { capture: true })); }
  };
  document.addEventListener('pointermove', move); document.addEventListener('pointerup', up); document.addEventListener('pointercancel', up);
});
