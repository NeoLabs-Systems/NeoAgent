package render

// Mesh is a surface as a graphics card wants it: points with their normals, and
// triangles between them.
type Mesh struct {
	Points, Normals []Vec
	Triangles       []uint32
}

// Mesh is the surface of the body. A point on a sharp edge is in it once for each side.
func (b Body) Mesh() Mesh {
	type corner struct{ point, normal [3]float32 }
	small := func(v Vec) [3]float32 { return [3]float32{float32(v[0]), float32(v[1]), float32(v[2])} }
	var out Mesh
	known := map[corner]uint32{}
	for i, normal := range b.Normals() {
		p := b.Corner(i)
		key := corner{small(p), small(normal)}
		at, ok := known[key]
		if !ok {
			at = uint32(len(out.Points))
			known[key] = at
			out.Points, out.Normals = append(out.Points, p), append(out.Normals, normal)
		}
		out.Triangles = append(out.Triangles, at)
	}
	return out
}
