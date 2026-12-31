document.addEventListener('change', e => {
  if (e.target.name !== 'lang' || !e.target.closest('.menu, .setting-rows, .login')) return;
  location.assign('/lang/' + encodeURIComponent(e.target.value) + '?rd=' + encodeURIComponent(location.pathname + location.search));
});
