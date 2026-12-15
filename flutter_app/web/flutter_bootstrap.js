{{flutter_js}}
{{flutter_build_config}}

window.addEventListener('flutter-first-frame', function () {
  if (window.performance && typeof window.performance.mark === 'function') {
    window.performance.mark('neo:first-frame');
  }
}, { once: true });

_flutter.loader.load({
  config: {
    wasmAllowList: {
      blink: true,
      webkit: true,
      gecko: true,
    },
  },
});
