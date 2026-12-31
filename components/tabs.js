for (const a of document.querySelectorAll('.tab-bar > a[aria-current]')) {
  const d = a.getBoundingClientRect().right - a.parentElement.getBoundingClientRect().right;
  if (d > 0) a.parentElement.scrollLeft += d;
}
