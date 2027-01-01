// Rounds the edge where two bodies meet, the way a ball would that rolls along
// it. Near the seam it is known how far every point is from either surface, and so
// how far a ball around that point has to move to clear both. Where that is more
// than its radius the ball never gets, and that is the body which fills the corner.

#pragma once

#include <algorithm>
#include <array>
#include <cmath>
#include <limits>
#include <unordered_map>
#include <vector>

#include "manifold/manifold.h"

namespace seam {

namespace la = manifold::la;
using manifold::Box;
using manifold::Manifold;
using manifold::vec3;

// Side is a surface and where the ball rolls: outside of the body, or in it.
struct Side {
  const Manifold& body;
  bool outside;
};

// Grid is the points at which distances are known.
struct Grid {
  vec3 from;
  double cell;
  int n[3];
  size_t step[3];

  Grid(const Box& room, double cell) : from(room.min), cell(cell) {
    for (int k = 0; k < 3; k++) n[k] = static_cast<int>(std::ceil((room.max[k] - room.min[k]) / cell)) + 1;
    step[0] = 1, step[1] = n[0], step[2] = step[1] * n[1];
  }
  size_t size() const { return step[2] * n[2]; }
  size_t index(int i, int j, int k) const { return i + step[1] * j + step[2] * k; }
  vec3 at(int i, int j, int k) const { return from + vec3(i, j, k) * cell; }
  vec3 at(size_t i) const { return at(static_cast<int>(i % step[1]), static_cast<int>(i % step[2] / step[1]), static_cast<int>(i / step[2])); }
};

// onTriangle is the point of a triangle that is nearest to p.
inline vec3 onTriangle(const vec3& p, const vec3& a, const vec3& b, const vec3& c) {
  const vec3 ab = b - a, ac = c - a, ap = p - a;
  const double d1 = la::dot(ab, ap), d2 = la::dot(ac, ap);
  if (d1 <= 0 && d2 <= 0) return a;
  const vec3 bp = p - b;
  const double d3 = la::dot(ab, bp), d4 = la::dot(ac, bp);
  if (d3 >= 0 && d4 <= d3) return b;
  const double vc = d1 * d4 - d3 * d2;
  if (vc <= 0 && d1 >= 0 && d3 <= 0) return a + ab * (d1 / (d1 - d3));
  const vec3 cp = p - c;
  const double d5 = la::dot(ab, cp), d6 = la::dot(ac, cp);
  if (d6 >= 0 && d5 <= d6) return c;
  const double vb = d5 * d2 - d1 * d6;
  if (vb <= 0 && d2 >= 0 && d6 <= 0) return a + ac * (d2 / (d2 - d6));
  const double va = d3 * d6 - d5 * d4;
  if (va <= 0 && d4 - d3 >= 0 && d5 - d6 >= 0) return b + (c - b) * ((d4 - d3) / ((d4 - d3) + (d5 - d6)));
  return a + ab * (vb / (va + vb + vc)) + ac * (vc / (va + vb + vc));
}

// Ends are where two bodies end together, and infinite where they do not. The seam runs
// on beyond: a face that closes both of them is not a side it has.
struct Ends {
  vec3 lo, hi;

  Ends(const Box& a, const Box& b) {
    constexpr double never = std::numeric_limits<double>::infinity();
    for (int k = 0; k < 3; k++) {
      lo[k] = std::abs(a.min[k] - b.min[k]) < same ? a.min[k] : -never;
      hi[k] = std::abs(a.max[k] - b.max[k]) < same ? a.max[k] : never;
    }
  }
  bool close(const std::array<vec3, 3>& triangle) const {
    for (int k = 0; k < 3; k++) {
      const auto on = [&](double end) { return std::all_of(triangle.begin(), triangle.end(), [&](const vec3& p) { return std::abs(p[k] - end) < same; }); };
      if (on(lo[k]) || on(hi[k])) return true;
    }
    return false;
  }

 private:
  static constexpr double same = 1e-5;
};

// Seen is a surface from some point: how far it is, less than 0 from behind, and the
// direction that leads away from it.
struct Seen {
  double far;
  vec3 away;
};

// Surface finds what of a side is nearest. Its triangles are a tree: each half of them,
// and each half of those, has a box around it, and a box that is too far away needs no
// further look.
class Surface {
 public:
  // Only what is in the room matters, and points no farther away than reach.
  Surface(const Side& side, const Ends& ends, const Box& room, double reach) : side(side), whole(side.body.BoundingBox()) {
    const manifold::MeshGL64 mesh = side.body.GetMeshGL64();
    const auto corner = [&](size_t i) {
      const double* p = &mesh.vertProperties[mesh.triVerts[i] * mesh.numProp];
      return vec3(p[0], p[1], p[2]);
    };
    for (size_t i = 0; i < mesh.triVerts.size(); i += 3) {
      const Triangle triangle{corner(i), corner(i + 1), corner(i + 2)};
      if (!ends.close(triangle)) add(triangle, {room.min - vec3(reach), room.max + vec3(reach)}, 2 * reach);
    }
    sort(1, 0, triangles.size());
  }

  // within says whether a point is no farther away than this.
  bool within(const vec3& p, double reach) { return nearest(p, reach) < reach; }

  // along starts a line of points in the direction of x. It tells where the line enters
  // and leaves the body.
  void along(const vec3& start, double length) {
    begin = std::min(whole.min.x, start.x) - 1, end = std::max(whole.max.x, start.x + length) + 1;
    hits = side.body.RayCast({begin, start.y, start.z}, {end, start.y, start.z});
    passed = 0;
  }

  // from is what the next point of the line sees, if it is within reach.
  Seen from(const vec3& p, double reach) {
    while (passed < hits.size() && begin + hits[passed].distance * (end - begin) < p.x) passed++;
    const bool behind = (passed % 2 == 1) == side.outside;
    const double far = nearest(p, reach);
    if (far >= reach) return {behind ? -reach : reach, vec3(0.0)};
    const auto& [a, b, c] = triangles[last];
    const vec3 out = far > 1e-9 ? (p - onTriangle(p, a, b, c)) / far : la::normalize(la::cross(b - a, c - a)) * (behind == side.outside ? -1.0 : 1.0);
    return {behind ? -far : far, behind ? -out : out};
  }

 private:
  using Triangle = std::array<vec3, 3>;
  static constexpr size_t few = 4;
  Side side;
  Box whole;
  std::vector<Triangle> triangles;
  std::vector<Box> boxes;
  size_t last = 0;
  std::vector<manifold::RayHit> hits;
  size_t passed = 0;
  double begin = 0, end = 0;

  // nearest is no more than what is known already. Points that are asked for one after
  // another are mostly close to the same triangle, so that is the first to look at.
  double nearest(const vec3& p, double known) {
    if (triangles.empty()) return known;
    look(p, last, known);
    search(p, 1, 0, triangles.size(), known);
    return known;
  }

  // add takes a long triangle in pieces: the box around it would be mostly empty.
  void add(const Triangle& triangle, const Box& room, double longest) {
    Box around;
    for (const vec3& corner : triangle) around.Union(corner);
    if (!around.DoesOverlap(room)) return;
    const auto edge = [&](int i) { return la::length(triangle[(i + 1) % 3] - triangle[i]); };
    const int i = edge(0) >= edge(1) && edge(0) >= edge(2) ? 0 : edge(1) >= edge(2) ? 1 : 2;
    if (edge(i) <= longest) {
      triangles.push_back(triangle);
      return;
    }
    const vec3 from = triangle[i], to = triangle[(i + 1) % 3], top = triangle[(i + 2) % 3], middle = (from + to) / 2.0;
    add({from, middle, top}, room, longest);
    add({middle, to, top}, room, longest);
  }

  void sort(size_t node, size_t from, size_t to) {
    Box around;
    for (size_t i = from; i < to; i++) {
      for (const vec3& corner : triangles[i]) around.Union(corner);
    }
    if (boxes.size() <= node) boxes.resize(2 * node);
    boxes[node] = around;
    if (to - from <= few) return;
    const vec3 size = around.Size();
    const int k = size.x >= size.y && size.x >= size.z ? 0 : size.y >= size.z ? 1 : 2;
    const auto at = triangles.begin();
    const size_t half = (from + to) / 2;
    std::nth_element(at + from, at + half, at + to, [k](const Triangle& a, const Triangle& b) { return a[0][k] + a[1][k] + a[2][k] < b[0][k] + b[1][k] + b[2][k]; });
    sort(2 * node, from, half);
    sort(2 * node + 1, half, to);
  }

  void look(const vec3& p, size_t i, double& known) {
    const double far = la::length(p - onTriangle(p, triangles[i][0], triangles[i][1], triangles[i][2]));
    if (far < known) known = far, last = i;
  }

  void search(const vec3& p, size_t node, size_t from, size_t to, double& known) {
    if (to - from <= few) {
      for (size_t i = from; i < to; i++) look(p, i, known);
      return;
    }
    const auto away = [&](size_t node) { return la::length(la::max(la::max(boxes[node].min - p, p - boxes[node].max), vec3(0.0))); };
    const size_t half = (from + to) / 2;
    const double one = away(2 * node), other = away(2 * node + 1);
    if (one <= other && one < known) search(p, 2 * node, from, half, known);
    if (other < known) search(p, 2 * node + 1, half, to, known);
    if (one > other && one < known) search(p, 2 * node, from, half, known);
  }
};

// nearby says which points of a grid may be within reach of both surfaces. It looks at
// blocks of them, so many points long each way.
inline std::vector<char> nearby(const Grid& g, Surface& a, Surface& b, double reach) {
  constexpr int block = 6;
  const double wide = (block - 1) * g.cell, near = reach + wide * std::sqrt(3.0) / 2;
  std::vector<char> out(g.size());
  for (int z = 0; z < g.n[2]; z += block) {
    for (int y = 0; y < g.n[1]; y += block) {
      for (int x = 0; x < g.n[0]; x += block) {
        const vec3 middle = g.at(x, y, z) + vec3(wide / 2);
        if (!a.within(middle, near) || !b.within(middle, near)) continue;
        for (int k = z; k < std::min(z + block, g.n[2]); k++) {
          for (int j = y; j < std::min(y + block, g.n[1]); j++) {
            for (int i = x; i < std::min(x + block, g.n[0]); i++) out[g.index(i, j, k)] = 1;
          }
        }
      }
    }
  }
  return out;
}

// untangle takes away points until the rest hang together by whole sides only:
// where two touch just along an edge or at a corner no surface is closed.
inline void untangle(const Grid& g, std::vector<float>& value) {
  const auto& step = g.step;
  const auto weaker = [&](size_t a, size_t b) { value[value[a] < value[b] ? a : b] = -1e-3f; };
  for (bool changed = true; changed;) {
    changed = false;
    for (size_t low = 0; low + step[0] + step[1] + step[2] < value.size(); low++) {
      const auto in = [&](size_t i) { return value[i] > 0; };
      for (int k = 0; k < 3; k++) {
        const size_t x = low + step[k], y = low + step[(k + 1) % 3], xy = x + y - low;
        if (in(low) != in(xy) || in(x) != in(y) || in(low) == in(x)) continue;
        in(low) ? weaker(low, xy) : weaker(x, y);
        changed = true;
      }
      for (int c = 0; c < 4; c++) {
        const auto corner = [&](int i) { return low + (i & 1) * step[0] + (i >> 1 & 1) * step[1] + (i >> 2) * step[2]; };
        const bool mine = in(corner(c));
        int like = 0;
        for (int i = 0; i < 8; i++) like += in(corner(i)) == mine;
        if (like != 2 || in(corner(7 - c)) != mine) continue;
        mine ? weaker(corner(c), corner(7 - c)) : weaker(corner(c ^ 1), corner(c ^ 2));
        changed = true;
      }
    }
  }
}

// surface is the body of all points whose value is more than 0. Every cube that
// it runs through has one point of it, and every edge that it crosses a patch
// between the four cubes around.
inline Manifold surface(const Grid& g, std::vector<float>& value) {
  untangle(g, value);
  const auto& step = g.step;
  manifold::MeshGL64 mesh;
  mesh.numProp = 3;
  std::unordered_map<size_t, size_t> known;
  // within is the point in a cube: the middle of where the surface crosses its edges.
  const auto within = [&](size_t low) {
    const auto [found, fresh] = known.try_emplace(low, known.size());
    if (fresh) {
      vec3 sum(0.0);
      int crossed = 0;
      for (int k = 0; k < 3; k++) {
        for (int c = 0; c < 4; c++) {
          const int u = (k + 1) % 3, v = (k + 2) % 3;
          const size_t a = low + (c & 1) * step[u] + (c >> 1) * step[v], b = a + step[k];
          if ((value[a] > 0) == (value[b] > 0)) continue;
          vec3 at(0.0);
          at[u] = c & 1, at[v] = c >> 1, at[k] = value[a] / (static_cast<double>(value[a]) - value[b]);
          sum += at;
          crossed++;
        }
      }
      const vec3 p = g.at(low) + sum * (g.cell / crossed);
      mesh.vertProperties.insert(mesh.vertProperties.end(), {p.x, p.y, p.z});
    }
    return found->second;
  };
  for (size_t a = 0; a < value.size(); a++) {
    for (int k = 0; k < 3; k++) {
      if (a + step[k] >= value.size() || (value[a] > 0) == (value[a + step[k]] > 0)) continue;
      const size_t u = step[(k + 1) % 3], v = step[(k + 2) % 3];
      size_t p = within(a - u - v), q = within(a - v), r = within(a), s = within(a - u);
      if (value[a] <= 0) std::swap(q, s);
      mesh.triVerts.insert(mesh.triVerts.end(), {p, q, r, p, r, s});
    }
  }
  return Manifold(mesh);
}

// finest and coarsest are how many points of a grid go on a radius. A long seam has
// fewer, so that there are no more than usual near it, and never more than most in all.
constexpr double finest = 5, coarsest = 2.5, usual = 1.5e5, most = 6e6;

// fill is what a ball of this radius leaves free in the corner between two sides.
// It lies a hair under the surfaces themselves, so that they stay what they are.
// fits turns false where the seam is too long for so small a radius.
inline Manifold fill(const Side& a, const Side& b, double radius, bool& fits) {
  const Box one = a.body.BoundingBox(), other = b.body.BoundingBox();
  // A ball in a corner touches either side at less than twice its radius from the other.
  const double reach = 2 * radius;
  Box room(la::max(one.min, other.min) - vec3(reach), la::min(one.max, other.max) + vec3(reach));
  const vec3 size = room.max - room.min;
  if (size.x <= 0 || size.y <= 0 || size.z <= 0) return Manifold();
  const double least = std::cbrt(size.x * size.y * size.z / most);
  fits = least <= radius / coarsest;
  if (!fits) return Manifold();

  const Ends ends(one, other);
  Surface skin(a, ends, room, reach), opposite(b, ends, room, reach);
  const Grid rough(room, radius / coarsest);
  const std::vector<char> close = nearby(rough, skin, opposite, reach);
  const double points = static_cast<double>(std::count(close.begin(), close.end(), 1));
  const double cell = std::max(least, std::clamp(rough.cell * std::cbrt(points / usual), radius / finest, radius / coarsest));
  // However thin two bodies are that end together, some points have to lie between.
  for (int k = 0; k < 3; k++) {
    const double thick = std::min(ends.hi[k] - ends.lo[k], cell);
    const double inside = std::isfinite(ends.lo[k]) ? ends.lo[k] + thick / 2 : std::isfinite(ends.hi[k]) ? ends.hi[k] - thick / 2 : room.min[k];
    room.min[k] = inside - std::ceil((inside - room.min[k]) / cell) * cell;
  }
  const Grid g(room, cell);
  const std::vector<char> wanted = nearby(g, skin, opposite, reach);
  const double hair = cell / 25;
  // What is beyond the ends is like what is just before them.
  int lo[3], hi[3];
  for (int k = 0; k < 3; k++) {
    lo[k] = std::isfinite(ends.lo[k]) ? std::max(1, static_cast<int>(std::ceil((ends.lo[k] - g.from[k]) / cell))) : 1;
    hi[k] = std::isfinite(ends.hi[k]) ? std::min(g.n[k] - 2, static_cast<int>(std::floor((ends.hi[k] - g.from[k]) / cell))) : g.n[k] - 2;
  }

  // A point is filled by how much farther than its radius the ball has to go to clear
  // both sides. Behind them that is always so, and says nothing about the corner.
  std::vector<float> value(g.size(), -1), behind(g.size(), 0);
  std::vector<size_t> filled;
  for (int k = lo[2]; k <= hi[2]; k++) {
    for (int j = lo[1]; j <= hi[1]; j++) {
      const size_t row = g.index(0, j, k);
      if (std::none_of(&wanted[row], &wanted[row] + g.n[0], [](char is) { return is; })) continue;
      skin.along(g.at(0, j, k), g.n[0] * cell);
      opposite.along(g.at(0, j, k), g.n[0] * cell);
      for (int i = lo[0]; i <= hi[0]; i++) {
        if (!wanted[row + i]) continue;
        const vec3 p = g.at(i, j, k);
        // Farther than its radius from both the ball is free.
        const Seen near = skin.from(p, reach), far = opposite.from(p, near.far < radius ? reach : radius);
        // It has to go u away from the one and v away from the other; going away from
        // the one already brings it a part of the way from the other.
        const double u = radius - near.far, v = radius - far.far, alike = la::dot(near.away, far.away);
        const bool corner = v > alike * u && u > alike * v;
        const double way = corner ? std::sqrt((u * u + v * v - 2 * alike * u * v) / std::max(1 - alike * alike, 1e-9)) : std::max(u, v);
        const float more = static_cast<float>(way - radius - hair);
        if (near.far < 0 || far.far < 0) {
          behind[row + i] = std::max(more, 1e-3f);
        } else {
          value[row + i] = more;
          if (more > 0) filled.push_back(row + i);
        }
      }
    }
  }
  // What is filled holds on to the surfaces from behind, as far as it may still go on
  // as a skin that is too thin for the grid.
  const int hold = static_cast<int>(std::ceil(std::sqrt(2 * radius / cell)));
  for (const size_t at : filled) {
    for (int k = -hold; k <= hold; k++) {
      for (int j = -hold; j <= hold; j++) {
        for (int i = -hold; i <= hold; i++) {
          const size_t next = at + i + j * static_cast<std::ptrdiff_t>(g.step[1]) + k * static_cast<std::ptrdiff_t>(g.step[2]);
          if (next < behind.size() && behind[next] > 0) value[next] = behind[next];
        }
      }
    }
  }
  const auto before = [&](int i, int k) { return std::clamp(i, lo[k], hi[k]); };
  for (int k = 1; k + 1 < g.n[2]; k++) {
    for (int j = 1; j + 1 < g.n[1]; j++) {
      for (int i = 1; i + 1 < g.n[0]; i++) value[g.index(i, j, k)] = value[g.index(before(i, 0), before(j, 1), before(k, 2))];
    }
  }
  Manifold out = surface(g, value).Simplify(hair);
  // No ball gets beyond the hull of the two, which is where a seam ends.
  if (a.outside && b.outside) out ^= Manifold::Hull({a.body, b.body});
  return out;
}

}  // namespace seam
