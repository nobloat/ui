const dragsFiles = e => e.dataTransfer?.types.includes('Files');
for (const type of ['dragover', 'drop']) document.addEventListener(type, e => { if (dragsFiles(e) && nb.$('.drop-zone')) e.preventDefault(); });
nb.each('.file-drop', field => {
  const input = nb.$('input', field), zone = nb.$('.drop-zone', field), list = nb.$('.file-list', field);
  let files = [];
  const size = n => n < 1048576 ? Math.ceil(n / 1024) + ' KB' : (n / 1048576).toFixed(1) + ' MB';
  const set = next => {
    files = input.multiple ? next : next.slice(-1);
    const data = new DataTransfer();
    for (const f of files) data.items.add(f);
    input.files = data.files;
    list.replaceChildren(...files.map(f => {
      const name = nb.esc(f.name);
      const li = nb.html(`<li><span>${name} (${size(f.size)})</span><button type="button" class="button icon-only" aria-label="Remove ${name}" title="Remove ${name}"><i class="icon-x" aria-hidden="true"></i></button></li>`);
      nb.$('button', li).addEventListener('click', () => set(files.filter(x => x !== f)));
      return li;
    }));
  };
  input.addEventListener('change', () => set([...files, ...input.files]));
  field.addEventListener('click', e => { if (e.target === field && !e.isTrusted) input.click(); });
  zone.addEventListener('dragover', e => { if (dragsFiles(e)) zone.classList.add('dragging'); });
  zone.addEventListener('dragleave', () => zone.classList.remove('dragging'));
  zone.addEventListener('drop', e => { zone.classList.remove('dragging'); if (dragsFiles(e)) set([...files, ...e.dataTransfer.files]); });
});
