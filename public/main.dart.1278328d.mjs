// Compiles a dart2wasm-generated main module from `source` which can then
// be instantiated via the `instantiate` method.
//
// `source` needs to be a `Response` object (or promise thereof) e.g. created
// via the `fetch()` JS API.
export async function compileStreaming(source) {
  const builtins = {builtins: ['js-string'], importedStringConstants: ''};
  return new CompiledApp(
      await _compileStreaming(source, builtins), builtins);
}

// Compiles a dart2wasm-generated wasm module from `bytes` which is then
// instantiable via the `instantiate` method.
export async function compile(bytes) {
  const builtins = {builtins: ['js-string'], importedStringConstants: ''};
  return new CompiledApp(await WebAssembly.compile(bytes, builtins), builtins);
}

let _isCompileStreamingSupported;
async function _compileStreaming(source, builtins) {
  _isCompileStreamingSupported ??= WebAssembly.compileStreaming(
    new Response(
      new Uint8Array([0,97,115,109,1,0,0,0,1,4,1,96,0,0,2,23,1,14,119,97,115,109,58,106,115,45,115,116,114,105,110,103,4,99,97,115,116,0,0]),
      {headers: {'Content-Type': 'application/wasm'}},
    ),
    builtins,
  ).then(() => false, (e) => e instanceof WebAssembly.CompileError);
  if (await _isCompileStreamingSupported) {
    return WebAssembly.compileStreaming(source, builtins);
  }
  return WebAssembly.compile(await (await source).arrayBuffer(), builtins);
}

class CompiledApp {
  constructor(module, builtins) {
    this.module = module;
    this.builtins = builtins;
  }

  // The second argument is an options object containing:
  // `loadDeferredModules` is a JS function that takes an array of module names
  //   matching wasm files produced by the dart2wasm compiler. It also takes a
  //   callback that should be invoked for each loaded module with 2 arguments:
  //   (1) the module name, (2) the loaded module in a format supported by
  //   `WebAssembly.compile` or `WebAssembly.compileStreaming`. The callback
  //   returns a Promise that resolves when the module is instantiated.
  //   loadDeferredModules should return a Promise that resolves when all the
  //   modules have been loaded and the callback promises have resolved.
  // `loadDeferredId` is a JS function that takes load ID produced by the
  //   compiler when the `use-load-ids` option is passed. Each load ID maps to
  //   one or more wasm files as specified in the emitted JSON file. It also
  //   takes a callback that should be invoked for each loaded module with 2
  //   arguments: (1) the module name, (2) the loaded module in a format
  //   supported by `WebAssembly.compile` or `WebAssembly.compileStreaming`.
  //   The callback returns a Promise that resolves when the module is
  //   instantiated.
  //   loadDeferredId should return a Promise that resolves when all the
  //   modules have been loaded and the callback promises have resolved.
  async instantiate(additionalImports, {loadDeferredModules, loadDeferredId} = {}) {
    let dartInstance;

    // Prints to the console
    function printToConsole(value) {
      if (typeof dartPrint == "function") {
        dartPrint(value);
        return;
      }
      if (typeof console == "object" && typeof console.log != "undefined") {
        console.log(value);
        return;
      }
      if (typeof print == "function") {
        print(value);
        return;
      }

      throw "Unable to print message: " + value;
    }

    // A special symbol attached to functions that wrap Dart functions.
    const jsWrappedDartFunctionSymbol = Symbol("JSWrappedDartFunction");

    function finalizeWrapper(dartFunction, wrapped) {
      wrapped.dartFunction = dartFunction;
      wrapped[jsWrappedDartFunctionSymbol] = true;
      return wrapped;
    }

    // Imports
    const dart2wasm = {
            AB: b => !!b,
      AC: Function.prototype.call.bind(DataView.prototype.setInt16),
      AD: x0 => x0.height,
      AE: x0 => x0.computedStyleMap(),
      AF: x0 => x0.clientX,
      AG: x0 => x0.current(),
      AH: (x0,x1,x2,x3) => x0.pushState(x1,x2,x3),
      AI: x0 => x0.unlock(),
      AJ: x0 => new WebSocket(x0),
      AK: x0 => x0.serviceWorker,
      AL: x0 => x0.naturalHeight,
      AM: (x0,x1) => x0.getRandomValues(x1),
      AN: x0 => x0.imageBitmaps,
      AO: x0 => x0.state,
      AP: x0 => x0.attachStreamToVideo,
      AQ: x0 => x0.value,
      B: s => printToConsole(s),
      BB: () => globalThis.document,
      BC: Function.prototype.call.bind(DataView.prototype.setUint16),
      BD: x0 => x0.width,
      BE: (x0,x1) => x0.get(x1),
      BF: x0 => x0.changedTouches,
      BG: (x0,x1) => new Intl.v8BreakIterator(x0,x1),
      BH: x0 => x0.history,
      BI: (x0,x1) => x0.lock(x1),
      BJ: (x0,x1) => new WebSocket(x0,x1),
      BK: x0 => x0.navigator,
      BL: x0 => x0.naturalWidth,
      BM: () => globalThis.crypto,
      BN: x0 => x0.canvasKitMaximumSurfaces,
      BO: x0 => ({name: x0}),
      BP: () => new Map(),
      BQ: x0 => x0.done,
      C: Function.prototype.call.bind(Number.prototype.toString),
      CB: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      CC: Function.prototype.call.bind(DataView.prototype.setUint8),
      CD: x0 => x0.screen,
      CE: (o, p) => p in o,
      CF: x0 => x0.key,
      CG: x0 => x0.v8BreakIterator,
      CH: x0 => x0.search,
      CI: x0 => x0.orientation,
      CJ: (x0,x1) => { x0.binaryType = x1 },
      CK: x0 => new WeakRef(x0),
      CL: (x0,x1) => { x0.src = x1 },
      CM: l => new DataView(new ArrayBuffer(l)),
      CN: x0 => x0.nextSibling,
      CO: (x0,x1) => x0.query(x1),
      CP: (x0,x1,x2) => x0.set(x1,x2),
      CQ: x0 => x0.read(),
      D: Function.prototype.call.bind(BigInt.prototype.toString),
      DB: (x0,x1) => x0.focus(x1),
      DC: Function.prototype.call.bind(DataView.prototype.setInt8),
      DD: o => {
        if (o === null || o === undefined) return 0;
        if (typeof(o) === 'string') return 1;
        return 2;
      },
      DE: (x0,x1) => { x0.textContent = x1 },
      DF: x0 => x0.identifier,
      DG: () => globalThis.Intl,
      DH: x0 => x0.location,
      DI: (x0,x1) => x0.querySelector(x1),
      DJ: x0 => x0.binaryType,
      DK: x0 => x0.deref(),
      DL: x0 => x0.displayHeight,
      DM: x0 => x0.decode(),
      DN: (x0,x1) => x0.debug(x1),
      DO: x0 => ({audio: x0}),
      DP: x0 => x0.label,
      DQ: x0 => x0.body,
      E: (exn) => {
        let stackString = exn.toString();
        let frames = stackString.split('\n');
        let drop = 4;
        if (frames[0].startsWith('Error')) {
            drop += 1;
        }
        return frames.slice(drop).join('\n');
      },
      EB: () => ({}),
      EC: Function.prototype.call.bind(DataView.prototype.getInt8),
      ED: x0 => x0.tabIndex,
      EE: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      EF: x0 => x0.touches,
      EG: (x0,x1) => x0.segment(x1),
      EH: x0 => x0.pathname,
      EI: (x0,x1) => { x0.title = x1 },
      EJ: x0 => x0.close(),
      EK: () => globalThis.WeakRef,
      EL: x0 => x0.displayWidth,
      EM: (x0,x1,x2,x3) => x0.open(x1,x2,x3),
      EN: x0 => x0.hostElement,
      EO: (x0,x1) => x0.getUserMedia(x1),
      EP: (x0,x1) => { x0.transform = x1 },
      EQ: (x0,x1) => new OffscreenCanvas(x0,x1),
      F: () => new Error().stack,
      FB: (o, p, v) => o[p] = v,
      FC: o => {
        if (o === null || o === undefined) return 0;
        if (o instanceof Int8Array) return 1;
        return 2;
      },
      FD: (x0,x1) => x0.contains(x1),
      FE: x0 => x0.matches,
      FF: x0 => x0.pressure,
      FG: x0 => x0.index,
      FH: (x0,x1,x2,x3) => x0.replaceState(x1,x2,x3),
      FI: (x0,x1) => x0.vibrate(x1),
      FJ: (x0,x1) => x0.send(x1),
      FK: x0 => x0.abort(),
      FL: x0 => x0.duration,
      FM: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      FN: x0 => x0.location,
      FO: (o,s,v) => o[s] = v,
      FP: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      FQ: x0 => x0.assetBase,
      G: s => JSON.stringify(s),
      GB: () => [],
      GC: (o, start, length) => new Float64Array(o.buffer, o.byteOffset + start, length),
      GD: x0 => x0.activeElement,
      GE: (x0,x1) => x0.matchMedia(x1),
      GF: x0 => x0.tiltY,
      GG: x0 => x0.next(),
      GH: x0 => x0.state,
      GI: x0 => x0.arrayBuffer(),
      GJ: () => {
        // On browsers return `globalThis.location.href`
        if (globalThis.location != null) {
          return globalThis.location.href;
        }
        return null;
      },
      GK: (x0,x1) => x0.createElement(x1),
      GL: (x0,x1) => ({frameIndex: x0,completeFramesOnly: x1}),
      GM: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      GN: (x0,x1) => x0.getModifierState(x1),
      GO: () => Symbol("jsBoxedDartObjectProperty"),
      GP: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      GQ: x0 => x0.loader,
      H: Function.prototype.call.bind(Number.prototype.toString),
      HB: (a, i) => a.push(i),
      HC: (o, start, length) => new Float32Array(o.buffer, o.byteOffset + start, length),
      HD: x0 => x0.parentNode,
      HE: x0 => x0.matches,
      HF: x0 => x0.tiltX,
      HG: x0 => x0.value,
      HH: x0 => x0.hash,
      HI: o => {
        if (o === null || o === undefined) return 0;
        if (o instanceof ArrayBuffer) return 1;
        if (globalThis.SharedArrayBuffer !== undefined &&
            o instanceof SharedArrayBuffer) {
          return 2;
        }
        return 3;
      },
      HJ: () => {
        return typeof process != "undefined" &&
               Object.prototype.toString.call(process) == "[object process]" &&
               process.platform == "win32"
      },
      HK: (x0,x1) => x0.append(x1),
      HL: (x0,x1) => x0.decode(x1),
      HM: x0 => x0.send(),
      HN: x0 => x0.metaKey,
      HO: x0 => x0.mediaDevices,
      HP: (x0,x1) => { x0.onpause = x1 },
      HQ: () => globalThis._flutter,
      I: Function.prototype.call.bind(String.prototype.indexOf),
      IB: x0 => new Int8Array(x0),
      IC: (o, start, length) => new Uint32Array(o.buffer, o.byteOffset + start, length),
      ID: x0 => x0.tagName,
      IE: o => typeof o === 'function' && o[jsWrappedDartFunctionSymbol] === true,
      IF: x0 => x0.pointerType,
      IG: x0 => x0.done,
      IH: x0 => x0.state,
      II: x0 => x0.status,
      IJ: () => new AbortController(),
      IK: (x0,x1,x2) => x0.insertRule(x1,x2),
      IL: x0 => x0.image,
      IM: x0 => x0.status,
      IN: x0 => x0.altKey,
      IO: x0 => x0.state,
      IP: (x0,x1) => { x0.onplay = x1 },
      J: (s, p, i) => s.lastIndexOf(p, i),
      JB: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const getValue = dartInstance.exports.$wasmI8ArrayGet;
        for (let i = 0; i < length; i++) {
          jsArray[jsArrayOffset + i] = getValue(wasmArray, wasmArrayOffset + i);
        }
      },
      JC: (o, start, length) => new Int32Array(o.buffer, o.byteOffset + start, length),
      JD: x0 => x0.target,
      JE: f => f.dartFunction,
      JF: x0 => x0.pointerId,
      JG: (o, m, a) => o[m].apply(o, a),
      JH: (x0,x1) => x0.go(x1),
      JI: (x0,x1) => x0.fetch(x1),
      JJ: (x0,x1,x2,x3,x4,x5) => ({method: x0,headers: x1,body: x2,credentials: x3,redirect: x4,signal: x5}),
      JK: (x0,x1) => x0.add(x1),
      JL: x0 => x0.close(),
      JM: x0 => x0.response,
      JN: x0 => x0.ctrlKey,
      JO: x0 => x0.permissions,
      JP: (x0,x1) => { x0.transformOrigin = x1 },
      K: o => o,
      KB: x0 => new Uint8Array(x0),
      KC: (o, start, length) => new Uint16Array(o.buffer, o.byteOffset + start, length),
      KD: x0 => x0.clientY,
      KE: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      KF: x0 => x0.getCoalescedEvents(),
      KG: x0 => x0.iterator,
      KH: (x0,x1) => x0.querySelectorAll(x1),
      KI: x0 => x0.content,
      KJ: (x0,x1) => globalThis.fetch(x0,x1),
      KK: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      KL: (x0,x1,x2,x3,x4) => ({type: x0,data: x1,premultiplyAlpha: x2,colorSpaceConversion: x3,preferAnimation: x4}),
      KM: (x0,x1,x2) => x0.setRequestHeader(x1,x2),
      KN: x0 => x0.isComposing,
      KO: (x0,x1) => x0.createMediaStreamSource(x1),
      KP: (x0,x1) => { x0.objectFit = x1 },
      L: o => {
        if (o === undefined || o === null) return 0;
        if (typeof o === 'number') return 1;
        return 2;
      },
      LB: x0 => new Uint8ClampedArray(x0),
      LC: (o, start, length) => new Int16Array(o.buffer, o.byteOffset + start, length),
      LD: x0 => x0.clientX,
      LE: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1) { return wasmFunction(f,arguments.length,x0,x1) }),
      LF: s => s.trimLeft(),
      LG: () => globalThis.Symbol,
      LH: (x0,x1) => x0.removeProperty(x1),
      LI: x0 => x0.document,
      LJ: (x0,x1) => x0.get(x1),
      LK: (x0,x1,x2) => x0.addEventListener(x1,x2),
      LL: x0 => new window.ImageDecoder(x0),
      LM: (x0,x1) => { x0.responseType = x1 },
      LN: x0 => x0.code,
      LO: (x0,x1) => x0.connect(x1),
      LP: x0 => x0.getSupportedConstraints(),
      M: x0 => x0.index,
      MB: x0 => new Int16Array(x0),
      MC: (o, start, length) => new Uint8ClampedArray(o.buffer, o.byteOffset + start, length),
      MD: (x0,x1,x2) => x0.addEventListener(x1,x2),
      ME: (p, s, f) => p.then(s, (e) => f(e, e === undefined)),
      MF: s => s.toUpperCase(),
      MG: (x0,x1) => new Intl.Segmenter(x0,x1),
      MH: (x0,x1) => x0.add(x1),
      MI: x0 => globalThis.Module_soloud._stop(x0),
      MJ: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1,x2) { return wasmFunction(f,arguments.length,x0,x1,x2) }),
      MK: x0 => x0.preventDefault(),
      ML: x0 => x0.name,
      MM: () => new XMLHttpRequest(),
      MN: x0 => x0.repeat,
      MO: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      MP: x0 => ({video: x0}),
      N: o => String(o),
      NB: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const getValue = dartInstance.exports.$wasmI16ArrayGet;
        for (let i = 0; i < length; i++) {
          jsArray[jsArrayOffset + i] = getValue(wasmArray, wasmArrayOffset + i);
        }
      },
      NC: (o, start, length) => new Uint8Array(o.buffer, o.byteOffset + start, length),
      ND: (x0,x1,x2) => x0.setAttribute(x1,x2),
      NE: (o, i) => o[i],
      NF: x0 => x0.pop(),
      NG: x0 => x0.Segmenter,
      NH: x0 => x0.data,
      NI: x0 => globalThis.Module_soloud._getIsValidVoiceHandle(x0),
      NJ: (x0,x1) => x0.forEach(x1),
      NK: x0 => x0.createRange(),
      NL: x0 => x0.repetitionCount,
      NM: (a, l) => a.length = l,
      NN: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      NO: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      NP: x0 => ({facingMode: x0}),
      O: o => o === undefined,
      OB: x0 => new Uint16Array(x0),
      OC: (o, start, length) => new Int8Array(o.buffer, o.byteOffset + start, length),
      OD: (x0,x1) => x0.closest(x1),
      OE: o => o.length,
      OF: x0 => x0.flags,
      OG: x0 => x0.buffer,
      OH: (x0,x1) => x0.removeAttribute(x1),
      OI: (x0,x1,x2,x3,x4,x5,x6,x7,x8) => globalThis.Module_soloud._setBufferStream(x0,x1,x2,x3,x4,x5,x6,x7,x8),
      OJ: x0 => x0.name,
      OK: (x0,x1) => x0.selectNode(x1),
      OL: x0 => x0.frameCount,
      OM: (a, l) => a.length = l,
      ON: (x0,x1) => x0.removeAttribute(x1),
      OO: (x0,x1) => { x0.onmessage = x1 },
      OP: x0 => x0.facingMode,
      P: (x0,x1) => x0.exec(x1),
      PB: x0 => new Int32Array(x0),
      PC: (x0,x1) => x0.querySelector(x1),
      PD: (ms, c) =>
      setTimeout(() => dartInstance.exports.$invokeCallback(c),ms),
      PE: o => {
        if (o === undefined) return 1;
        var type = typeof o;
        if (type === 'boolean') return 2;
        if (type === 'number') return 3;
        if (type === 'string') return 4;
        if (o instanceof Array) return 5;
        if (ArrayBuffer.isView(o)) {
          if (o instanceof Int8Array) return 6;
          if (o instanceof Uint8Array) return 7;
          if (o instanceof Uint8ClampedArray) return 8;
          if (o instanceof Int16Array) return 9;
          if (o instanceof Uint16Array) return 10;
          if (o instanceof Int32Array) return 11;
          if (o instanceof Uint32Array) return 12;
          if (o instanceof Float32Array) return 13;
          if (o instanceof Float64Array) return 14;
          if (o instanceof DataView) return 15;
        }
        if (o instanceof ArrayBuffer) return 16;
        // Feature check for `SharedArrayBuffer` before doing a type-check.
        if (globalThis.SharedArrayBuffer !== undefined &&
            o instanceof SharedArrayBuffer) {
            return 17;
        }
        if (o instanceof Promise) return 18;
        return 19;
      },
      PF: (a, s) => a.join(s),
      PG: x0 => x0.wasmMemory,
      PH: (x0,x1) => { x0.value = x1 },
      PI: (x0,x1,x2) => globalThis.Module_soloud._addAudioDataStream(x0,x1,x2),
      PJ: x0 => x0.statusText,
      PK: x0 => x0.getSelection(),
      PL: x0 => x0.selectedTrack,
      PM: x0 => x0.input,
      PN: x0 => x0.load(),
      PO: x0 => x0.port,
      PP: (x0,x1) => x0.querySelector(x1),
      Q: (x0,x1) => { x0.lastIndex = x1 },
      QB: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const getValue = dartInstance.exports.$wasmI32ArrayGet;
        for (let i = 0; i < length; i++) {
          jsArray[jsArrayOffset + i] = getValue(wasmArray, wasmArrayOffset + i);
        }
      },
      QC: (x0,x1) => x0.item(x1),
      QD: (handle) => clearTimeout(handle),
      QE: x0 => x0.language,
      QF: (x0,x1) => x0.error(x1),
      QG: () => globalThis.window._flutter_skwasmInstance,
      QH: (x0,x1) => { x0.value = x1 },
      QI: (x0,x1) => globalThis.Module_soloud._setPause(x0,x1),
      QJ: x0 => x0.url,
      QK: x0 => x0.removeAllRanges(),
      QL: x0 => x0.completed,
      QM: (o, p) => p in o,
      QN: (x0,x1) => { x0.loop = x1 },
      QO: x0 => x0.destination,
      QP: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      R: o => o,
      RB: x0 => new Uint32Array(x0),
      RC: x0 => x0.length,
      RD: x0 => x0.maxTouchPoints,
      RE: (x0,x1,x2,x3) => x0.register(x1,x2,x3),
      RF: () => globalThis.console,
      RG: () => new TextDecoder(),
      RH: x0 => x0.value,
      RI: x0 => globalThis.Module_soloud._getPause(x0),
      RJ: x0 => x0.status,
      RK: (x0,x1) => x0.addRange(x1),
      RL: x0 => x0.ready,
      RM: x0 => x0.groups,
      RN: (x0,x1) => { x0.volume = x1 },
      RO: (x0,x1) => x0.addModule(x1),
      RP: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      S: (s, m) => {
        try {
          return new RegExp(s, m);
        } catch (e) {
          return String(e);
        }
      },
      SB: x0 => new Float32Array(x0),
      SC: (x0,x1) => x0.querySelectorAll(x1),
      SD: x0 => x0.platform,
      SE: () => globalThis.window.FinalizationRegistry,
      SF: s => s.trimRight(),
      SG: (map, o, v) => map.set(o, v),
      SH: x0 => x0.selectionDirection,
      SI: o => o.byteLength,
      SJ: x0 => x0.getReader(),
      SK: () => globalThis.window,
      SL: x0 => x0.tracks,
      SM: () => globalThis.window.navigator.userAgent,
      SN: (x0,x1) => { x0.muted = x1 },
      SO: x0 => ({parameterData: x0}),
      SP: (x0,x1) => x0.appendChild(x1),
      T: o => o instanceof RegExp,
      TB: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const getValue = dartInstance.exports.$wasmF32ArrayGet;
        for (let i = 0; i < length; i++) {
          jsArray[jsArrayOffset + i] = getValue(wasmArray, wasmArrayOffset + i);
        }
      },
      TC: (x0,x1) => x0.getAttribute(x1),
      TD: s => new Date(s * 1000).getTimezoneOffset() * 60,
      TE: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      TF: x0 => x0.blur(),
      TG: (map, o) => map.get(o),
      TH: x0 => x0.selectionStart,
      TI: a => a.pop(),
      TJ: x0 => x0.read(),
      TK: (x0,x1) => { x0.innerText = x1 },
      TL: () => globalThis.window.ImageDecoder,
      TM: (o, p, v) => o[p] = v,
      TN: (x0,x1) => { x0.src = x1 },
      TO: (x0,x1,x2) => new AudioWorkletNode(x0,x1,x2),
      TP: x0 => x0.head,
      U: (string, times) => string.repeat(times),
      UB: x0 => new Float64Array(x0),
      UC: x0 => x0.remove(),
      UD: Date.now,
      UE: x0 => new window.FinalizationRegistry(x0),
      UF: x0 => x0.button,
      UG: () => new WeakMap(),
      UH: x0 => x0.selectionEnd,
      UI: (a, i) => a.splice(i, 1)[0],
      UJ: x0 => x0.value,
      UK: x0 => x0.offsetY,
      UL: x0 => x0.reload(),
      UM: (x0,x1) => { x0.height = x1 },
      UN: x0 => x0.message,
      UO: x0 => x0.audioWorklet,
      UP: (x0,x1) => { x0.onerror = x1 },
      V: o => o,
      VB: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const getValue = dartInstance.exports.$wasmF64ArrayGet;
        for (let i = 0; i < length; i++) {
          jsArray[jsArrayOffset + i] = getValue(wasmArray, wasmArrayOffset + i);
        }
      },
      VC: (x0,x1) => x0.appendChild(x1),
      VD: (x0,x1) => x0.contains(x1),
      VE: (x0,x1) => x0.unregister(x1),
      VF: (x0,x1) => x0.prepend(x1),
      VG: (d, digits) => d.toFixed(digits),
      VH: x0 => x0.value,
      VI: (handle) => clearInterval(handle),
      VJ: x0 => x0.done,
      VK: x0 => x0.offsetX,
      VL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      VM: (x0,x1) => { x0.width = x1 },
      VN: x0 => x0.code,
      VO: x0 => ({sampleRate: x0}),
      VP: (x0,x1) => { x0.onload = x1 },
      W: o => {
        if (o === undefined || o === null) return 0;
        if (typeof o === 'boolean') return 1;
        return 2;
      },
      WB: x0 => new ArrayBuffer(x0),
      WC: (x0,x1) => x0.append(x1),
      WD: (decoder, codeUnits) => decoder.decode(codeUnits),
      WE: x0 => x0.preventDefault(),
      WF: x0 => x0.parentElement,
      WG: x0 => x0.maxHeight,
      WH: x0 => x0.selectionDirection,
      WI: x0 => x0.close(),
      WJ: x0 => x0.cancel(),
      WK: x0 => x0.button,
      WL: (x0,x1,x2) => x0.addEventListener(x1,x2),
      WM: (x0,x1) => { x0.top = x1 },
      WN: x0 => x0.error,
      WO: x0 => new AudioContext(x0),
      WP: (x0,x1) => { x0.src = x1 },
      X: x0 => x0.dotAll,
      XB: (x0,x1,x2) => new Uint8Array(x0,x1,x2),
      XC: (x0,x1,x2,x3) => x0.setProperty(x1,x2,x3),
      XD: () => new TextDecoder("utf-8", {fatal: true}),
      XE: x0 => x0.parent,
      XF: x0 => x0.innerHeight,
      XG: x0 => x0.maxWidth,
      XH: x0 => x0.selectionStart,
      XI: (ms, c) =>
      setInterval(() => dartInstance.exports.$invokeCallback(c), ms),
      XJ: x0 => x0.body,
      XK: x0 => x0.classList,
      XL: x0 => new BroadcastChannel(x0),
      XM: (x0,x1) => { x0.left = x1 },
      XN: (x0,x1) => x0.start(x1),
      XO: () => new AudioContext(),
      XP: (x0,x1) => { x0.crossOrigin = x1 },
      Y: x0 => x0.unicode,
      YB: (x0,x1,x2) => new DataView(x0,x1,x2),
      YC: x0 => x0.style,
      YD: () => new TextDecoder("utf-8", {fatal: false}),
      YE: x0 => x0.timeStamp,
      YF: x0 => x0.innerWidth,
      YG: x0 => x0.minHeight,
      YH: x0 => x0.selectionEnd,
      YI: () => Date.now(),
      YJ: x0 => x0.headers,
      YK: (x0,x1) => { x0.height = x1 },
      YL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      YM: (x0,x1) => { x0.pointerEvents = x1 },
      YN: (x0,x1) => x0.end(x1),
      YO: x0 => x0.sampleRate,
      YP: (x0,x1) => { x0.lang = x1 },
      Z: x0 => x0.ignoreCase,
      ZB: (o, p) => o[p],
      ZC: x0 => x0.debugShowSemanticsNodes,
      ZD: (a, i, v) => a[i] = v,
      ZE: (x0,x1) => x0.hasAttribute(x1),
      ZF: x0 => x0.height,
      ZG: x0 => x0.minWidth,
      ZH: (x0,x1) => { x0.name = x1 },
      ZI: (x0,x1,x2) => ({body: x0,tag: x1,icon: x2}),
      ZJ: x0 => x0.signal,
      ZK: (x0,x1) => { x0.width = x1 },
      ZL: (x0,x1,x2) => x0.removeEventListener(x1,x2),
      ZM: (x0,x1) => { x0.visibility = x1 },
      ZN: x0 => x0.length,
      ZO: x0 => x0.getSettings(),
      ZP: (x0,x1) => { x0.type = x1 },
      a: x0 => x0.multiline,
      aB: (o) => new DataView(o.buffer, o.byteOffset, o.byteLength),
      aC: (x0,x1) => x0.warn(x1),
      aD: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const setValue = dartInstance.exports.$wasmI8ArraySet;
        for (let i = 0; i < length; i++) {
          setValue(wasmArray, wasmArrayOffset + i, jsArray[jsArrayOffset + i]);
        }
      },
      aE: x0 => x0.type,
      aF: x0 => x0.width,
      aG: Function.prototype.call.bind(DataView.prototype.getBigInt64),
      aH: (x0,x1) => { x0.placeholder = x1 },
      aI: (x0,x1) => new Notification(x0,x1),
      aJ: x0 => x0.debugSkipFontRetryDelay,
      aK: x0 => x0.style,
      aL: x0 => x0.close(),
      aM: (x0,x1,x2) => x0.setAttribute(x1,x2),
      aN: x0 => x0.buffered,
      aO: x0 => x0.geolocation,
      aP: (x0,x1) => { x0.defer = x1 },
      b: (exn) => {
        if (exn instanceof Error) {
          return exn.stack;
        } else {
          return null;
        }
      },
      bB: Function.prototype.call.bind(Object.getOwnPropertyDescriptor(DataView.prototype, 'byteLength').get),
      bC: x0 => x0.console,
      bD: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const setValue = dartInstance.exports.$wasmI16ArraySet;
        for (let i = 0; i < length; i++) {
          setValue(wasmArray, wasmArrayOffset + i, jsArray[jsArrayOffset + i]);
        }
      },
      bE: (x0,x1) => x0.getModifierState(x1),
      bF: x0 => x0.clientHeight,
      bG: Function.prototype.call.bind(DataView.prototype.setBigInt64),
      bH: (x0,x1) => { x0.autocomplete = x1 },
      bI: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      bJ: (x0,x1,x2) => x0.set(x1,x2),
      bK: x0 => x0.sheet,
      bL: x0 => x0.origin,
      bM: (x0,x1) => x0.append(x1),
      bN: x0 => x0.videoWidth,
      bO: x0 => x0.baseURI,
      bP: (x0,x1) => { x0.async = x1 },
      c: (c) =>
      queueMicrotask(() => dartInstance.exports.$invokeCallback(c)),
      cB: o => o.byteOffset,
      cC: () => globalThis.window,
      cD: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const setValue = dartInstance.exports.$wasmI32ArraySet;
        for (let i = 0; i < length; i++) {
          setValue(wasmArray, wasmArrayOffset + i, jsArray[jsArrayOffset + i]);
        }
      },
      cE: x0 => x0.buttons,
      cF: x0 => x0.clientWidth,
      cG: (o, start, length) => new BigInt64Array(o.buffer, o.byteOffset + start, length),
      cH: (x0,x1) => { x0.type = x1 },
      cI: (x0,x1) => { x0.onclick = x1 },
      cJ: x0 => x0.fontFallbackBaseUrl,
      cK: x0 => x0.head,
      cL: x0 => x0.origin,
      cM: x0 => x0.body,
      cN: x0 => x0.videoHeight,
      cO: x0 => x0.document,
      cP: x0 => x0.paused,
      d: (x0,x1) => x0.didCreateEngineInitializer(x1),
      dB: o => o.buffer,
      dC: (o, c) => o instanceof c,
      dD: (s) => +s,
      dE: x0 => x0.ctrlKey,
      dF: x0 => x0.isConnected,
      dG: x0 => globalThis.Module_soloud._malloc(x0),
      dH: (x0,x1) => { x0.name = x1 },
      dI: () => globalThis.Notification.permission,
      dJ: (x0,x1,x2) => x0.insertBefore(x1,x2),
      dK: () => globalThis.document,
      dL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      dM: (x0,x1) => { x0.borderRadius = x1 },
      dN: x0 => x0.duration,
      dO: (x0,x1) => x0.call(x1),
      dP: x0 => globalThis.Intl.supportedValuesOf(x0),
      e: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      eB: Function.prototype.call.bind(DataView.prototype.getUint8),
      eC: (x0,x1) => x0[x1],
      eD: s => {
        if (!/^\s*[+-]?(?:Infinity|NaN|(?:\.\d+|\d+(?:\.\d*)?)(?:[eE][+-]?\d+)?)\s*$/.test(s)) {
          return NaN;
        }
        return parseFloat(s);
      },
      eE: x0 => x0.getBoundingClientRect(),
      eF: x0 => x0.head,
      eG: (x0,x1,x2,x3,x4,x5,x6) => globalThis.Module_soloud._play(x0,x1,x2,x3,x4,x5,x6),
      eH: (x0,x1) => { x0.placeholder = x1 },
      eI: (a, i) => a.splice(i, 1),
      eJ: x0 => x0.id,
      eK: x0 => ({type: x0}),
      eL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      eM: (x0,x1) => { x0.overflow = x1 },
      eN: (x0,x1) => { x0.playsInline = x1 },
      eO: x0 => x0.reset,
      eP: () => globalThis.Intl.DateTimeFormat(),
      f: (wasmFunction,f) => finalizeWrapper(f, function() { return wasmFunction(f,arguments.length) }),
      fB: (b, o) => new DataView(b, o),
      fC: x0 => x0.length,
      fD: s => s.trim(),
      fE: x0 => x0.y,
      fF: (x0,x1) => { x0.content = x1 },
      fG: (x0,x1) => globalThis.Module_soloud.getValue(x0,x1),
      fH: (x0,x1) => { x0.scrollTop = x1 },
      fI: () => new XMLHttpRequest(),
      fJ: x0 => x0.offsetHeight,
      fK: (x0,x1) => new Blob(x0,x1),
      fL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      fM: (x0,x1) => { x0.zIndex = x1 },
      fN: (x0,x1) => { x0.controls = x1 },
      fO: x0 => x0.stopContinuousDecode,
      fP: x0 => x0.resolvedOptions(),
      g: (x0,x1) => ({initializeEngine: x0,autoStart: x1}),
      gB: (b, o, l) => new DataView(b, o, l),
      gC: (string, token) => string.split(token),
      gD: x0 => x0.classList,
      gE: x0 => x0.x,
      gF: (x0,x1) => { x0.name = x1 },
      gG: x0 => globalThis.Module_soloud._free(x0),
      gH: (x0,x1,x2) => x0.setSelectionRange(x1,x2),
      gI: (x0,x1) => { x0.responseType = x1 },
      gJ: x0 => x0.offsetWidth,
      gK: x0 => globalThis.URL.createObjectURL(x0),
      gL: (x0,x1) => x0.removeChild(x1),
      gM: (x0,x1) => { x0.position = x1 },
      gN: (x0,x1) => { x0.autoplay = x1 },
      gO: x0 => x0.stream,
      gP: x0 => x0.timeZone,
      h: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1) { return wasmFunction(f,arguments.length,x0,x1) }),
      hB: Function.prototype.call.bind(DataView.prototype.getFloat64),
      hC: o => o instanceof Array,
      hD: x0 => x0.relatedTarget,
      hE: x0 => x0.top,
      hF: (x0,x1) => x0.removeChild(x1),
      hG: () => globalThis.Module_soloud._isInited(),
      hH: (x0,x1,x2) => x0.setSelectionRange(x1,x2),
      hI: x0 => x0.hostname,
      hJ: x0 => x0.stopPropagation(),
      hK: x0 => x0.click(),
      hL: (o, a) => o + a,
      hM: (x0,x1) => { x0.id = x1 },
      hN: x0 => x0.currentTime,
      hO: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1) { return wasmFunction(f,arguments.length,x0,x1) }),
      hP: (x0,x1,x2,x3) => x0.decrypt(x1,x2,x3),
      i: x0 => new Promise(x0),
      iB: o => {
        if (o === null || o === undefined) return 0;
        if (o instanceof Float64Array) return 1;
        return 2;
      },
      iC: (a, i) => a[i],
      iD: x0 => x0.hasFocus(),
      iE: x0 => x0.left,
      iF: x0 => x0.firstChild,
      iG: x0 => globalThis.Module_soloud._disposeSound(x0),
      iH: s => {
        if (/[[\]{}()*+?.\\^$|]/.test(s)) {
            s = s.replace(/[[\]{}()*+?.\\^$|]/g, '\\$&');
        }
        return s;
      },
      iI: x0 => x0.port,
      iJ: x0 => x0.disabled,
      iK: x0 => globalThis.URL.revokeObjectURL(x0),
      iL: x0 => x0.children,
      iM: (x0,x1) => { x0.backgroundColor = x1 },
      iN: (x0,x1) => { x0.playbackRate = x1 },
      iO: (x0,x1,x2,x3) => x0.call(x1,x2,x3),
      iP: x0 => x0.subtle,
      j: (x0,x1,x2) => x0.call(x1,x2),
      jB: Function.prototype.call.bind(DataView.prototype.setFloat64),
      jC: a => a.length,
      jD: x0 => x0.shiftKey,
      jE: x0 => x0.scrollTop,
      jF: x0 => x0.viewConstraints,
      jG: (x0,x1,x2) => globalThis.Module_soloud.setValue(x0,x1,x2),
      jH: x0 => x0.keyCode,
      jI: x0 => x0.protocol,
      jJ: (x0,x1) => { x0.min = x1 },
      jK: (x0,x1) => { x0.download = x1 },
      jL: x0 => x0.firstChild,
      jM: (x0,x1) => { x0.border = x1 },
      jN: x0 => x0.pause(),
      jO: x0 => x0.text,
      jP: x0 => x0.crypto,
      k: (constructor, args) => {
        const factoryFunction = constructor.bind.apply(
            constructor, [null, ...args]);
        return new factoryFunction();
      },
      kB: (t, s) => t.set(s),
      kC: (x0,x1) => x0.test(x1),
      kD: x0 => x0.body,
      kE: x0 => x0.offsetTop,
      kF: x0 => x0.hostElement,
      kG: (x0,x1,x2,x3,x4) => globalThis.Module_soloud._loadMem(x0,x1,x2,x3,x4),
      kH: (x0,x1) => x0.scrollIntoView(x1),
      kI: x0 => x0.location,
      kJ: (x0,x1) => { x0.max = x1 },
      kK: (x0,x1) => { x0.href = x1 },
      kL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      kM: (x0,x1) => { x0.allow = x1 },
      kN: x0 => x0.play(),
      kO: x0 => x0.barcodeFormat,
      kP: x0 => x0.isSecureContext,
      l: x0 => new Array(x0),
      lB: Function.prototype.call.bind(DataView.prototype.setFloat32),
      lC: x0 => x0.userAgent,
      lD: x0 => x0.visibilityState,
      lE: x0 => x0.scrollLeft,
      lF: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      lG: () => globalThis.Module_soloud._getVisualizationEnabled(),
      lH: x0 => x0.multiViewEnabled,
      lI: () => globalThis.window,
      lJ: (x0,x1) => { x0.disabled = x1 },
      lK: (x0,x1) => x0.createElement(x1),
      lL: (x0,x1) => x0.item(x1),
      lM: (x0,x1) => { x0.allowFullscreen = x1 },
      lN: x0 => x0.message,
      lO: x0 => x0.rawBytes,
      lP: (x0,x1,x2,x3,x4,x5,x6,x7) => x0.unwrapKey(x1,x2,x3,x4,x5,x6,x7),
      m: o => [o],
      mB: Function.prototype.call.bind(DataView.prototype.getFloat32),
      mC: x0 => x0.navigator,
      mD: (x0,x1,x2) => x0.removeEventListener(x1,x2),
      mE: x0 => x0.offsetLeft,
      mF: x0 => ({runApp: x0}),
      mG: (x0,x1,x2,x3) => globalThis.Module_soloud._initEngine(x0,x1,x2,x3),
      mH: (x0,x1) => x0.replaceWith(x1),
      mI: (x0,x1,x2,x3) => x0.open(x1,x2,x3),
      mJ: (x0,x1) => { x0.scrollLeft = x1 },
      mK: () => globalThis.document,
      mL: () => new FileReader(),
      mM: (x0,x1) => { x0.tabIndex = x1 },
      mN: (x0,x1) => { x0.currentTime = x1 },
      mO: x0 => x0.y,
      mP: (x0,x1,x2,x3,x4,x5) => x0.importKey(x1,x2,x3,x4,x5),
      n: (o0, o1) => [o0, o1],
      nB: o => {
        if (o === null || o === undefined) return 0;
        if (o instanceof Float32Array) return 1;
        return 2;
      },
      nC: Function.prototype.call.bind(String.prototype.toLowerCase),
      nD: x0 => x0.disconnect(),
      nE: x0 => x0.offsetParent,
      nF: () => typeof dartUseDateNowForTicks !== "undefined",
      nG: () => globalThis.Module_soloud._disposeAllSound(),
      nH: (x0,x1) => { x0.className = x1 },
      nI: (x0,x1,x2) => x0.setRequestHeader(x1,x2),
      nJ: (x0,x1) => { x0.spellcheck = x1 },
      nK: (x0,x1,x2,x3) => x0.open(x1,x2,x3),
      nL: (x0,x1) => x0.readAsArrayBuffer(x1),
      nM: (x0,x1) => { x0.title = x1 },
      nN: x0 => x0.userAgent,
      nO: x0 => x0.x,
      nP: (x0,x1,x2,x3) => x0.generateKey(x1,x2,x3),
      o: (o0, o1, o2) => [o0, o1, o2],
      oB: Function.prototype.call.bind(DataView.prototype.getUint32),
      oC: Object.is,
      oD: x0 => new Intl.Locale(x0),
      oE: x0 => x0.offsetY,
      oF: () => Date.now(),
      oG: () => globalThis.Module_soloud._dispose(),
      oH: (x0,x1) => { x0.tabIndex = x1 },
      oI: (x0,x1) => x0.send(x1),
      oJ: (x0,x1) => { x0.disabled = x1 },
      oK: x0 => x0.naturalHeight,
      oL: x0 => x0.size,
      oM: (x0,x1) => { x0.src = x1 },
      oN: (x0,x1) => x0.getItem(x1),
      oO: x0 => x0.resultPoints,
      oP: (x0,x1,x2,x3,x4) => x0.wrapKey(x1,x2,x3,x4),
      p: (o0, o1, o2, o3) => [o0, o1, o2, o3],
      pB: o => {
        if (o === null || o === undefined) return 0;
        if (o instanceof Uint32Array) return 1;
        return 2;
      },
      pC: x0 => x0.vendor,
      pD: x0 => x0.region,
      pE: x0 => x0.offsetX,
      pF: () => 1000 * performance.now(),
      pG: () => globalThis.Module_soloud._createWorkerInWasm(),
      pH: (x0,x1) => { x0.action = x1 },
      pI: x0 => x0.abort(),
      pJ: (x0,x1) => x0.assign(x1),
      pK: x0 => x0.naturalWidth,
      pL: x0 => x0.name,
      pM: x0 => x0.remove(),
      pN: x0 => x0.localStorage,
      pO: x0 => x0.message,
      pP: (x0,x1,x2) => x0.exportKey(x1,x2),
      q: (x0,x1,x2) => { x0[x1] = x2 },
      qB: Function.prototype.call.bind(DataView.prototype.getInt32),
      qC: (x0,x1) => x0.createTextNode(x1),
      qD: x0 => x0.script,
      qE: (o, p, r) => o.replace(p, () => r),
      qF: (x0,x1) => x0.requestAnimationFrame(x1),
      qG: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      qH: (x0,x1) => { x0.method = x1 },
      qI: (x0,x1,x2,x3) => x0.removeEventListener(x1,x2,x3),
      qJ: (x0,x1,x2,x3) => x0.replaceState(x1,x2,x3),
      qK: (x0,x1) => { x0.pointerEvents = x1 },
      qL: x0 => x0.type,
      qM: x0 => x0.now(),
      qN: (x0,x1) => x0.key(x1),
      qO: x0 => x0.videoElement,
      qP: x0 => x0.sessionStorage,
      r: (o, p) => o[p],
      rB: o => {
        if (o === null || o === undefined) return 0;
        if (o instanceof Int32Array) return 1;
        return 2;
      },
      rC: (x0,x1) => { x0.id = x1 },
      rD: x0 => x0.language,
      rE: (o, p, r) => o.replaceAll(p, () => r),
      rF: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      rG: (x0,x1) => { x0.onmessage = x1 },
      rH: (x0,x1) => { x0.noValidate = x1 },
      rI: (x0,x1) => { x0.withCredentials = x1 },
      rJ: x0 => x0.state,
      rK: (x0,x1) => { x0.src = x1 },
      rL: x0 => x0.result,
      rM: x0 => x0.performance,
      rN: x0 => x0.length,
      rO: x0 => x0.decodeContinuously,
      rP: (x0,x1) => x0.getRandomValues(x1),
      s: () => globalThis,
      sB: o => o instanceof Uint16Array,
      sC: (x0,x1) => { x0.nonce = x1 },
      sD: x0 => x0.languages,
      sE: x0 => x0.deltaMode,
      sF: x0 => x0.now(),
      sG: o => {
        const proto = Object.getPrototypeOf(o);
        return proto === Object.prototype || proto === null;
      },
      sH: x0 => x0.click(),
      sI: (x0,x1,x2,x3) => x0.addEventListener(x1,x2,x3),
      sJ: x0 => x0.history,
      sK: x0 => x0.src,
      sL: x0 => x0.length,
      sM: () => globalThis.__neolabsBootStart,
      sN: (x0,x1,x2) => x0.setItem(x1,x2),
      sO: (x0,x1) => new ZXing.BrowserMultiFormatReader(x0,x1),
      sP: (x0,x1,x2,x3) => x0.encrypt(x1,x2,x3),
      t: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      tB: Function.prototype.call.bind(DataView.prototype.getUint16),
      tC: x0 => x0.nonce,
      tD: (x0,x1) => x0.observe(x1),
      tE: x0 => x0.deltaY,
      tF: x0 => x0.performance,
      tG: o => Object.keys(o),
      tH: (x0,x1) => x0.getElementsByClassName(x1),
      tI: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      tJ: x0 => x0.href,
      tK: x0 => x0.close(),
      tL: x0 => x0.files,
      tM: (x0,x1,x2,x3,x4,x5,x6,x7,x8,x9) => x0.drawImage(x1,x2,x3,x4,x5,x6,x7,x8,x9),
      tN: (x0,x1) => x0.removeItem(x1),
      tO: x0 => x0.getVideoTracks(),
      tP: x0 => x0.onLine,
      u: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      uB: o => o instanceof Int16Array,
      uC: () => globalThis.window.flutterConfiguration,
      uD: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1) { return wasmFunction(f,arguments.length,x0,x1) }),
      uE: x0 => x0.deltaX,
      uF: x0 => new Uint8Array(x0),
      uG: x0 => x0.data,
      uH: (x0,x1) => x0.dispatchEvent(x1),
      uI: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      uJ: x0 => x0.getRegistrations(),
      uK: x0 => x0.height,
      uL: (x0,x1) => { x0.display = x1 },
      uM: (x0,x1) => x0.getContext(x1),
      uN: x0 => x0.getAudioTracks(),
      uO: (x0,x1) => ({width: x0,height: x1}),
      uP: x0 => x0.extraAssets,
      v: (x0,x1) => ({addView: x0,removeView: x1}),
      vB: Function.prototype.call.bind(DataView.prototype.getInt16),
      vC: (x0,x1) => x0.attachShadow(x1),
      vD: x0 => new ResizeObserver(x0),
      vE: x0 => x0.wheelDeltaY,
      vF: (x0,x1,x2) => x0.slice(x1,x2),
      vG: () => globalThis.Module_soloud.wasmWorker,
      vH: (x0,x1) => x0.createEvent(x1),
      vI: (x0,x1) => x0.getResponseHeader(x1),
      vJ: x0 => x0.unregister(),
      vK: x0 => x0.width,
      vL: x0 => x0.style,
      vM: (x0,x1) => { x0.height = x1 },
      vN: x0 => x0.stop(),
      vO: (x0,x1,x2) => ({width: x0,height: x1,facingMode: x2}),
      vP: x0 => x0.fontManifest,
      w: (l, r) => l === r,
      wB: o => o instanceof Uint8ClampedArray,
      wC: (x0,x1) => x0.createElement(x1),
      wD: (x0,x1) => x0.getPropertyValue(x1),
      wE: x0 => x0.wheelDeltaX,
      wF: (x0,x1) => x0.decode(x1),
      wG: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const setValue = dartInstance.exports.$wasmF32ArraySet;
        for (let i = 0; i < length; i++) {
          setValue(wasmArray, wasmArrayOffset + i, jsArray[jsArrayOffset + i]);
        }
      },
      wH: (x0,x1,x2,x3) => x0.initEvent(x1,x2,x3),
      wI: x0 => x0.responseText,
      wJ: x0 => x0.keys(),
      wK: (x0,x1,x2,x3,x4,x5) => x0.createImageBitmap(x1,x2,x3,x4,x5),
      wL: (x0,x1) => { x0.accept = x1 },
      wM: (x0,x1) => { x0.width = x1 },
      wN: (x0,x1) => x0.removeTrack(x1),
      wO: x0 => x0.facingMode,
      wP: x0 => x0.assetManifest,
      x: x0 => x0.random(),
      xB: o => {
        if (o === null || o === undefined) return 0;
        if (o instanceof Uint8Array) return 1;
        return 2;
      },
      xC: x0 => x0.scale,
      xD: x0 => globalThis.parseFloat(x0),
      xE: x0 => x0.bottom,
      xF: (x0,x1) => x0.adoptText(x1),
      xG: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const setValue = dartInstance.exports.$wasmF64ArraySet;
        for (let i = 0; i < length; i++) {
          setValue(wasmArray, wasmArrayOffset + i, jsArray[jsArrayOffset + i]);
        }
      },
      xH: x0 => x0.readText(),
      xI: x0 => x0.status,
      xJ: (x0,x1) => x0.delete(x1),
      xK: (x0,x1) => x0.createImageBitmap(x1),
      xL: (x0,x1) => { x0.multiple = x1 },
      xM: (x0,x1) => x0.transferFromImageBitmap(x1),
      xN: x0 => x0.close(),
      xO: x0 => x0.height,
      xP: x0 => x0.buildConfig,
      y: () => globalThis.Math,
      yB: Function.prototype.call.bind(DataView.prototype.setInt32),
      yC: x0 => x0.visualViewport,
      yD: (x0,x1) => x0.getComputedStyle(x1),
      yE: x0 => x0.right,
      yF: x0 => x0.first(),
      yG: (o, offsetInBytes, lengthInBytes) => {
        var dst = new ArrayBuffer(lengthInBytes);
        new Uint8Array(dst).set(new Uint8Array(o, offsetInBytes, lengthInBytes));
        return new DataView(dst);
      },
      yH: x0 => x0.clipboard,
      yI: x0 => x0.readyState,
      yJ: (x0,x1) => x0.replace(x1),
      yK: x0 => new Blob(x0),
      yL: (x0,x1) => { x0.draggable = x1 },
      yM: x0 => x0.rasterEndMilliseconds,
      yN: (x0,x1) => x0.warn(x1),
      yO: x0 => x0.width,
      yP: x0 => x0.length,
      z: (x0,x1,x2,x3) => x0.addEventListener(x1,x2,x3),
      zB: Function.prototype.call.bind(DataView.prototype.setUint32),
      zC: x0 => x0.devicePixelRatio,
      zD: x0 => x0.documentElement,
      zE: x0 => x0.clientY,
      zF: x0 => x0.next(),
      zG: (a, s, e) => a.slice(s, e),
      zH: (x0,x1) => x0.writeText(x1),
      zI: (x0,x1) => { x0.timeout = x1 },
      zJ: x0 => x0.caches,
      zK: x0 => x0.close(),
      zL: (x0,x1) => { x0.type = x1 },
      zM: x0 => x0.rasterStartMilliseconds,
      zN: () => globalThis.console,
      zO: x0 => x0.facingMode,
      zP: x0 => x0.getReader(),

    };

    const baseImports = {
      _: dart2wasm,
      Math: Math,
      Date: Date,
      Object: Object,
      Array: Array,
      Reflect: Reflect,
      WebAssembly: {
        JSTag: WebAssembly.JSTag,
      },
      "": new Proxy({}, { get(_, prop) { return prop; } }),

    };

    

    dartInstance = await WebAssembly.instantiate(this.module, {
      ...baseImports,
      ...additionalImports,
      
    });

    return new InstantiatedApp(this, dartInstance);
  }
}

class InstantiatedApp {
  constructor(compiledApp, instantiatedModule) {
    this.compiledApp = compiledApp;
    this.instantiatedModule = instantiatedModule;
  }

  // Call the main function with the given arguments.
  invokeMain(...args) {
    this.instantiatedModule.exports.$invokeMain(args);
  }
}
