package look

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image/png"
	"math"
	"slices"
	"testing"
)

// file is what a program reads from a GLB file.
type file struct {
	Nodes []struct {
		Name string
		Mesh *int
	}
	Meshes []struct {
		Primitives []struct {
			Attributes map[string]int
			Indices    int
			Material   int
		}
	}
	Accessors []struct {
		BufferView, ComponentType, Count int
		Type                             string
		Min, Max                         []float64
	}
	BufferViews []struct{ ByteOffset, ByteLength int }
	Images      []struct{ BufferView int }
	Materials   []any
	Buffers     []struct{ ByteLength int }
}

func TestFileFor3DProgramsIsReadable(t *testing.T) {
	onBoth(t, func(t *testing.T, b Board) {
		data, err := GLB(b)
		if err != nil {
			t.Fatal(err)
		}
		number := func(at int) int { return int(binary.LittleEndian.Uint32(data[at:])) }
		if string(data[:4]) != "glTF" || number(4) != 2 || number(8) != len(data) || len(data)%4 != 0 {
			t.Fatalf("the header is % x for %d bytes", data[:12], len(data))
		}
		long := number(12)
		var f file
		if err := json.Unmarshal(data[20:20+long], &f); err != nil {
			t.Fatal(err)
		}
		if string(data[16:20]) != "JSON" || string(data[24+long:28+long]) != "BIN\x00" || number(20+long) != f.Buffers[0].ByteLength {
			t.Fatal("the pieces of the file are not where they should be")
		}
		buffer := data[28+long:]
		view := func(i int) []byte { v := f.BufferViews[i]; return buffer[v.ByteOffset : v.ByteOffset+v.ByteLength] }

		for _, img := range f.Images {
			if _, err := png.Decode(bytes.NewReader(view(img.BufferView))); err != nil {
				t.Error(err)
			}
		}
		for _, mesh := range f.Meshes {
			for _, p := range mesh.Primitives {
				points, corners := f.Accessors[p.Attributes["POSITION"]], f.Accessors[p.Indices]
				raw := view(points.BufferView)
				if len(raw) != 12*points.Count || len(view(corners.BufferView)) != 4*corners.Count || corners.Count%3 != 0 || p.Material >= len(f.Materials) {
					t.Fatalf("a surface has %d bytes for %d points and %d corners", len(raw), points.Count, corners.Count)
				}
				for i := range 3 * points.Count {
					v := float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:])))
					if v < points.Min[i%3]-1e-5 || v > points.Max[i%3]+1e-5 {
						t.Fatalf("%v is not between %v and %v", v, points.Min[i%3], points.Max[i%3])
					}
				}
				for i, raw := 0, view(corners.BufferView); i < len(raw); i += 4 {
					if at := binary.LittleEndian.Uint32(raw[i:]); int(at) >= points.Count {
						t.Fatalf("corner %d of %d points", at, points.Count)
					}
				}
			}
		}
		for _, part := range Bodies(b) {
			ref := b.Design.Comps[part.Comp].Ref
			if !slices.ContainsFunc(f.Nodes, func(n struct {
				Name string
				Mesh *int
			}) bool {
				return n.Name == ref && n.Mesh != nil
			}) {
				t.Errorf("%s is not in the file", ref)
			}
		}
	})
}
