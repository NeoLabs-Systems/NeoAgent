// What every script can say, whatever it makes: the settings the user can change
// and what must come out.
(({ internal }) => {
  const { describe } = internal;
  const controls = [], checks = [];

  // param is a control the user can change. Its default says what kind it is: a
  // number, true or false, a "#rrggbb" color, one of options, or a text.
  internal.param = function param(name, value, { label, min, max, step, unit, options, group } = {}) {
    if (typeof name !== "string" || !name) throw new TypeError(`param needs a name first, got ${describe(name)}`);
    if (controls.some((c) => c.name === name)) throw new RangeError(`there are two params named "${name}"`);
    const control = { name, label: label ?? name, default: value, group };
    if (options) {
      control.type = "choice";
      control.options = options;
      if (!options.includes(value)) throw new RangeError(`the default of param "${name}" is not one of its options`);
    } else if (typeof value === "number") {
      control.type = "number";
      control.min = min ?? Math.min(0, value * 2);
      control.max = max ?? Math.max(0, value * 2);
      control.step = step ?? (Number.isInteger(value) ? 1 : 0.1);
      control.unit = unit ?? "mm";
      if (!(control.min < control.max)) throw new RangeError(`param "${name}" needs a min below its max`);
    } else if (typeof value === "boolean") {
      control.type = "switch";
    } else if (typeof value === "string") {
      control.type = /^#[0-9a-f]{6}$/i.test(value) ? "color" : "text";
    } else {
      throw new TypeError(`the default of param "${name}" must be a number, text or true/false, got ${describe(value)}`);
    }
    control.value = accept(control, internal.values[name]);
    controls.push(control);
    return control.value;
  };

  // accept takes a value the user set if the control still allows it.
  function accept(control, set) {
    if (set === undefined || set === null || typeof set !== typeof control.default) return control.default;
    if (control.type === "number") return Math.min(control.max, Math.max(control.min, set));
    if (control.type === "choice") return control.options.includes(set) ? set : control.default;
    if (control.type === "color") return /^#[0-9a-f]{6}$/i.test(set) ? set : control.default;
    return typeof set === "string" ? set.slice(0, 200) : set;
  }

  // expect states what must be true, so that the result says whether it is.
  internal.expect = function expect(what, actual, wanted = true, { within = 0.05 } = {}) {
    const ok = typeof wanted === "number"
      ? typeof actual === "number" && Math.abs(actual - wanted) <= within
      : actual === wanted;
    checks.push({ what: String(what), actual: actual ?? null, wanted, ok, line: internal.line() });
    return ok;
  };

  Object.assign(internal, { controls, checks });
  Object.assign(globalThis, { param: internal.param, expect: internal.expect });
})(globalThis);
