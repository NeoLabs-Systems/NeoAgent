// What the other files share. It runs first.
globalThis.internal = {
  main: "",
  values: {},
  origins: new Map(),
  // line is the line of the author's file that is running right now, 0 for none.
  line() {
    const [, after] = new Error().stack.split(`${internal.main}:`);
    return Number.parseInt(after, 10) || 0;
  },
  // describe says what a value is, for messages about a wrong one.
  describe(value) {
    if (value === undefined) return "nothing";
    if (value?.constructor?.what) return value.constructor.what;
    const text = JSON.stringify(value);
    return text === undefined ? typeof value : text.slice(0, 60);
  },
};
