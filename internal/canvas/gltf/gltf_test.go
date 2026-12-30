package gltf

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// TestFile writes two pyramids and reads the file back. The boards and the 3D parts
// test what they put into theirs.
func TestFile(t *testing.T) {
	pyramid := render.Body{Points: []render.Vec{{0, 0, 0}, {2, 0, 0}, {0, 3, 0}, {0, 0, 4}}, Triangles: []uint32{0, 2, 1, 0, 1, 3, 1, 2, 3, 2, 0, 3}}
	f, blue := New(), render.Finish{Metal: 1, Gloss: 0.25}
	first := f.Place("first", render.Vec{}, f.Surface(pyramid, f.Plain("#0000ff", blue), nil))
	corner := func(p render.Vec) [2]float64 { return [2]float64{p[0] / 2, p[1] / 3} }
	second := f.Place("second", render.Vec{10, 0, 0}, f.Surface(pyramid, f.Plain("#0000ff", blue), corner), f.Surface(pyramid, f.Plain("#ff0000", blue), nil))
	data, err := f.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	number := func(at int) int { return int(binary.LittleEndian.Uint32(data[at:])) }
	long := number(12)
	var file struct {
		Scenes []struct{ Nodes []int }
		Nodes  []struct {
			Name        string
			Children    []int
			Translation []float64
		}
		Meshes []struct {
			Primitives []struct {
				Attributes        map[string]int
				Indices, Material int
			}
		}
		Materials []any
		Accessors []struct {
			BufferView, Count int
			Min, Max          []float64
		}
		BufferViews []struct{ ByteOffset, ByteLength int }
	}
	if err := json.Unmarshal(data[20:20+long], &file); err != nil {
		t.Fatal(err)
	}
	if string(data[:4]) != "glTF" || number(4) != 2 || number(8) != len(data) || number(20+long) != len(data)-28-long || len(data)%4 != 0 {
		t.Errorf("the lengths in the header are wrong: % x", data[:20])
	}
	model := file.Nodes[file.Scenes[0].Nodes[0]]
	if len(model.Children) != 2 || file.Nodes[first].Name != "first" || file.Nodes[second].Translation[0] != 10 {
		t.Errorf("nodes %+v", file.Nodes)
	}
	if len(file.Materials) != 2 {
		t.Errorf("%d materials for two colors", len(file.Materials))
	}
	surface := file.Meshes[1].Primitives[0]
	points, spots := file.Accessors[surface.Attributes["POSITION"]], file.Accessors[surface.Attributes["TEXCOORD_0"]]
	if points.Count != 12 || points.Max[2] != 4 || spots.Count != points.Count || spots.Max[0] != 1 || file.Accessors[surface.Indices].Count != 12 {
		t.Errorf("points %+v, spots %+v", points, spots)
	}
	view := file.BufferViews[points.BufferView]
	last := math.Float32frombits(binary.LittleEndian.Uint32(data[28+long+view.ByteOffset+view.ByteLength-4:]))
	if view.ByteLength != 12*points.Count || last != 4 {
		t.Errorf("the last point ends in %v, after %d bytes", last, view.ByteLength)
	}
}
