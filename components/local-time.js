nb.localTimes = root => {
  const pad = (n, to = 2) => String(n).padStart(to, '0');
  for (const el of root.querySelectorAll('time[data-local]')) {
    const at = new Date(el.dateTime.replace(/(\.\d{3})\d+Z$/, '$1Z')), mode = el.dataset.local;
    if (Number.isNaN(+at)) continue;
    const day = `${pad(at.getDate())}.${pad(at.getMonth() + 1)}.${pad(at.getFullYear(), 4)}`;
    const full = `${day} ${pad(at.getHours())}:${pad(at.getMinutes())}${mode === 'seconds' ? ':' + pad(at.getSeconds()) : ''}`;
    const ago = Math.floor((Date.now() - at) / 60000);
    const text = mode !== 'relative' || ago < 0 ? full : ago < 1 ? 'just now' : ago < 60 ? `${ago}m ago` : ago < 1440 ? `${Math.floor(ago / 60)}h ago` : ago < 10080 ? `${Math.floor(ago / 1440)}d ago` : day;
    if (el.textContent !== text) el.textContent = text;
    if (text !== full) el.title = full;
  }
};
nb.localTimes(document);
