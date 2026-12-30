// Motion plays the poses that moving parts take while a cycle runs.
import { Quaternion, Vector3 } from "../page/vendor/three.module.js";

const icons = { play: "M8 5.500v13l10.500-6.500z", pause: "M8.500 6v12M15.500 6v12" };
const quaternion = new Quaternion(), end = new Vector3(), center = new Vector3();

// place puts a part where it is at a share of the cycle, between two frames: its
// pivot is shifted, and it turns around it.
function place({ node, path, pivot }, frames, share) {
  const at = share * frames, i = Math.min(Math.floor(at), frames - 1);
  center.fromArray(pivot ?? [0, 0, 0]);
  node.quaternion.fromArray(path, 7 * i + 3).slerp(quaternion.fromArray(path, 7 * i + 10), at - i);
  node.position.fromArray(path, 7 * i).lerp(end.fromArray(path, 7 * i + 7), at - i).add(center)
    .sub(center.applyQuaternion(node.quaternion));
}

export class Motion {
  // moved is called whenever parts are somewhere else, started before they are.
  constructor({ el, icon, iconButton, t }, { started, moved }) {
    Object.assign(this, { icon, t, started, moved, share: 0, parts: [] });
    this.button = iconButton(icons.play, t("play"), () => this.play(!this.playing));
    this.slider = el("input", { type: "range", min: 0, max: 1, step: 0.001, value: 0, "aria-label": t("moment"), oninput: () => {
      this.play(false);
      this.started();
      this.go(Number(this.slider.value));
    } });
    this.card = el("div", { className: "card motion", hidden: true }, this.button, this.slider);
  }

  // show takes the parts of a new build and leaves the moment as it was.
  show(motion, parts) {
    this.motion = motion;
    this.parts = parts.filter((p) => p.path);
    this.card.hidden = !motion;
    if (motion) this.go(this.share);
    else this.play(false);
  }

  go(share) {
    this.share = share;
    this.slider.value = share;
    this.slider.style.setProperty("--at", `${100 * share}%`);
    for (const p of this.parts) place(p, this.motion.frames, share);
    this.moved();
  }

  play(on) {
    if (on === Boolean(this.playing)) return;
    this.button.replaceChildren(this.icon(on ? icons.pause : icons.play));
    this.button.title = this.button.ariaLabel = this.t(on ? "pause" : "play");
    cancelAnimationFrame(this.playing);
    this.playing = undefined;
    if (!on) return;
    this.started();
    let before = performance.now();
    const step = (now) => {
      this.playing = requestAnimationFrame(step);
      const share = this.share + Math.max(0, now - before) / 1000 / this.motion.seconds;
      before = now;
      this.go(share % 1);
    };
    this.playing = requestAnimationFrame(step);
  }
}
