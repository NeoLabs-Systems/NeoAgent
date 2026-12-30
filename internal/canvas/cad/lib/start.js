// What the other files share. It runs first.
globalThis.internal = {
  values: {},
  origins: new Map(),
  // line is the line of the model that is running right now, 0 for none.
  line() {
    const at = /\(?model\.js:(\d+)/.exec(new Error().stack);
    return at ? Number(at[1]) : 0;
  },
};
