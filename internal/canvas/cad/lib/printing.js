// Printing: what the user's printer can do, and what of a part will give it
// trouble. The rules and the defaults are those of
// https://help.prusa3d.com/article/modeling-with-3d-printing-in-mind_164135
(({ kernel, internal }) => {
  const { describe } = internal;
  const LINE = 1.125; // how wide a line is, compared to the nozzle that lays it
  const NEAR = 0.02; // a wall this close to a whole line counts as one
  const machine = { nozzle: 0.4, overhang: 45, bed: [256, 256, 256] };

  // printer says what the parts are printed on: the diameter of the nozzle, how
  // far from upright a face may lean without support, in degrees, and the space
  // there is as [width, depth, height].
  internal.printer = function printer({ nozzle = machine.nozzle, overhang = machine.overhang, bed = machine.bed } = {}) {
    if (!(nozzle >= 0.1 && nozzle <= 2)) throw new RangeError(`nozzle is a diameter from 0.1 to 2 mm, got ${describe(nozzle)}`);
    if (!(overhang >= 20 && overhang <= 85)) throw new RangeError(`overhang is an angle from 20 to 85 degrees, got ${describe(overhang)}`);
    if (!Array.isArray(bed) || bed.length !== 3 || !bed.every((v) => v > 0)) throw new TypeError(`bed is [width, depth, height] in mm, got ${describe(bed)}`);
    Object.assign(machine, { nozzle, overhang, bed });
  };

  const round = (v) => Math.round(v * 100) / 100;
  const at = (...p) => `(${p.map(round).join(", ")})`;

  // printing looks at one piece of a part as it lies on the bed. say gets what
  // may go wrong, as a kind and a text that goes on after the part's name.
  internal.printing = function printing(lying, say) {
    const { nozzle, overhang, bed } = machine, one = nozzle * LINE, two = 2 * one;
    const steep = Math.sin(((overhang + 1) * Math.PI) / 180);
    const [thin, tx, ty, tz, hanging, ox, oy, oz, contact] = kernel.skin(lying.handle, two, steep, 0);
    if (thin < two - NEAR && Math.abs(thin - one) > NEAR) {
      say("thin-wall", `is only ${round(thin)} mm thick at ${at(tx, ty, tz)} as printed. A ${nozzle} mm nozzle lays one line of ${round(one)} mm, or two from ${round(two)} mm`);
    }
    if (hanging > 20) say("overhang", `has ${Math.round(hanging)} mm² hanging over by more than ${overhang} degrees as printed, most of it at ${at(ox, oy, oz)}`);
    if (contact < 10) say("no-footing", `touches the print bed with only ${round(contact)} mm²`);
    const [x, y, z] = lying.bounds.size, [width, depth, height] = bed;
    if (z > height || !((x <= width && y <= depth) || (x <= depth && y <= width))) say("too-big", `is larger than the ${bed.join(" x ")} mm of the printer`);
    return { bedContact: round(contact), overhangArea: round(hanging) };
  };

  Object.assign(globalThis, { printer: internal.printer });
})(globalThis);
