/* Shared by every public page: navigation, and links that need a running server. */
(function () {
  'use strict';
  const nav = document.querySelector('nav.top');
  const onScroll = () => nav.classList.toggle('scrolled', scrollY > 20);
  addEventListener('scroll', onScroll, { passive: true });
  onScroll();

  const btn = nav.querySelector('.menu-btn');
  const setMenu = (open) => {
    nav.classList.toggle('open', open);
    btn.setAttribute('aria-expanded', String(open));
    btn.setAttribute('aria-label', open ? 'Close menu' : 'Open menu');
  };
  btn.addEventListener('click', () => setMenu(!nav.classList.contains('open')));
  nav.querySelectorAll('.links a').forEach((a) => a.addEventListener('click', () => setMenu(false)));
  addEventListener('keydown', (e) => { if (e.key === 'Escape') setMenu(false); });

  // GitHub Pages hosts these pages without a server behind them
  if (document.documentElement.hasAttribute('data-static-pages') || location.hostname.endsWith('github.io')) {
    document.querySelectorAll('[data-server]').forEach((a) => { a.style.display = 'none'; });
  }
})();
