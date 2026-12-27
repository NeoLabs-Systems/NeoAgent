{{flutter_js}}
{{flutter_build_config}}

// NeoLabs shared Flutter web bootstrap:
// - Enables WebAssembly (dart2wasm + skwasm) on Chromium, Safari 26.2+, and
//   Firefox 147+, falling back to JS/CanvasKit automatically on older browsers.
// - Emits User Timing marks (`neo:first-frame`) for performance measurement.
// - Works alongside assets/web/boot_splash.js, which listens for `flutter-first-frame`.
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
