const navFold = () => {
  for (const nav of document.querySelectorAll('.app-header > .app-nav')) {
    const items = [...nav.querySelectorAll(':scope > a.nav-item')];
    for (const a of items) if (a.classList.contains('folded')) { a.classList.remove('folded'); a.removeAttribute('title'); }
    if (matchMedia('(width < 40rem)').matches || nav.scrollWidth <= nav.parentElement.clientWidth * 2 / 3) continue;
    for (const a of items) if (!a.hasAttribute('aria-current')) { a.classList.add('folded'); a.title = a.dataset.label; }
  }
};
navFold();
addEventListener('resize', navFold);
addEventListener('load', navFold);
