// Drafts: a model that is still being written. Nothing of it is measured or judged, and
// bodies that stand around until they become a part are shown where they are.
(({ kernel, internal }) => {
  const { Solid, parts } = internal;
  const CHANGE = ["boolean", "hull", "transform", "trim", "refine", "warp", "tag"]; // they make a body of others

  internal.sketch = function sketch() {
    const loose = new Set(), used = (handles) => handles.forEach((h) => loose.delete(h));
    kernel.seamFill = () => kernel.boolean([], 0); // rounding seams takes longer than a sketch is looked at
    for (const name of CHANGE) {
      const make = kernel[name];
      kernel[name] = (from, ...rest) => {
        const out = make(from, ...rest);
        used([from].flat());
        loose.add(name === "tag" ? out[0] : out);
        return out;
      };
    }
    globalThis.part = (...args) => {
      const solid = internal.part(...args);
      used([solid.handle]);
      return solid;
    };
    internal.finish = () => {
      [...loose].map((h) => new Solid(h)).filter((s) => !s.empty).forEach((s, i) => internal.part(`… ${i + 1}`, s));
      return internal.report(parts.map(internal.outline), {});
    };
  };
})(globalThis);
