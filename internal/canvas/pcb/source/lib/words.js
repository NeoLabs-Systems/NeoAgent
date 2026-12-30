// The words a board is written in. They only take down what the author wants, with
// the line it stands on; names are looked up afterwards.
(({ internal }) => {
  const { describe } = internal;
  const colors = ["green", "black", "blue", "red", "purple", "white", "yellow"];
  const sizes = ["0402", "0603", "0805", "1206", "1210"];
  const said = { board: null, comps: [], nets: [], supplies: [], loads: [], unused: [], widths: [], pairs: [], near: [], away: [], between: [], edges: [], fixed: [], waivers: [] };
  const references = new Set();

  const text = (value, what) => {
    if (typeof value !== "string" || !value.trim()) throw new TypeError(`${what} must be a text, got ${describe(value)}`);
    return value;
  };
  const number = (value, what, { above, from } = {}) => {
    if (typeof value !== "number" || !Number.isFinite(value)) throw new TypeError(`${what} must be a number, got ${describe(value)}`);
    if (above !== undefined && value <= above) throw new RangeError(`${what} must be above ${above}, got ${value}`);
    if (from !== undefined && value < from) throw new RangeError(`${what} must be at least ${from}, got ${value}`);
    return value;
  };
  const maybe = (value, what, limits) => (value === undefined || value === null ? undefined : number(value, what, limits));
  const oneOf = (value, options, what) => {
    if (!options.includes(value)) throw new RangeError(`${what} must be one of ${options.join(", ")}, got ${describe(value)}`);
    return value;
  };
  const turn = (value) => {
    if (number(value ?? 0, "turn") % 90) throw new RangeError(`turn must be a multiple of 90, got ${value}`);
    return ((value ?? 0) % 360 + 360) % 360;
  };
  const why = (value) => {
    if (typeof value !== "string" || value.trim().length < 10) throw new TypeError("a real reason is needed: say why in a few words");
    return value.trim();
  };
  const known = (options, ...names) => {
    for (const name of Object.keys(options)) if (!names.includes(name)) throw new TypeError(`there is no option "${name}" here; there is ${names.join(", ")}`);
    return options;
  };
  const say = (list, what) => { said[list].push({ line: internal.line(), ...what }); };
  const component = (ref, what) => {
    if (typeof ref !== "string" || !/^[A-Za-z][A-Za-z0-9_]*$/.test(ref)) throw new TypeError(`a component needs a name such as "R1" first, got ${describe(ref)}`);
    if (references.has(ref)) throw new RangeError(`there are two components named ${ref}`);
    references.add(ref);
    say("comps", { ref, ...what });
  };

  const words = {
    board(name, options = {}) {
      if (said.board) throw new Error("board can only be said once");
      const { width, height, corner, ambient, version, color } = known(options, "width", "height", "corner", "ambient", "version", "color");
      said.board = {
        name: text(name, "the name of the board"),
        width: maybe(width, "width", { above: 0 }), height: maybe(height, "height", { above: 0 }),
        corner: maybe(corner, "corner", { from: 0 }) ?? 1.5, ambient: maybe(ambient, "ambient") ?? 40,
        version: version === undefined ? "" : String(version), color: oneOf(color ?? "green", colors, "color"),
      };
    },
    part(ref, id, pins = {}) {
      if (typeof pins !== "object" || pins === null || Array.isArray(pins)) throw new TypeError(`the pins of ${ref} must be written as { PIN: "NET" }, got ${describe(pins)}`);
      component(ref, { id: text(id, `the part of ${ref}`), pins: Object.entries(pins).map(([pin, net]) => [pin, text(net, `the net of ${ref}.${pin}`)]) });
    },
    res(ref, value, a, b, options = {}) { two("resistor", ref, value, a, b, known(options, "size")); },
    cap(ref, value, a, b, options = {}) { two("capacitor", ref, value, a, b, known(options, "size", "volts")); },
    header(ref, nets, options = {}) {
      const { label } = known(options, "label");
      if (!Array.isArray(nets) || nets.length < 1 || nets.length > 40) throw new TypeError(`${ref} needs a list with the net of each pin, null for an open one`);
      component(ref, { kind: "header", text: label === undefined ? "" : text(label, "label"), pins: nets.map((net, i) => [String(i + 1), net === null ? "" : text(net, `the net of ${ref}.${i + 1}`)]) });
    },
    testpoint(ref, net) { component(ref, { kind: "testpoint", pins: [["1", text(net, `the net of ${ref}`)]] }); },
    hole(ref, screw = "M3") { component(ref, { kind: "hole", size: oneOf(screw, ["M2", "M2.5", "M3"], "the screw") }); },
    slot(ref, options = {}) {
      const { length, width = 1, between } = known(options, "length", "width", "between");
      number(width, "width", { from: 0.8 });
      if (number(length, "length", { above: width }) > 100) throw new RangeError("a slot can be up to 100 mm long");
      component(ref, { kind: "slot", length, width });
      if (between === undefined) return;
      if (!Array.isArray(between) || between.length !== 2) throw new TypeError(`between must be the two components ${ref} stands between`);
      say("between", { ref, a: text(between[0], "between"), b: text(between[1], "between") });
    },
    net(name, ...pins) { say("nets", { net: text(name, "the name of the net"), pins: pins.map((p) => text(p, "a pin")) }); },
    supply(net, options = {}) {
      const { min, nom, max, amps, why: reason } = known(options, "min", "nom", "max", "amps", "why");
      number(min, "min", { above: 0 }); number(nom, "nom", { from: min }); number(max, "max", { from: nom });
      say("supplies", { net: text(net, "the net"), min, nom, max, amps: number(amps, "amps", { above: 0 }), why: why(reason) });
    },
    load(net, options = {}) {
      const { amps, why: reason } = known(options, "amps", "why");
      say("loads", { net: text(net, "the net"), amps: number(amps, "amps", { above: 0 }), why: why(reason) });
    },
    nc(pin, reason) { say("unused", { pin: text(pin, "the pin"), why: why(reason) }); },
    width(net, mm) { say("widths", { net: text(net, "the net"), mm: number(mm, "the width", { from: 0.15 }) }); },
    pair(a, b) { say("pairs", { a: text(a, "a net"), b: text(b, "a net") }); },
    near(ref, pin, mm) { say("near", { ref: text(ref, "a component"), pin: text(pin, "the pin"), mm: number(mm, "the distance", { above: 0 }) }); },
    away(ref, from, mm) { say("away", { ref: text(ref, "a component"), from: text(from, "a component"), mm: number(mm, "the distance", { above: 0 }) }); },
    edge(ref, side, options = {}) {
      const { at, turn: turned, over = 0 } = known(options, "at", "turn", "over");
      say("edges", {
        ref: text(ref, "a component"), side: oneOf(side, ["left", "right", "top", "bottom"], "the side"), turn: turn(turned),
        at: at === "center" || at === undefined ? undefined : number(at, "at", { from: 0 }), center: at === "center", over: number(over, "over", { from: 0 }),
      });
    },
    fix(ref, options = {}) {
      const { x, y, turn: turned } = known(options, "x", "y", "turn");
      say("fixed", { ref: text(ref, "a component"), x: number(x, "x"), y: number(y, "y"), turn: turn(turned) });
    },
    waive(rule, at, reason) { say("waivers", { rule: text(rule, "the rule"), at: text(at, "where it is"), why: why(reason) }); },
  };

  function two(kind, ref, value, a, b, { size = "0603", volts }) {
    component(ref, { kind, text: text(value, `the value of ${ref}`), size: oneOf(size, sizes, "size"), volts: maybe(volts, "volts", { above: 0 }),
      pins: [["1", text(a, `the first net of ${ref}`)], ["2", text(b, `the second net of ${ref}`)]] });
  }

  internal.finish = () => {
    if (!said.board) throw new Error('the board has no name: start with board("name")');
    return JSON.stringify({ ...said, controls: internal.controls, checks: internal.checks });
  };
  Object.assign(globalThis, words);
})(globalThis);
