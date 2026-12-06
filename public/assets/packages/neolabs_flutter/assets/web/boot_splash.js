/*
  NeoLabs boot splash: the web half. Link boot_splash.css in <head>, then put
  this as the first element of <body>, as a plain script (not async, not
  deferred):

    <script src="assets/packages/neolabs_flutter/assets/web/boot_splash.js"
            data-product="NeoAgent" data-label="Loading NeoAgent"></script>

  "NeoLabs" starts as a thin, dim hairline; a reading band inks it in, then
  keeps reading across while the app loads, lifting weight and light with a
  touch of gold. Flutter's NeoBootSplash continues from the same moment
  (window.__neolabsBootStart). The splash fades out once Flutter has painted
  its first frame; the long timeout only covers a boot that failed.

  The motion below is NeoBootSplashMotion in lib/src/boot_splash.dart.
  Change them together.
*/
(function () {
  'use strict';

  var script = document.currentScript;
  if (!script || document.getElementById('neolabs-splash')) return;

  var WORD = 'NeoLabs';
  var product = (script.getAttribute('data-product') || '').trim();
  var label = (script.getAttribute('data-label') || '').trim() ||
    'Loading ' + (product || 'NeoLabs');

  var root = document.createElement('div');
  root.id = 'neolabs-splash';
  root.setAttribute('role', 'status');
  root.setAttribute('aria-label', label);

  var word = document.createElement('div');
  word.className = 'nl-word';
  word.setAttribute('aria-hidden', 'true');
  var letters = [];
  for (var i = 0; i < WORD.length; i++) {
    var span = document.createElement('span');
    span.textContent = WORD[i];
    word.appendChild(span);
    letters.push(span);
  }
  root.appendChild(word);

  if (product) {
    var line = document.createElement('div');
    line.className = 'nl-product';
    line.setAttribute('aria-hidden', 'true');
    line.textContent = product;
    root.appendChild(line);
  }

  script.parentNode.insertBefore(root, script);
  window.__neolabsBootStart = window.performance.now();

  // Colours: palette text/accent/background plus the dimmed resting ink.
  var DARK = { text: [236, 239, 229], dim: [112, 124, 113], acc: [225, 176, 82] };
  var LIGHT = { text: [28, 33, 23], dim: [140, 145, 128], acc: [176, 125, 43] };
  var scheme = window.matchMedia ? window.matchMedia('(prefers-color-scheme: light)') : null;
  var motion = window.matchMedia ? window.matchMedia('(prefers-reduced-motion: reduce)') : null;

  function clamp(x) { return x < 0 ? 0 : x > 1 ? 1 : x; }
  function easeOut(x) { x = clamp(x); return 1 - (1 - x) * (1 - x) * (1 - x); }
  function mix(a, b, k) {
    return [a[0] + (b[0] - a[0]) * k, a[1] + (b[1] - a[1]) * k, a[2] + (b[2] - a[2]) * k];
  }

  // Seconds since the splash appeared → per-letter weight and colour.
  var SPAN = WORD.length + 4;
  function paint(t) {
    var c = scheme && scheme.matches ? LIGHT : DARK;
    var still = motion && motion.matches;
    var ink = ((t - 0.12) / 1.2) * SPAN - 2;
    var idle = still ? 0 : clamp((t - 1.5) / 0.9);
    var band = !still && t > 1.5 ? (((t - 1.5) / 2.7) % 1) * SPAN - 2 : -10;
    for (var i = 0; i < letters.length; i++) {
      var inked = still ? 1 : easeOut((ink - i + 0.5) / 1.6);
      var d = band - i;
      var lit = Math.exp(-(d * d) / 1.6) * idle;
      var weight = 120 + 300 * inked + 220 * lit;
      var rgb = mix(mix(mix(c.dim, mix(c.text, c.dim, 0.55 * idle), inked), c.text, lit), c.acc, 0.35 * lit * lit);
      var s = letters[i].style;
      s.fontWeight = String(Math.round(weight));
      s.fontVariationSettings = '"wght" ' + weight.toFixed(1);
      s.color = 'rgb(' + Math.round(rgb[0]) + ',' + Math.round(rgb[1]) + ',' + Math.round(rgb[2]) + ')';
    }
  }

  var start = window.__neolabsBootStart;
  var running = true;
  function tick(now) {
    if (!running) return;
    paint((now - start) / 1000);
    window.requestAnimationFrame(tick);
  }
  paint(0);
  window.requestAnimationFrame(tick);

  var hidden = false;
  function hide() {
    if (hidden) return;
    hidden = true;
    root.classList.add('nl-hidden');
    window.setTimeout(function () {
      running = false;
      if (root.parentNode) root.parentNode.removeChild(root);
    }, 400);
  }

  window.addEventListener('flutter-first-frame', hide, { once: true });
  window.setTimeout(hide, 30000);
})();
