// The CAD kernel: the QuickJS script engine with the Manifold geometry library
// in its hands, built into one WebAssembly module (see build.sh). A model
// script runs entirely in here, so it reaches nothing but geometry.
//
// Scripts never see these functions directly: ../../lib/*.js wraps them into the
// language the agent writes. They take and return plain numbers, arrays and
// two opaque handles, Solid (3D) and Shape (2D).

#include <algorithm>
#include <cmath>
#include <cstdint>
#include <cstdlib>
#include <map>
#include <string>
#include <utility>
#include <vector>

#include "manifold/cross_section.h"
#include "manifold/manifold.h"
#include "manifold/polygon.h"
#include "quickjs.h"
#include "seam.h"

using manifold::CircularQuality;
using manifold::CrossSection;
using manifold::JoinType;
using manifold::Manifold;
using manifold::OpType;
using manifold::Polygons;
using manifold::SimplePolygon;
using manifold::vec2;
using manifold::vec3;

// textOutline asks the host for the outline of a text as polygons: pairs of
// numbers, contours separated by NaN pairs. It returns their count and stores
// the address of memory it got from cad_alloc.
extern "C" __attribute__((import_module("host"), import_name("text_outline"))) int32_t
textOutline(const char* text, int32_t length, double size, int32_t bold, double** out);

namespace {

namespace la = manifold::la;

constexpr size_t kScriptStack = 4 << 20;

JSClassID solidClass, shapeClass;
std::string output;  // what cad_run hands to the host

using Args = JSValueConst*;

// ---- values ----------------------------------------------------------------

double num(JSContext* ctx, JSValueConst v) {
  double d = 0;
  JS_ToFloat64(ctx, &d, v);
  return d;
}

int integer(JSContext* ctx, JSValueConst v) { return static_cast<int>(num(ctx, v)); }

std::vector<double> numbers(JSContext* ctx, JSValueConst list) {
  int64_t n = 0;
  JS_GetLength(ctx, list, &n);
  std::vector<double> out(n);
  for (int64_t i = 0; i < n; i++) {
    JSValue v = JS_GetPropertyUint32(ctx, list, i);
    out[i] = num(ctx, v);
    JS_FreeValue(ctx, v);
  }
  return out;
}

JSValue array(JSContext* ctx, const std::vector<double>& values) {
  JSValue out = JS_NewArray(ctx);
  for (size_t i = 0; i < values.size(); i++) {
    JS_SetPropertyUint32(ctx, out, i, JS_NewFloat64(ctx, values[i]));
  }
  return out;
}

template <typename T>
JSValue wrap(JSContext* ctx, JSClassID id, T value) {
  JSValue v = JS_NewObjectClass(ctx, id);
  if (!JS_IsException(v)) JS_SetOpaque(v, new T(std::move(value)));
  return v;
}

const char* problem(Manifold::Error e) {
  switch (e) {
    case Manifold::Error::NotManifold:
      return "the surface is not closed: every edge must join exactly two triangles";
    case Manifold::Error::NonFiniteVertex:
      return "a coordinate is not a number";
    default:
      return "the geometry is not valid";
  }
}

JSValue solid(JSContext* ctx, const Manifold& m) {
  const Manifold::Error status = m.Status();
  if (status != Manifold::Error::NoError) return JS_ThrowRangeError(ctx, "%s", problem(status));
  return wrap(ctx, solidClass, m);
}

JSValue shape(JSContext* ctx, CrossSection s) { return wrap(ctx, shapeClass, std::move(s)); }

Manifold* asSolid(JSContext* ctx, JSValueConst v) {
  return static_cast<Manifold*>(JS_GetOpaque2(ctx, v, solidClass));
}

CrossSection* asShape(JSContext* ctx, JSValueConst v) {
  return static_cast<CrossSection*>(JS_GetOpaque2(ctx, v, shapeClass));
}

template <typename T>
bool list(JSContext* ctx, JSValueConst v, T* (*as)(JSContext*, JSValueConst), std::vector<T>& out) {
  int64_t n = 0;
  JS_GetLength(ctx, v, &n);
  for (int64_t i = 0; i < n; i++) {
    JSValue item = JS_GetPropertyUint32(ctx, v, i);
    T* got = as(ctx, item);
    if (got) out.push_back(*got);
    JS_FreeValue(ctx, item);
    if (!got) return false;
  }
  return true;
}

// contours reads [[x, y, x, y, ...], ...].
Polygons contours(JSContext* ctx, JSValueConst v) {
  Polygons out;
  int64_t n = 0;
  JS_GetLength(ctx, v, &n);
  for (int64_t i = 0; i < n; i++) {
    JSValue item = JS_GetPropertyUint32(ctx, v, i);
    const std::vector<double> flat = numbers(ctx, item);
    JS_FreeValue(ctx, item);
    SimplePolygon ring;
    for (size_t k = 0; k + 1 < flat.size(); k += 2) ring.push_back({flat[k], flat[k + 1]});
    out.push_back(std::move(ring));
  }
  return out;
}

JSValue rings(JSContext* ctx, const Polygons& polygons) {
  JSValue out = JS_NewArray(ctx);
  for (size_t i = 0; i < polygons.size(); i++) {
    std::vector<double> flat;
    for (const vec2& p : polygons[i]) {
      flat.push_back(p.x);
      flat.push_back(p.y);
    }
    JS_SetPropertyUint32(ctx, out, i, array(ctx, flat));
  }
  return out;
}

OpType operation(JSContext* ctx, JSValueConst v) {
  switch (integer(ctx, v)) {
    case 1: return OpType::Subtract;
    case 2: return OpType::Intersect;
    default: return OpType::Add;
  }
}

CircularQuality segments(JSContext* ctx, JSValueConst v) {
  CircularQuality q;
  q.segments = integer(ctx, v);
  return q;
}

#define NATIVE(name) JSValue name(JSContext* ctx, JSValueConst, int, Args a)
#define SOLID(var, value)              \
  Manifold* var = asSolid(ctx, value); \
  if (!var) return JS_EXCEPTION
#define SHAPE(var, value)                  \
  CrossSection* var = asShape(ctx, value); \
  if (!var) return JS_EXCEPTION

// ---- flat shapes -----------------------------------------------------------

NATIVE(polygon) {
  const Polygons p = contours(ctx, a[0]);
  return shape(ctx, integer(ctx, a[1]) ? CrossSection::NonZero(p) : CrossSection::EvenOdd(p));
}

NATIVE(text) {
  size_t length = 0;
  const char* s = JS_ToCStringLen(ctx, &length, a[0]);
  if (!s) return JS_EXCEPTION;
  double* points = nullptr;
  const int32_t n = textOutline(s, length, num(ctx, a[1]), integer(ctx, a[2]), &points);
  JS_FreeCString(ctx, s);
  if (n < 0) return JS_ThrowRangeError(ctx, "the text has a character the font does not have");
  Polygons out(1);
  for (int32_t i = 0; i < n; i++) {
    if (points[2 * i] != points[2 * i]) out.emplace_back();
    else out.back().push_back({points[2 * i], points[2 * i + 1]});
  }
  free(points);
  return shape(ctx, CrossSection::NonZero(out));
}

NATIVE(offset) {
  SHAPE(s, a[0]);
  const int join = integer(ctx, a[2]);
  return shape(ctx, s->Offset(num(ctx, a[1]),
                              join == 1 ? JoinType::Miter : join == 2 ? JoinType::Square : JoinType::Round,
                              4.0, segments(ctx, a[3])));
}

NATIVE(shapeBoolean) {
  std::vector<CrossSection> items;
  if (!list(ctx, a[0], asShape, items)) return JS_EXCEPTION;
  return shape(ctx, CrossSection::BatchBoolean(items, operation(ctx, a[1])));
}

NATIVE(shapeHull) {
  std::vector<CrossSection> items;
  if (!list(ctx, a[0], asShape, items)) return JS_EXCEPTION;
  return shape(ctx, CrossSection::Hull(items));
}

NATIVE(shapeTransform) {
  SHAPE(s, a[0]);
  const std::vector<double> m = numbers(ctx, a[1]);
  if (m.size() != 6) return JS_ThrowTypeError(ctx, "a flat transform has 6 numbers");
  return shape(ctx, s->Transform({{m[0], m[1]}, {m[2], m[3]}, {m[4], m[5]}}));
}

NATIVE(shapeInfo) {
  SHAPE(s, a[0]);
  const manifold::Rect r = s->Bounds();
  return array(ctx, {s->Area(), r.min.x, r.min.y, r.max.x, r.max.y});
}

NATIVE(shapeRings) {
  SHAPE(s, a[0]);
  return rings(ctx, s->ToPolygons());
}

// fill divides the inside of outlines into triangles, as numbers of their points.
NATIVE(fill) {
  std::vector<double> out;
  for (const manifold::ivec3& t : manifold::Triangulate(contours(ctx, a[0]))) out.insert(out.end(), {double(t[0]), double(t[1]), double(t[2])});
  return array(ctx, out);
}

// ---- solids ----------------------------------------------------------------

NATIVE(cube) { return solid(ctx, Manifold::Cube({num(ctx, a[0]), num(ctx, a[1]), num(ctx, a[2])})); }

NATIVE(cylinder) {
  return solid(ctx, Manifold::Cylinder(num(ctx, a[0]), num(ctx, a[1]), num(ctx, a[2]), segments(ctx, a[3])));
}

NATIVE(sphere) { return solid(ctx, Manifold::Sphere(num(ctx, a[0]), segments(ctx, a[1]))); }

NATIVE(extrude) {
  SHAPE(s, a[0]);
  return solid(ctx, Manifold::Extrude(s->ToPolygons(), num(ctx, a[1]), integer(ctx, a[2]), num(ctx, a[3]),
                                      {num(ctx, a[4]), num(ctx, a[5])}));
}

NATIVE(revolve) {
  SHAPE(s, a[0]);
  return solid(ctx, Manifold::Revolve(s->ToPolygons(), segments(ctx, a[1]), num(ctx, a[2])));
}

NATIVE(mesh) {
  manifold::MeshGL64 m;
  m.numProp = 3;
  m.vertProperties = numbers(ctx, a[0]);
  for (double i : numbers(ctx, a[1])) m.triVerts.push_back(static_cast<uint64_t>(i));
  return solid(ctx, Manifold(m.Merge()));
}

NATIVE(boolean) {
  std::vector<Manifold> items;
  if (!list(ctx, a[0], asSolid, items)) return JS_EXCEPTION;
  return solid(ctx, Manifold::BatchBoolean(items, operation(ctx, a[1])));
}

NATIVE(hull) {
  std::vector<Manifold> items;
  if (!list(ctx, a[0], asSolid, items)) return JS_EXCEPTION;
  return solid(ctx, Manifold::Hull(items));
}

NATIVE(transform) {
  SOLID(s, a[0]);
  const std::vector<double> m = numbers(ctx, a[1]);
  if (m.size() != 12) return JS_ThrowTypeError(ctx, "a transform has 12 numbers");
  return solid(ctx, s->Transform({{m[0], m[1], m[2]}, {m[3], m[4], m[5]}, {m[6], m[7], m[8]}, {m[9], m[10], m[11]}}));
}

// trim keeps what lies on the side the normal points to.
NATIVE(trim) {
  SOLID(s, a[0]);
  const std::vector<double> n = numbers(ctx, a[1]);
  if (n.size() != 3) return JS_ThrowTypeError(ctx, "a plane needs a normal of 3 numbers");
  return solid(ctx, s->TrimByPlane({n[0], n[1], n[2]}, num(ctx, a[2])));
}

NATIVE(slice) {
  SOLID(s, a[0]);
  return shape(ctx, CrossSection(s->Slice(num(ctx, a[1]))));
}

NATIVE(project) {
  SOLID(s, a[0]);
  return shape(ctx, CrossSection(s->Project()));
}

NATIVE(refine) {
  SOLID(s, a[0]);
  return solid(ctx, s->RefineToLength(num(ctx, a[1])));
}

// tag marks a solid's surface with a new number, which emit reports for every
// face that stems from it. It returns [solid, number].
NATIVE(tag) {
  SOLID(s, a[0]);
  const Manifold tagged = s->AsOriginal();
  JSValue out = JS_NewArray(ctx);
  JS_SetPropertyUint32(ctx, out, 0, solid(ctx, tagged));
  JS_SetPropertyUint32(ctx, out, 1, JS_NewFloat64(ctx, tagged.OriginalID()));
  return out;
}

// directions says which way every triangle faces. One thinner than 0.01 mm does
// not know, so it takes the direction of its neighbour across its longest side.
std::vector<vec3> directions(const manifold::MeshGL64& m, const std::vector<uint64_t>& same, const std::vector<vec3>& cross) {
  const size_t triangles = cross.size();
  const auto at = [&](size_t corner) {
    const size_t i = m.triVerts[corner] * m.numProp;
    return vec3(m.vertProperties[i], m.vertProperties[i + 1], m.vertProperties[i + 2]);
  };
  const auto side = [&](size_t t, int k) { return std::pair(same[m.triVerts[3 * t + k]], same[m.triVerts[3 * t + (k + 1) % 3]]); };
  std::map<std::pair<uint64_t, uint64_t>, size_t> owner;
  std::vector<vec3> out(triangles, vec3(0.0));
  std::vector<size_t> thin;
  for (size_t t = 0; t < triangles; t++) {
    const double doubled = la::length(cross[t]);
    double longest = 1e-12;
    for (int k = 0; k < 3; k++) {
      owner[side(t, k)] = t;
      longest = std::max(longest, la::length(at(3 * t + (k + 1) % 3) - at(3 * t + k)));
    }
    if (doubled / longest < 0.01) thin.push_back(t);
    else out[t] = cross[t] / doubled;
  }
  for (bool changed = true; changed;) {
    changed = false;
    for (const size_t t : thin) {
      if (la::length(out[t]) > 0) continue;
      int widest = 0;
      double longest = 0;
      for (int k = 0; k < 3; k++) {
        const double l = la::length(at(3 * t + (k + 1) % 3) - at(3 * t + k));
        if (l > longest) longest = l, widest = k;
      }
      const auto [from, to] = side(t, widest);
      const auto next = owner.find({to, from});
      if (next == owner.end() || la::length(out[next->second]) == 0) continue;
      out[t] = out[next->second];
      changed = true;
    }
  }
  return out;
}

// inset moves the surface inwards: every point to where the planes around it
// meet once they have moved. That is exact and quick, but it turns the surface
// inside out where the body has no room for it; then the body is eroded with a
// ball instead, which always works and takes seconds.
NATIVE(inset) {
  SOLID(s, a[0]);
  const double by = num(ctx, a[1]);
  manifold::MeshGL64 m = Manifold(*s).AsOriginal().GetMeshGL64();
  const size_t points = m.NumVert(), triangles = m.NumTri();
  const auto at = [&](uint64_t i) {
    return vec3(m.vertProperties[i * m.numProp], m.vertProperties[i * m.numProp + 1], m.vertProperties[i * m.numProp + 2]);
  };
  const auto normalOf = [&](size_t t) {
    const vec3 p = at(m.triVerts[3 * t]);
    return la::cross(at(m.triVerts[3 * t + 1]) - p, at(m.triVerts[3 * t + 2]) - p);
  };
  // Points that differ only in their properties move together.
  std::vector<uint64_t> same(points);
  for (size_t i = 0; i < points; i++) same[i] = i;
  for (size_t i = 0; i < m.mergeFromVert.size(); i++) same[m.mergeFromVert[i]] = m.mergeToVert[i];
  std::vector<vec3> before(triangles);
  for (size_t t = 0; t < triangles; t++) before[t] = normalOf(t);
  const std::vector<vec3> facing = directions(m, same, before);
  std::vector<manifold::mat3> planes(points, manifold::mat3(0.0));
  std::vector<vec3> sums(points, vec3(0.0));
  for (size_t t = 0; t < triangles; t++) {
    for (int k = 0; k < 3; k++) {
      const vec3 p = at(m.triVerts[3 * t + k]), n = facing[t];
      const vec3 e = at(m.triVerts[3 * t + (k + 1) % 3]) - p, f = at(m.triVerts[3 * t + (k + 2) % 3]) - p;
      const double angle = 1e-6 + std::atan2(la::length(la::cross(e, f)), la::dot(e, f));
      const uint64_t v = same[m.triVerts[3 * t + k]];
      planes[v] += la::outerprod(n, n) * angle;
      sums[v] += n * angle;
    }
  }
  std::vector<vec3> moved(points);
  for (size_t i = 0; i < points; i++) {
    const uint64_t v = same[i];
    const double weak = 1e-4 * (planes[v][0][0] + planes[v][1][1] + planes[v][2][2]);
    manifold::mat3 system = planes[v];
    for (int k = 0; k < 3; k++) system[k][k] += weak + 1e-12;
    vec3 way = la::mul(la::inverse(system), sums[v] * (1 + 1e-4));
    const double far = la::length(way);
    if (far > 4) way *= 4 / far;
    moved[i] = at(i) - way * by;
  }
  for (size_t i = 0; i < points; i++) {
    for (int k = 0; k < 3; k++) m.vertProperties[i * m.numProp + k] = moved[i][k];
  }
  // Slivers may turn over: they enclose nothing.
  double turned = 0, whole = 0;
  for (size_t t = 0; t < triangles; t++) {
    const double area = la::length(before[t]);
    whole += area;
    if (la::dot(normalOf(t), before[t]) < 0) turned += area;
  }
  if (turned < 2e-3 * whole) {
    const Manifold inner = Manifold(m).Simplify(by / 50);
    if (inner.Status() == Manifold::Error::NoError && inner.Volume() > 0 && (inner - *s).Volume() < 1e-3 * inner.Volume()) {
      return solid(ctx, inner);
    }
  }
  return solid(ctx, s->Simplify(by / 20).MinkowskiDifference(Manifold::Sphere(by, segments(ctx, a[2]))));
}

// Callback runs a script function for the kernel. Once it has thrown, the rest
// of the job is skipped and the script's own error is reported.
struct Callback {
  JSContext* ctx;
  JSValueConst fn;
  bool failed = false;

  JSValue call(const vec3& p) {
    JSValue argv[3] = {JS_NewFloat64(ctx, p.x), JS_NewFloat64(ctx, p.y), JS_NewFloat64(ctx, p.z)};
    JSValue got = JS_Call(ctx, fn, JS_UNDEFINED, 3, argv);
    if (JS_IsException(got)) failed = true;
    return got;
  }
};

NATIVE(warp) {
  SOLID(s, a[0]);
  Callback f{ctx, a[1]};
  const Manifold out = s->Warp([&](vec3& p) {
    if (f.failed) return;
    JSValue got = f.call(p);
    if (f.failed) return;
    const std::vector<double> q = numbers(ctx, got);
    JS_FreeValue(ctx, got);
    if (q.size() == 3) p = {q[0], q[1], q[2]};
  });
  const Manifold::Error status = out.Status();
  if (f.failed) return JS_EXCEPTION;
  if (status != Manifold::Error::NoError) return JS_ThrowRangeError(ctx, "%s", problem(status));
  return solid(ctx, out);
}

// field turns a function that is positive inside the body into a solid.
NATIVE(field) {
  const std::vector<double> b = numbers(ctx, a[1]);
  if (b.size() != 6) return JS_ThrowTypeError(ctx, "bounds need 6 numbers");
  Callback f{ctx, a[0]};
  const Manifold out = Manifold::LevelSet(
      [&](vec3 p) {
        if (f.failed) return 0.0;
        JSValue got = f.call(p);
        if (f.failed) return 0.0;
        const double d = num(ctx, got);
        JS_FreeValue(ctx, got);
        return d;
      },
      {{b[0], b[1], b[2]}, {b[3], b[4], b[5]}}, num(ctx, a[2]), 0, -1, false);
  if (f.failed) return JS_EXCEPTION;
  return solid(ctx, out);
}

// seamFill is what rounds the edge where two bodies meet. For each of them a
// number says whether the edge is seen from outside of it.
NATIVE(seamFill) {
  SOLID(s, a[0]);
  SOLID(other, a[2]);
  bool fits = true;
  const Manifold out = seam::fill({*s, integer(ctx, a[1]) != 0}, {*other, integer(ctx, a[3]) != 0}, num(ctx, a[4]), fits);
  if (!fits) return JS_ThrowRangeError(ctx, "this radius is too small for so long a seam: blend smaller pieces, or take a larger one");
  return solid(ctx, out);
}

NATIVE(split) {
  SOLID(s, a[0]);
  JSValue out = JS_NewArray(ctx);
  uint32_t i = 0;
  for (const Manifold& piece : s->Decompose()) JS_SetPropertyUint32(ctx, out, i++, solid(ctx, piece));
  return out;
}

// ---- measuring -------------------------------------------------------------

NATIVE(info) {
  SOLID(s, a[0]);
  const manifold::Box b = s->BoundingBox();
  const bool empty = s->IsEmpty();
  return array(ctx, {s->Volume(), s->SurfaceArea(), static_cast<double>(s->Genus()),
                     static_cast<double>(s->NumTri()), empty ? 0 : b.min.x, empty ? 0 : b.min.y,
                     empty ? 0 : b.min.z, empty ? 0 : b.max.x, empty ? 0 : b.max.y, empty ? 0 : b.max.z});
}

NATIVE(gap) {
  SOLID(s, a[0]);
  SOLID(other, a[1]);
  return JS_NewFloat64(ctx, s->MinGap(*other, num(ctx, a[2])));
}

NATIVE(ray) {
  SOLID(s, a[0]);
  const std::vector<double> p = numbers(ctx, a[1]);
  if (p.size() != 6) return JS_ThrowTypeError(ctx, "a ray needs 6 numbers");
  const vec3 from(p[0], p[1], p[2]), to(p[3], p[4], p[5]);
  std::vector<double> out;
  for (const manifold::RayHit& h : s->RayCast(from, to)) out.push_back(h.distance * la::length(to - from));
  return array(ctx, out);
}

vec3 corner(const manifold::MeshGL& m, uint32_t i) {
  const float* p = &m.vertProperties[static_cast<size_t>(i) * m.numProp];
  return {p[0], p[1], p[2]};
}

// skin measures the surface: the thinnest wall up to a limit as [thickness, x,
// y, z], the area that faces down steeper than a cosine and does not lie on the
// bed as [area, x, y, z], and the area lying on the bed. Only walls with
// parallel sides count, or every sharp edge would read as a thin wall.
NATIVE(skin) {
  SOLID(s, a[0]);
  const double limit = num(ctx, a[1]), steep = num(ctx, a[2]), bed = num(ctx, a[3]);
  constexpr size_t kMaxProbes = 6000;
  constexpr double kSliver = 0.05, kCrack = 0.01;
  const manifold::MeshGL m = s->GetMeshGL();
  const size_t triangles = m.NumTri(), stride = triangles / kMaxProbes + 1;
  double thinnest = limit, overhang = 0, contact = 0, worst = 0;
  vec3 thinAt(0.0), overhangAt(0.0);
  for (size_t t = 0; t < triangles; t++) {
    const vec3 p = corner(m, m.triVerts[3 * t]), q = corner(m, m.triVerts[3 * t + 1]),
               r = corner(m, m.triVerts[3 * t + 2]);
    const vec3 cross = la::cross(q - p, r - p);
    const double doubled = la::length(cross);
    if (doubled < 1e-9) continue;
    const vec3 normal = cross / doubled, middle = (p + q + r) / 3.0;
    if (normal.z < -0.999 && middle.z < bed + 0.02) {
      contact += doubled / 2;
    } else if (normal.z < -steep) {
      overhang += doubled / 2;
      if (doubled > worst) worst = doubled, overhangAt = middle;
    }
    if (t % stride) continue;
    const vec3 from = middle - normal * 1e-4;
    const std::vector<manifold::RayHit> hits = s->RayCast(from, from - normal * limit);
    for (size_t i = 0; i < hits.size(); i++) {
      if (hits[i].crossing > 0) continue;
      const double d = hits[i].distance * limit;
      // Finer than this is rounding, neither a wall nor the end of one.
      if (d < kSliver || (i + 1 < hits.size() && hits[i + 1].distance * limit - d < kCrack)) continue;
      if (d < thinnest && la::dot(hits[i].normal, normal) < -0.95) thinnest = d, thinAt = middle;
      break;
    }
  }
  return array(ctx, {thinnest, thinAt.x, thinAt.y, thinAt.z, overhang, overhangAt.x, overhangAt.y,
                     overhangAt.z, contact});
}

// emit appends a solid's mesh to the output: counts of vertices and triangles,
// then positions as float32 and corners as uint32. It returns which tag the
// triangles stem from, as [tag, first triangle, ...].
NATIVE(emit) {
  SOLID(s, a[0]);
  const manifold::MeshGL m = s->GetMeshGL();
  const uint32_t counts[2] = {static_cast<uint32_t>(m.NumVert()), static_cast<uint32_t>(m.NumTri())};
  output.append(reinterpret_cast<const char*>(counts), sizeof counts);
  for (uint32_t i = 0; i < counts[0]; i++) {
    output.append(reinterpret_cast<const char*>(&m.vertProperties[static_cast<size_t>(i) * m.numProp]),
                  3 * sizeof(float));
  }
  output.append(reinterpret_cast<const char*>(m.triVerts.data()), m.triVerts.size() * sizeof(uint32_t));
  std::vector<double> runs;
  for (size_t i = 0; i < m.runOriginalID.size(); i++) {
    runs.push_back(m.runOriginalID[i]);
    runs.push_back(m.runIndex[i] / 3);
  }
  return array(ctx, runs);
}

const JSCFunctionListEntry functions[] = {
    JS_CFUNC_DEF("polygon", 2, polygon),
    JS_CFUNC_DEF("text", 3, text),
    JS_CFUNC_DEF("offset", 4, offset),
    JS_CFUNC_DEF("shapeBoolean", 2, shapeBoolean),
    JS_CFUNC_DEF("shapeHull", 1, shapeHull),
    JS_CFUNC_DEF("shapeTransform", 2, shapeTransform),
    JS_CFUNC_DEF("shapeInfo", 1, shapeInfo),
    JS_CFUNC_DEF("shapeRings", 1, shapeRings),
    JS_CFUNC_DEF("fill", 1, fill),
    JS_CFUNC_DEF("cube", 3, cube),
    JS_CFUNC_DEF("cylinder", 4, cylinder),
    JS_CFUNC_DEF("sphere", 2, sphere),
    JS_CFUNC_DEF("extrude", 6, extrude),
    JS_CFUNC_DEF("revolve", 3, revolve),
    JS_CFUNC_DEF("mesh", 2, mesh),
    JS_CFUNC_DEF("boolean", 2, boolean),
    JS_CFUNC_DEF("hull", 1, hull),
    JS_CFUNC_DEF("transform", 2, transform),
    JS_CFUNC_DEF("trim", 3, trim),
    JS_CFUNC_DEF("slice", 2, slice),
    JS_CFUNC_DEF("project", 1, project),
    JS_CFUNC_DEF("refine", 2, refine),
    JS_CFUNC_DEF("inset", 3, inset),
    JS_CFUNC_DEF("tag", 1, tag),
    JS_CFUNC_DEF("warp", 2, warp),
    JS_CFUNC_DEF("field", 3, field),
    JS_CFUNC_DEF("seamFill", 5, seamFill),
    JS_CFUNC_DEF("split", 1, split),
    JS_CFUNC_DEF("info", 1, info),
    JS_CFUNC_DEF("gap", 3, gap),
    JS_CFUNC_DEF("ray", 2, ray),
    JS_CFUNC_DEF("skin", 4, skin),
    JS_CFUNC_DEF("emit", 1, emit),
};

// ---- running ---------------------------------------------------------------

std::string property(JSContext* ctx, JSValueConst v, const char* name) {
  JSValue p = JS_GetPropertyStr(ctx, v, name);
  std::string out;
  if (!JS_IsUndefined(p)) {
    if (const char* s = JS_ToCString(ctx, p)) {
      out = s;
      JS_FreeCString(ctx, s);
    }
  }
  JS_FreeValue(ctx, p);
  return out;
}

void fail(JSContext* ctx) {
  JSValue e = JS_GetException(ctx);
  std::string message;
  if (const char* s = JS_ToCString(ctx, e)) {
    message = s;
    JS_FreeCString(ctx, s);
  }
  output = message + "\n" + (JS_IsObject(e) ? property(ctx, e, "stack") : "");
  JS_FreeValue(ctx, e);
}

JSContext* open(JSRuntime* rt) {
  JS_SetMaxStackSize(rt, kScriptStack);
  JS_NewClassID(rt, &solidClass);
  JS_NewClassID(rt, &shapeClass);
  JSClassDef solidDef = {"Solid", [](JSRuntime*, JSValueConst v) {
                           delete static_cast<Manifold*>(JS_GetOpaque(v, solidClass));
                         }};
  JSClassDef shapeDef = {"Shape", [](JSRuntime*, JSValueConst v) {
                           delete static_cast<CrossSection*>(JS_GetOpaque(v, shapeClass));
                         }};
  JS_NewClass(rt, solidClass, &solidDef);
  JS_NewClass(rt, shapeClass, &shapeDef);
  JSContext* ctx = JS_NewContext(rt);
  JSValue global = JS_GetGlobalObject(ctx);
  JSValue kernel = JS_NewObject(ctx);
  JS_SetPropertyFunctionList(ctx, kernel, functions, sizeof functions / sizeof functions[0]);
  JS_SetPropertyStr(ctx, global, "kernel", kernel);
  JS_FreeValue(ctx, global);
  return ctx;
}

bool eval(JSContext* ctx, const char* source, size_t length, const char* name, std::string* result) {
  JSValue v = JS_Eval(ctx, source, length, name, JS_EVAL_TYPE_GLOBAL | JS_EVAL_FLAG_STRICT);
  const bool ok = !JS_IsException(v);
  if (!ok) {
    fail(ctx);
  } else if (result) {
    size_t n = 0;
    if (const char* s = JS_ToCStringLen(ctx, &n, v)) {
      result->assign(s, n);
      JS_FreeCString(ctx, s);
    }
  }
  JS_FreeValue(ctx, v);
  return ok;
}

}  // namespace

// Manifold throws only when it is out of memory or finds itself wrong. There is
// no unwinding in WebAssembly, so that ends the module; the host opens a new one.
extern "C" {
void* __cxa_allocate_exception(size_t n) { return malloc(n); }
void __cxa_throw(void*, void*, void (*)(void*)) { abort(); }
}

// The calls of the host. Sources are NUL-terminated, as QuickJS wants.
extern "C" {

__attribute__((export_name("cad_alloc"))) void* cad_alloc(size_t n) { return malloc(n); }

// cad_eval runs one source after the other in the same script world; the
// first call opens it. It returns 1 when the source ran and 0 when it threw,
// and leaves the value or the error (message, newline, stack) as the output,
// behind the meshes that were emitted.
__attribute__((export_name("cad_eval"))) int32_t cad_eval(const char* source, size_t length, const char* name) {
  static JSContext* ctx = open(JS_NewRuntime());
  std::string result;
  output.clear();
  if (!eval(ctx, source, length, name, &result)) return 0;
  output += result;
  const uint32_t n = result.size();
  output.append(reinterpret_cast<const char*>(&n), sizeof n);
  return 1;
}

__attribute__((export_name("cad_output"))) const char* cad_output() { return output.data(); }
__attribute__((export_name("cad_output_size"))) size_t cad_output_size() { return output.size(); }
}
