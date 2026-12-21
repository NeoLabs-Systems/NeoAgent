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
      AH: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const setValue = dartInstance.exports.$wasmF64ArraySet;
        for (let i = 0; i < length; i++) {
          setValue(wasmArray, wasmArrayOffset + i, jsArray[jsArrayOffset + i]);
        }
      },
      AI: x0 => x0.readText(),
      AJ: x0 => new WebSocket(x0),
      AK: x0 => x0.active,
      AL: (x0,x1) => x0.createImageBitmap(x1),
      AM: (x0,x1) => { x0.multiple = x1 },
      AN: (x0,x1) => x0.transferFromImageBitmap(x1),
      AO: x0 => x0.close(),
      AP: x0 => x0.width,
      AQ: x0 => x0.length,
      B: s => printToConsole(s),
      BB: () => globalThis.document,
      BC: Function.prototype.call.bind(DataView.prototype.setUint16),
      BD: x0 => x0.width,
      BE: (x0,x1) => x0.get(x1),
      BF: x0 => x0.changedTouches,
      BG: (x0,x1) => new Intl.v8BreakIterator(x0,x1),
      BH: (o, offsetInBytes, lengthInBytes) => {
        var dst = new ArrayBuffer(lengthInBytes);
        new Uint8Array(dst).set(new Uint8Array(o, offsetInBytes, lengthInBytes));
        return new DataView(dst);
      },
      BI: x0 => x0.clipboard,
      BJ: (x0,x1) => new WebSocket(x0,x1),
      BK: x0 => x0.scope,
      BL: x0 => new Blob(x0),
      BM: (x0,x1) => { x0.draggable = x1 },
      BN: x0 => x0.rasterEndMilliseconds,
      BO: (x0,x1) => x0.warn(x1),
      BP: x0 => x0.facingMode,
      BQ: x0 => x0.getReader(),
      C: Function.prototype.call.bind(Number.prototype.toString),
      CB: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      CC: Function.prototype.call.bind(DataView.prototype.setUint8),
      CD: x0 => x0.screen,
      CE: (o, p) => p in o,
      CF: x0 => x0.key,
      CG: x0 => x0.v8BreakIterator,
      CH: (a, s, e) => a.slice(s, e),
      CI: (x0,x1) => x0.writeText(x1),
      CJ: (x0,x1) => { x0.binaryType = x1 },
      CK: x0 => x0.serviceWorker,
      CL: x0 => x0.close(),
      CM: (x0,x1) => { x0.type = x1 },
      CN: x0 => x0.rasterStartMilliseconds,
      CO: () => globalThis.console,
      CP: x0 => x0.attachStreamToVideo,
      CQ: x0 => x0.value,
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
      DH: (x0,x1,x2,x3) => x0.pushState(x1,x2,x3),
      DI: x0 => x0.unlock(),
      DJ: x0 => x0.binaryType,
      DK: x0 => x0.navigator,
      DL: x0 => x0.naturalHeight,
      DM: (x0,x1) => x0.getRandomValues(x1),
      DN: x0 => x0.imageBitmaps,
      DO: x0 => x0.state,
      DP: () => new Map(),
      DQ: x0 => x0.done,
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
      EH: x0 => x0.history,
      EI: (x0,x1) => x0.lock(x1),
      EJ: x0 => x0.close(),
      EK: x0 => x0.baseURI,
      EL: x0 => x0.naturalWidth,
      EM: () => globalThis.crypto,
      EN: x0 => x0.canvasKitMaximumSurfaces,
      EO: x0 => ({name: x0}),
      EP: (x0,x1,x2) => x0.set(x1,x2),
      EQ: x0 => x0.read(),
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
      FH: x0 => x0.search,
      FI: x0 => x0.orientation,
      FJ: (x0,x1) => x0.send(x1),
      FK: () => globalThis.document,
      FL: (x0,x1) => { x0.src = x1 },
      FM: l => new DataView(new ArrayBuffer(l)),
      FN: x0 => x0.nextSibling,
      FO: (x0,x1) => x0.query(x1),
      FP: x0 => x0.label,
      FQ: x0 => x0.body,
      G: s => JSON.stringify(s),
      GB: () => [],
      GC: (o, start, length) => new Float64Array(o.buffer, o.byteOffset + start, length),
      GD: x0 => x0.activeElement,
      GE: (x0,x1) => x0.matchMedia(x1),
      GF: x0 => x0.tiltY,
      GG: x0 => x0.next(),
      GH: x0 => x0.location,
      GI: (x0,x1) => x0.querySelector(x1),
      GJ: () => {
        // On browsers return `globalThis.location.href`
        if (globalThis.location != null) {
          return globalThis.location.href;
        }
        return null;
      },
      GK: x0 => new WeakRef(x0),
      GL: x0 => x0.displayHeight,
      GM: x0 => x0.decode(),
      GN: (x0,x1) => x0.debug(x1),
      GO: x0 => ({audio: x0}),
      GP: (x0,x1) => { x0.transform = x1 },
      GQ: (x0,x1) => new OffscreenCanvas(x0,x1),
      H: Function.prototype.call.bind(Number.prototype.toString),
      HB: (a, i) => a.push(i),
      HC: (o, start, length) => new Float32Array(o.buffer, o.byteOffset + start, length),
      HD: x0 => x0.parentNode,
      HE: x0 => x0.matches,
      HF: x0 => x0.tiltX,
      HG: x0 => x0.value,
      HH: x0 => x0.pathname,
      HI: (x0,x1) => { x0.title = x1 },
      HJ: () => {
        return typeof process != "undefined" &&
               Object.prototype.toString.call(process) == "[object process]" &&
               process.platform == "win32"
      },
      HK: x0 => x0.deref(),
      HL: x0 => x0.displayWidth,
      HM: (x0,x1,x2,x3) => x0.open(x1,x2,x3),
      HN: x0 => x0.hostElement,
      HO: (x0,x1) => x0.getUserMedia(x1),
      HP: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      HQ: x0 => x0.assetBase,
      I: Function.prototype.call.bind(String.prototype.indexOf),
      IB: x0 => new Int8Array(x0),
      IC: (o, start, length) => new Uint32Array(o.buffer, o.byteOffset + start, length),
      ID: x0 => x0.tagName,
      IE: o => typeof o === 'function' && o[jsWrappedDartFunctionSymbol] === true,
      IF: x0 => x0.pointerType,
      IG: x0 => x0.done,
      IH: (x0,x1,x2,x3) => x0.replaceState(x1,x2,x3),
      II: (x0,x1) => x0.vibrate(x1),
      IJ: () => new AbortController(),
      IK: () => globalThis.WeakRef,
      IL: x0 => x0.duration,
      IM: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      IN: x0 => x0.location,
      IO: (o,s,v) => o[s] = v,
      IP: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      IQ: x0 => x0.loader,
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
      JH: x0 => x0.state,
      JI: x0 => x0.arrayBuffer(),
      JJ: (x0,x1,x2,x3,x4,x5) => ({method: x0,headers: x1,body: x2,credentials: x3,redirect: x4,signal: x5}),
      JK: x0 => x0.abort(),
      JL: (x0,x1) => ({frameIndex: x0,completeFramesOnly: x1}),
      JM: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      JN: (x0,x1) => x0.getModifierState(x1),
      JO: () => Symbol("jsBoxedDartObjectProperty"),
      JP: (x0,x1) => { x0.onpause = x1 },
      JQ: () => globalThis._flutter,
      K: o => o,
      KB: x0 => new Uint8Array(x0),
      KC: (o, start, length) => new Uint16Array(o.buffer, o.byteOffset + start, length),
      KD: x0 => x0.clientY,
      KE: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      KF: x0 => x0.getCoalescedEvents(),
      KG: x0 => x0.iterator,
      KH: x0 => x0.hash,
      KI: o => {
        if (o === null || o === undefined) return 0;
        if (o instanceof ArrayBuffer) return 1;
        if (globalThis.SharedArrayBuffer !== undefined &&
            o instanceof SharedArrayBuffer) {
          return 2;
        }
        return 3;
      },
      KJ: (x0,x1) => globalThis.fetch(x0,x1),
      KK: (x0,x1) => x0.createElement(x1),
      KL: (x0,x1) => x0.decode(x1),
      KM: x0 => x0.send(),
      KN: x0 => x0.metaKey,
      KO: x0 => x0.mediaDevices,
      KP: (x0,x1) => { x0.onplay = x1 },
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
      LH: x0 => x0.state,
      LI: x0 => x0.status,
      LJ: (x0,x1) => x0.get(x1),
      LK: (x0,x1) => x0.append(x1),
      LL: x0 => x0.image,
      LM: x0 => x0.status,
      LN: x0 => x0.altKey,
      LO: x0 => x0.state,
      LP: (x0,x1) => { x0.transformOrigin = x1 },
      M: x0 => x0.index,
      MB: x0 => new Int16Array(x0),
      MC: (o, start, length) => new Uint8ClampedArray(o.buffer, o.byteOffset + start, length),
      MD: (x0,x1,x2) => x0.addEventListener(x1,x2),
      ME: (p, s, f) => p.then(s, (e) => f(e, e === undefined)),
      MF: s => s.toUpperCase(),
      MG: (x0,x1) => new Intl.Segmenter(x0,x1),
      MH: (x0,x1) => x0.go(x1),
      MI: (x0,x1) => x0.fetch(x1),
      MJ: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1,x2) { return wasmFunction(f,arguments.length,x0,x1,x2) }),
      MK: (x0,x1,x2) => x0.insertRule(x1,x2),
      ML: x0 => x0.close(),
      MM: x0 => x0.response,
      MN: x0 => x0.ctrlKey,
      MO: x0 => x0.permissions,
      MP: (x0,x1) => { x0.objectFit = x1 },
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
      NH: (x0,x1) => x0.querySelectorAll(x1),
      NI: x0 => x0.content,
      NJ: (x0,x1) => x0.forEach(x1),
      NK: (x0,x1) => x0.add(x1),
      NL: (x0,x1,x2,x3,x4) => ({type: x0,data: x1,premultiplyAlpha: x2,colorSpaceConversion: x3,preferAnimation: x4}),
      NM: (x0,x1,x2) => x0.setRequestHeader(x1,x2),
      NN: x0 => x0.isComposing,
      NO: (x0,x1) => x0.createMediaStreamSource(x1),
      NP: x0 => x0.getSupportedConstraints(),
      O: o => o === undefined,
      OB: x0 => new Uint16Array(x0),
      OC: (o, start, length) => new Int8Array(o.buffer, o.byteOffset + start, length),
      OD: (x0,x1) => x0.closest(x1),
      OE: o => o.length,
      OF: x0 => x0.flags,
      OG: x0 => x0.buffer,
      OH: (x0,x1) => x0.removeProperty(x1),
      OI: x0 => x0.document,
      OJ: x0 => x0.name,
      OK: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      OL: x0 => new window.ImageDecoder(x0),
      OM: (x0,x1) => { x0.responseType = x1 },
      ON: x0 => x0.code,
      OO: (x0,x1) => x0.connect(x1),
      OP: x0 => ({video: x0}),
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
      PH: (x0,x1) => x0.add(x1),
      PI: x0 => globalThis.Module_soloud._stop(x0),
      PJ: x0 => x0.statusText,
      PK: (x0,x1,x2) => x0.addEventListener(x1,x2),
      PL: x0 => x0.name,
      PM: () => new XMLHttpRequest(),
      PN: x0 => x0.repeat,
      PO: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      PP: x0 => ({facingMode: x0}),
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
      QH: x0 => x0.data,
      QI: x0 => globalThis.Module_soloud._getIsValidVoiceHandle(x0),
      QJ: x0 => x0.url,
      QK: x0 => x0.preventDefault(),
      QL: x0 => x0.repetitionCount,
      QM: (a, l) => a.length = l,
      QN: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      QO: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      QP: x0 => x0.facingMode,
      R: o => o,
      RB: x0 => new Uint32Array(x0),
      RC: x0 => x0.length,
      RD: x0 => x0.maxTouchPoints,
      RE: (x0,x1,x2,x3) => x0.register(x1,x2,x3),
      RF: () => globalThis.console,
      RG: () => new TextDecoder(),
      RH: (x0,x1) => x0.removeAttribute(x1),
      RI: (x0,x1,x2,x3,x4,x5,x6,x7,x8) => globalThis.Module_soloud._setBufferStream(x0,x1,x2,x3,x4,x5,x6,x7,x8),
      RJ: x0 => x0.status,
      RK: x0 => x0.createRange(),
      RL: x0 => x0.frameCount,
      RM: (a, l) => a.length = l,
      RN: (x0,x1) => x0.removeAttribute(x1),
      RO: (x0,x1) => { x0.onmessage = x1 },
      RP: (x0,x1) => x0.querySelector(x1),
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
      SH: (x0,x1) => { x0.value = x1 },
      SI: (x0,x1,x2) => globalThis.Module_soloud._addAudioDataStream(x0,x1,x2),
      SJ: x0 => x0.getReader(),
      SK: (x0,x1) => x0.selectNode(x1),
      SL: x0 => x0.selectedTrack,
      SM: x0 => x0.input,
      SN: x0 => x0.load(),
      SO: x0 => x0.port,
      SP: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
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
      TH: (x0,x1) => { x0.value = x1 },
      TI: (x0,x1) => globalThis.Module_soloud._setPause(x0,x1),
      TJ: x0 => x0.read(),
      TK: x0 => x0.getSelection(),
      TL: x0 => x0.completed,
      TM: (o, p) => p in o,
      TN: (x0,x1) => { x0.loop = x1 },
      TO: x0 => x0.destination,
      TP: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      U: (string, times) => string.repeat(times),
      UB: x0 => new Float64Array(x0),
      UC: x0 => x0.remove(),
      UD: Date.now,
      UE: x0 => new window.FinalizationRegistry(x0),
      UF: x0 => x0.button,
      UG: () => new WeakMap(),
      UH: x0 => x0.value,
      UI: x0 => globalThis.Module_soloud._getPause(x0),
      UJ: x0 => x0.value,
      UK: x0 => x0.removeAllRanges(),
      UL: x0 => x0.ready,
      UM: x0 => x0.groups,
      UN: (x0,x1) => { x0.volume = x1 },
      UO: (x0,x1) => x0.addModule(x1),
      UP: (x0,x1) => x0.appendChild(x1),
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
      VH: x0 => x0.selectionDirection,
      VI: o => o.byteLength,
      VJ: x0 => x0.done,
      VK: (x0,x1) => x0.addRange(x1),
      VL: x0 => x0.tracks,
      VM: () => globalThis.window.navigator.userAgent,
      VN: (x0,x1) => { x0.muted = x1 },
      VO: x0 => ({parameterData: x0}),
      VP: x0 => x0.head,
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
      WH: x0 => x0.selectionStart,
      WI: a => a.pop(),
      WJ: x0 => x0.cancel(),
      WK: () => globalThis.window,
      WL: () => globalThis.window.ImageDecoder,
      WM: (o, p, v) => o[p] = v,
      WN: (x0,x1) => { x0.src = x1 },
      WO: (x0,x1,x2) => new AudioWorkletNode(x0,x1,x2),
      WP: (x0,x1) => { x0.onerror = x1 },
      X: x0 => x0.dotAll,
      XB: (x0,x1,x2) => new Uint8Array(x0,x1,x2),
      XC: (x0,x1,x2,x3) => x0.setProperty(x1,x2,x3),
      XD: () => new TextDecoder("utf-8", {fatal: true}),
      XE: x0 => x0.parent,
      XF: x0 => x0.innerHeight,
      XG: x0 => x0.maxWidth,
      XH: x0 => x0.selectionEnd,
      XI: (a, i) => a.splice(i, 1)[0],
      XJ: x0 => x0.body,
      XK: (x0,x1) => { x0.innerText = x1 },
      XL: x0 => x0.reload(),
      XM: (x0,x1) => { x0.height = x1 },
      XN: x0 => x0.message,
      XO: x0 => x0.audioWorklet,
      XP: (x0,x1) => { x0.onload = x1 },
      Y: x0 => x0.unicode,
      YB: (x0,x1,x2) => new DataView(x0,x1,x2),
      YC: x0 => x0.style,
      YD: () => new TextDecoder("utf-8", {fatal: false}),
      YE: x0 => x0.timeStamp,
      YF: x0 => x0.innerWidth,
      YG: x0 => x0.minHeight,
      YH: x0 => x0.value,
      YI: x0 => x0.close(),
      YJ: x0 => x0.headers,
      YK: x0 => x0.offsetY,
      YL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      YM: (x0,x1) => { x0.width = x1 },
      YN: x0 => x0.code,
      YO: x0 => ({sampleRate: x0}),
      YP: (x0,x1) => { x0.src = x1 },
      Z: x0 => x0.ignoreCase,
      ZB: (o, p) => o[p],
      ZC: x0 => x0.debugShowSemanticsNodes,
      ZD: (a, i, v) => a[i] = v,
      ZE: (x0,x1) => x0.hasAttribute(x1),
      ZF: x0 => x0.height,
      ZG: x0 => x0.minWidth,
      ZH: x0 => x0.selectionDirection,
      ZI: (x0,x1,x2) => ({body: x0,tag: x1,icon: x2}),
      ZJ: x0 => x0.signal,
      ZK: x0 => x0.offsetX,
      ZL: (x0,x1,x2) => x0.addEventListener(x1,x2),
      ZM: (x0,x1) => { x0.top = x1 },
      ZN: x0 => x0.error,
      ZO: x0 => new AudioContext(x0),
      ZP: (x0,x1) => { x0.crossOrigin = x1 },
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
      aH: x0 => x0.selectionStart,
      aI: (x0,x1) => new Notification(x0,x1),
      aJ: x0 => x0.debugSkipFontRetryDelay,
      aK: x0 => x0.button,
      aL: x0 => new BroadcastChannel(x0),
      aM: (x0,x1) => { x0.left = x1 },
      aN: (x0,x1) => x0.start(x1),
      aO: () => new AudioContext(),
      aP: (x0,x1) => { x0.lang = x1 },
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
      bH: x0 => x0.selectionEnd,
      bI: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      bJ: (x0,x1,x2) => x0.set(x1,x2),
      bK: x0 => x0.classList,
      bL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      bM: (x0,x1) => { x0.pointerEvents = x1 },
      bN: (x0,x1) => x0.end(x1),
      bO: x0 => x0.sampleRate,
      bP: (x0,x1) => { x0.type = x1 },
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
      cH: (x0,x1) => { x0.name = x1 },
      cI: (x0,x1) => { x0.onclick = x1 },
      cJ: x0 => x0.fontFallbackBaseUrl,
      cK: (x0,x1) => { x0.height = x1 },
      cL: (x0,x1,x2) => x0.removeEventListener(x1,x2),
      cM: (x0,x1) => { x0.visibility = x1 },
      cN: x0 => x0.length,
      cO: x0 => x0.getSettings(),
      cP: (x0,x1) => { x0.defer = x1 },
      d: (x0,x1) => x0.didCreateEngineInitializer(x1),
      dB: o => o.buffer,
      dC: (o, c) => o instanceof c,
      dD: (s) => +s,
      dE: x0 => x0.ctrlKey,
      dF: x0 => x0.isConnected,
      dG: (ms, c) =>
      setInterval(() => dartInstance.exports.$invokeCallback(c), ms),
      dH: (x0,x1) => { x0.placeholder = x1 },
      dI: () => globalThis.Notification.permission,
      dJ: (x0,x1,x2) => x0.insertBefore(x1,x2),
      dK: (x0,x1) => { x0.width = x1 },
      dL: x0 => x0.close(),
      dM: (x0,x1,x2) => x0.setAttribute(x1,x2),
      dN: x0 => x0.buffered,
      dO: x0 => x0.geolocation,
      dP: (x0,x1) => { x0.async = x1 },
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
      eG: () => Date.now(),
      eH: (x0,x1) => { x0.autocomplete = x1 },
      eI: (a, i) => a.splice(i, 1),
      eJ: x0 => x0.id,
      eK: x0 => x0.style,
      eL: x0 => x0.origin,
      eM: (x0,x1) => x0.append(x1),
      eN: x0 => x0.videoWidth,
      eO: x0 => x0.document,
      eP: x0 => x0.paused,
      f: (wasmFunction,f) => finalizeWrapper(f, function() { return wasmFunction(f,arguments.length) }),
      fB: (b, o) => new DataView(b, o),
      fC: x0 => x0.length,
      fD: s => s.trim(),
      fE: x0 => x0.y,
      fF: (x0,x1) => { x0.content = x1 },
      fG: (handle) => clearInterval(handle),
      fH: (x0,x1) => { x0.type = x1 },
      fI: () => new XMLHttpRequest(),
      fJ: x0 => x0.offsetHeight,
      fK: x0 => x0.sheet,
      fL: x0 => x0.origin,
      fM: x0 => x0.body,
      fN: x0 => x0.videoHeight,
      fO: (x0,x1) => x0.call(x1),
      fP: x0 => globalThis.Intl.supportedValuesOf(x0),
      g: (x0,x1) => ({initializeEngine: x0,autoStart: x1}),
      gB: (b, o, l) => new DataView(b, o, l),
      gC: (string, token) => string.split(token),
      gD: x0 => x0.classList,
      gE: x0 => x0.x,
      gF: (x0,x1) => { x0.name = x1 },
      gG: x0 => globalThis.Module_soloud._malloc(x0),
      gH: (x0,x1) => { x0.name = x1 },
      gI: (x0,x1) => { x0.responseType = x1 },
      gJ: x0 => x0.offsetWidth,
      gK: x0 => x0.head,
      gL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      gM: (x0,x1) => { x0.borderRadius = x1 },
      gN: x0 => x0.duration,
      gO: x0 => x0.reset,
      gP: () => globalThis.Intl.DateTimeFormat(),
      h: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1) { return wasmFunction(f,arguments.length,x0,x1) }),
      hB: Function.prototype.call.bind(DataView.prototype.getFloat64),
      hC: o => o instanceof Array,
      hD: x0 => x0.relatedTarget,
      hE: x0 => x0.top,
      hF: (x0,x1) => x0.removeChild(x1),
      hG: (x0,x1,x2,x3,x4,x5,x6) => globalThis.Module_soloud._play(x0,x1,x2,x3,x4,x5,x6),
      hH: (x0,x1) => { x0.placeholder = x1 },
      hI: x0 => x0.hostname,
      hJ: x0 => x0.stopPropagation(),
      hK: () => globalThis.document,
      hL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      hM: (x0,x1) => { x0.overflow = x1 },
      hN: (x0,x1) => { x0.playsInline = x1 },
      hO: x0 => x0.stopContinuousDecode,
      hP: x0 => x0.resolvedOptions(),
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
      iG: (x0,x1) => globalThis.Module_soloud.getValue(x0,x1),
      iH: (x0,x1) => { x0.scrollTop = x1 },
      iI: x0 => x0.port,
      iJ: x0 => x0.disabled,
      iK: x0 => ({type: x0}),
      iL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      iM: (x0,x1) => { x0.zIndex = x1 },
      iN: (x0,x1) => { x0.controls = x1 },
      iO: x0 => x0.stream,
      iP: x0 => x0.timeZone,
      j: (x0,x1,x2) => x0.call(x1,x2),
      jB: Function.prototype.call.bind(DataView.prototype.setFloat64),
      jC: a => a.length,
      jD: x0 => x0.shiftKey,
      jE: x0 => x0.scrollTop,
      jF: x0 => x0.viewConstraints,
      jG: x0 => globalThis.Module_soloud._free(x0),
      jH: (x0,x1,x2) => x0.setSelectionRange(x1,x2),
      jI: x0 => x0.protocol,
      jJ: (x0,x1) => { x0.min = x1 },
      jK: (x0,x1) => new Blob(x0,x1),
      jL: (x0,x1) => x0.removeChild(x1),
      jM: (x0,x1) => { x0.position = x1 },
      jN: (x0,x1) => { x0.autoplay = x1 },
      jO: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1) { return wasmFunction(f,arguments.length,x0,x1) }),
      jP: (x0,x1,x2,x3) => x0.decrypt(x1,x2,x3),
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
      kG: () => globalThis.Module_soloud._isInited(),
      kH: (x0,x1,x2) => x0.setSelectionRange(x1,x2),
      kI: x0 => x0.location,
      kJ: (x0,x1) => { x0.max = x1 },
      kK: x0 => globalThis.URL.createObjectURL(x0),
      kL: (o, a) => o + a,
      kM: (x0,x1) => { x0.id = x1 },
      kN: x0 => x0.currentTime,
      kO: (x0,x1,x2,x3) => x0.call(x1,x2,x3),
      kP: x0 => x0.subtle,
      l: x0 => new Array(x0),
      lB: Function.prototype.call.bind(DataView.prototype.setFloat32),
      lC: x0 => x0.userAgent,
      lD: x0 => x0.visibilityState,
      lE: x0 => x0.scrollLeft,
      lF: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      lG: x0 => globalThis.Module_soloud._disposeSound(x0),
      lH: s => {
        if (/[[\]{}()*+?.\\^$|]/.test(s)) {
            s = s.replace(/[[\]{}()*+?.\\^$|]/g, '\\$&');
        }
        return s;
      },
      lI: () => globalThis.window,
      lJ: (x0,x1) => { x0.disabled = x1 },
      lK: x0 => x0.click(),
      lL: x0 => x0.children,
      lM: (x0,x1) => { x0.backgroundColor = x1 },
      lN: (x0,x1) => { x0.playbackRate = x1 },
      lO: x0 => x0.text,
      lP: x0 => x0.crypto,
      m: o => [o],
      mB: Function.prototype.call.bind(DataView.prototype.getFloat32),
      mC: x0 => x0.navigator,
      mD: (x0,x1,x2) => x0.removeEventListener(x1,x2),
      mE: x0 => x0.offsetLeft,
      mF: x0 => ({runApp: x0}),
      mG: (x0,x1,x2) => globalThis.Module_soloud.setValue(x0,x1,x2),
      mH: x0 => x0.keyCode,
      mI: (x0,x1,x2,x3) => x0.open(x1,x2,x3),
      mJ: (x0,x1) => { x0.scrollLeft = x1 },
      mK: x0 => globalThis.URL.revokeObjectURL(x0),
      mL: x0 => x0.firstChild,
      mM: (x0,x1) => { x0.border = x1 },
      mN: x0 => x0.pause(),
      mO: x0 => x0.barcodeFormat,
      mP: x0 => x0.isSecureContext,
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
      nG: (x0,x1,x2,x3,x4) => globalThis.Module_soloud._loadMem(x0,x1,x2,x3,x4),
      nH: (x0,x1) => x0.scrollIntoView(x1),
      nI: (x0,x1,x2) => x0.setRequestHeader(x1,x2),
      nJ: (x0,x1) => { x0.spellcheck = x1 },
      nK: (x0,x1) => { x0.download = x1 },
      nL: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      nM: (x0,x1) => { x0.allow = x1 },
      nN: x0 => x0.play(),
      nO: x0 => x0.rawBytes,
      nP: (x0,x1,x2,x3,x4,x5,x6,x7) => x0.unwrapKey(x1,x2,x3,x4,x5,x6,x7),
      o: (o0, o1, o2) => [o0, o1, o2],
      oB: Function.prototype.call.bind(DataView.prototype.getUint32),
      oC: Object.is,
      oD: x0 => new Intl.Locale(x0),
      oE: x0 => x0.offsetY,
      oF: () => Date.now(),
      oG: () => globalThis.Module_soloud._getVisualizationEnabled(),
      oH: x0 => x0.multiViewEnabled,
      oI: (x0,x1) => x0.send(x1),
      oJ: (x0,x1) => { x0.disabled = x1 },
      oK: (x0,x1) => { x0.href = x1 },
      oL: (x0,x1) => x0.item(x1),
      oM: (x0,x1) => { x0.allowFullscreen = x1 },
      oN: x0 => x0.message,
      oO: x0 => x0.y,
      oP: (x0,x1,x2,x3,x4,x5) => x0.importKey(x1,x2,x3,x4,x5),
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
      pG: (x0,x1,x2,x3) => globalThis.Module_soloud._initEngine(x0,x1,x2,x3),
      pH: (x0,x1) => x0.replaceWith(x1),
      pI: x0 => x0.abort(),
      pJ: (x0,x1) => x0.assign(x1),
      pK: (x0,x1) => x0.createElement(x1),
      pL: () => new FileReader(),
      pM: (x0,x1) => { x0.tabIndex = x1 },
      pN: (x0,x1) => { x0.currentTime = x1 },
      pO: x0 => x0.x,
      pP: (x0,x1,x2,x3) => x0.generateKey(x1,x2,x3),
      q: (x0,x1,x2) => { x0[x1] = x2 },
      qB: Function.prototype.call.bind(DataView.prototype.getInt32),
      qC: (x0,x1) => x0.createTextNode(x1),
      qD: x0 => x0.script,
      qE: (o, p, r) => o.replace(p, () => r),
      qF: (x0,x1) => x0.requestAnimationFrame(x1),
      qG: () => globalThis.Module_soloud._disposeAllSound(),
      qH: (x0,x1) => { x0.className = x1 },
      qI: (x0,x1,x2,x3) => x0.removeEventListener(x1,x2,x3),
      qJ: (x0,x1,x2,x3) => x0.replaceState(x1,x2,x3),
      qK: (x0,x1,x2,x3) => x0.open(x1,x2,x3),
      qL: (x0,x1) => x0.readAsArrayBuffer(x1),
      qM: (x0,x1) => { x0.title = x1 },
      qN: x0 => x0.userAgent,
      qO: x0 => x0.resultPoints,
      qP: (x0,x1,x2,x3,x4) => x0.wrapKey(x1,x2,x3,x4),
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
      rG: () => globalThis.Module_soloud._dispose(),
      rH: (x0,x1) => { x0.tabIndex = x1 },
      rI: (x0,x1) => { x0.withCredentials = x1 },
      rJ: x0 => x0.state,
      rK: x0 => x0.naturalHeight,
      rL: x0 => x0.size,
      rM: (x0,x1) => { x0.src = x1 },
      rN: (x0,x1) => x0.getItem(x1),
      rO: x0 => x0.message,
      rP: (x0,x1,x2) => x0.exportKey(x1,x2),
      s: () => globalThis,
      sB: o => o instanceof Uint16Array,
      sC: (x0,x1) => { x0.nonce = x1 },
      sD: x0 => x0.languages,
      sE: x0 => x0.deltaMode,
      sF: x0 => x0.now(),
      sG: () => globalThis.Module_soloud._createWorkerInWasm(),
      sH: (x0,x1) => { x0.action = x1 },
      sI: (x0,x1,x2,x3) => x0.addEventListener(x1,x2,x3),
      sJ: x0 => x0.history,
      sK: x0 => x0.naturalWidth,
      sL: x0 => x0.name,
      sM: x0 => x0.remove(),
      sN: x0 => x0.localStorage,
      sO: x0 => x0.videoElement,
      sP: x0 => x0.sessionStorage,
      t: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      tB: Function.prototype.call.bind(DataView.prototype.getUint16),
      tC: x0 => x0.nonce,
      tD: (x0,x1) => x0.observe(x1),
      tE: x0 => x0.deltaY,
      tF: x0 => x0.performance,
      tG: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      tH: (x0,x1) => { x0.method = x1 },
      tI: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      tJ: x0 => x0.href,
      tK: (x0,x1) => { x0.pointerEvents = x1 },
      tL: x0 => x0.type,
      tM: x0 => x0.now(),
      tN: (x0,x1) => x0.key(x1),
      tO: x0 => x0.decodeContinuously,
      tP: (x0,x1) => x0.getRandomValues(x1),
      u: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      uB: o => o instanceof Int16Array,
      uC: () => globalThis.window.flutterConfiguration,
      uD: (wasmFunction,f) => finalizeWrapper(f, function(x0,x1) { return wasmFunction(f,arguments.length,x0,x1) }),
      uE: x0 => x0.deltaX,
      uF: x0 => new Uint8Array(x0),
      uG: (x0,x1) => { x0.onmessage = x1 },
      uH: (x0,x1) => { x0.noValidate = x1 },
      uI: (wasmFunction,f) => finalizeWrapper(f, function(x0) { return wasmFunction(f,arguments.length,x0) }),
      uJ: (x0,x1) => x0.getRegistration(x1),
      uK: (x0,x1) => { x0.src = x1 },
      uL: x0 => x0.result,
      uM: x0 => x0.performance,
      uN: x0 => x0.length,
      uO: (x0,x1) => new ZXing.BrowserMultiFormatReader(x0,x1),
      uP: (x0,x1,x2,x3) => x0.encrypt(x1,x2,x3),
      v: (x0,x1) => ({addView: x0,removeView: x1}),
      vB: Function.prototype.call.bind(DataView.prototype.getInt16),
      vC: (x0,x1) => x0.attachShadow(x1),
      vD: x0 => new ResizeObserver(x0),
      vE: x0 => x0.wheelDeltaY,
      vF: (x0,x1,x2) => x0.slice(x1,x2),
      vG: o => {
        const proto = Object.getPrototypeOf(o);
        return proto === Object.prototype || proto === null;
      },
      vH: x0 => x0.click(),
      vI: (x0,x1) => x0.getResponseHeader(x1),
      vJ: x0 => x0.unregister(),
      vK: x0 => x0.src,
      vL: x0 => x0.length,
      vM: () => globalThis.__neolabsBootStart,
      vN: (x0,x1,x2) => x0.setItem(x1,x2),
      vO: x0 => x0.getVideoTracks(),
      vP: x0 => x0.onLine,
      w: (l, r) => l === r,
      wB: o => o instanceof Uint8ClampedArray,
      wC: (x0,x1) => x0.createElement(x1),
      wD: (x0,x1) => x0.getPropertyValue(x1),
      wE: x0 => x0.wheelDeltaX,
      wF: (x0,x1) => x0.decode(x1),
      wG: o => Object.keys(o),
      wH: (x0,x1) => x0.getElementsByClassName(x1),
      wI: x0 => x0.responseText,
      wJ: (x0,x1) => x0.replace(x1),
      wK: x0 => x0.close(),
      wL: x0 => x0.files,
      wM: (x0,x1,x2,x3,x4,x5,x6,x7,x8,x9) => x0.drawImage(x1,x2,x3,x4,x5,x6,x7,x8,x9),
      wN: (x0,x1) => x0.removeItem(x1),
      wO: (x0,x1) => ({width: x0,height: x1}),
      wP: x0 => x0.extraAssets,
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
      xG: x0 => x0.data,
      xH: (x0,x1) => x0.dispatchEvent(x1),
      xI: x0 => x0.status,
      xJ: x0 => x0.installing,
      xK: x0 => x0.height,
      xL: (x0,x1) => { x0.display = x1 },
      xM: (x0,x1) => x0.getContext(x1),
      xN: x0 => x0.getAudioTracks(),
      xO: (x0,x1,x2) => ({width: x0,height: x1,facingMode: x2}),
      xP: x0 => x0.fontManifest,
      y: () => globalThis.Math,
      yB: Function.prototype.call.bind(DataView.prototype.setInt32),
      yC: x0 => x0.visualViewport,
      yD: (x0,x1) => x0.getComputedStyle(x1),
      yE: x0 => x0.right,
      yF: x0 => x0.first(),
      yG: () => globalThis.Module_soloud.wasmWorker,
      yH: (x0,x1) => x0.createEvent(x1),
      yI: x0 => x0.readyState,
      yJ: x0 => x0.waiting,
      yK: x0 => x0.width,
      yL: x0 => x0.style,
      yM: (x0,x1) => { x0.height = x1 },
      yN: x0 => x0.stop(),
      yO: x0 => x0.facingMode,
      yP: x0 => x0.assetManifest,
      z: (x0,x1,x2,x3) => x0.addEventListener(x1,x2,x3),
      zB: Function.prototype.call.bind(DataView.prototype.setUint32),
      zC: x0 => x0.devicePixelRatio,
      zD: x0 => x0.documentElement,
      zE: x0 => x0.clientY,
      zF: x0 => x0.next(),
      zG: (jsArray, jsArrayOffset, wasmArray, wasmArrayOffset, length) => {
        const setValue = dartInstance.exports.$wasmF32ArraySet;
        for (let i = 0; i < length; i++) {
          setValue(wasmArray, wasmArrayOffset + i, jsArray[jsArrayOffset + i]);
        }
      },
      zH: (x0,x1,x2,x3) => x0.initEvent(x1,x2,x3),
      zI: (x0,x1) => { x0.timeout = x1 },
      zJ: x0 => x0.scriptURL,
      zK: (x0,x1,x2,x3,x4,x5) => x0.createImageBitmap(x1,x2,x3,x4,x5),
      zL: (x0,x1) => { x0.accept = x1 },
      zM: (x0,x1) => { x0.width = x1 },
      zN: (x0,x1) => x0.removeTrack(x1),
      zO: x0 => x0.height,
      zP: x0 => x0.buildConfig,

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
