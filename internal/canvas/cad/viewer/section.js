// Section cuts the model open along an axis and fills the cut.
import {
  AlwaysStencilFunc, BackSide, DecrementWrapStencilOp, FrontSide, Group, IncrementWrapStencilOp, Mesh, MeshBasicMaterial,
  NotEqualStencilFunc, Plane, PlaneGeometry, ReplaceStencilOp, Vector3,
} from "../page/vendor/three.module.js";

const directions = { x: new Vector3(-1, 0, 0), y: new Vector3(0, 1, 0), z: new Vector3(0, 0, -1) };

export class Section {
  constructor() {
    this.plane = new Plane();
    this.group = new Group();
    this.counts = []; // the hidden bodies that tell where material is, one pair at every part
    this.axis = undefined; // x, y, z, or undefined when the model is whole
    this.at = 0.5; // from one side of the model to the other
  }

  get planes() { return this.axis ? [this.plane] : []; }

  // place moves the cut inside the bounds of the model.
  place(bounds) {
    if (!this.axis) return;
    this.position = bounds.min[this.axis] + this.at * (bounds.max[this.axis] - bounds.min[this.axis]);
    const point = bounds.getCenter(new Vector3());
    point[this.axis] = this.position;
    this.plane.setFromNormalAndCoplanarPoint(directions[this.axis], point);
    for (const cap of this.group.children) {
      cap.position.copy(point);
      cap.lookAt(point.clone().sub(this.plane.normal));
    }
  }

  // fill prepares the filling of each part: its back and front faces are counted
  // behind the cut, and where they do not cancel out lies material.
  fill(parts, bounds) {
    for (const o of [...this.counts, ...this.group.children]) o.material.dispose();
    for (const o of this.counts) o.removeFromParent();
    this.counts = [];
    this.group.clear();
    if (!this.axis) return;
    const side = 4 * bounds.getSize(new Vector3()).length();
    parts.forEach((part, i) => {
      if (!part.visible) return;
      for (const [faces, op] of [[BackSide, IncrementWrapStencilOp], [FrontSide, DecrementWrapStencilOp]]) {
        const count = new Mesh(part.surface.geometry, new MeshBasicMaterial({
          depthWrite: false, depthTest: false, colorWrite: false, side: faces, clippingPlanes: this.planes,
          stencilWrite: true, stencilFunc: AlwaysStencilFunc, stencilFail: op, stencilZFail: op, stencilZPass: op,
        }));
        count.renderOrder = i + 1;
        this.counts.push(count);
        part.node.add(count);
      }
      const cap = new Mesh(new PlaneGeometry(side, side), new MeshBasicMaterial({
        color: part.surface.material.color.clone().offsetHSL(0, 0.05, -0.14), stencilWrite: true, stencilRef: 0, stencilFunc: NotEqualStencilFunc,
        stencilFail: ReplaceStencilOp, stencilZFail: ReplaceStencilOp, stencilZPass: ReplaceStencilOp,
      }));
      cap.renderOrder = i + 1.5;
      cap.onAfterRender = (renderer) => renderer.clearStencil();
      this.group.add(cap);
    });
    this.place(bounds);
  }
}
