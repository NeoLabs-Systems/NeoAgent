// Package gltf writes GLB files, which 3D programs and game engines open.
package gltf

import (
	"encoding/binary"
	"encoding/json"
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// Object is a piece of a file, in the words of the format.
type Object = map[string]any

// File is a file in the making. Its pieces refer to each other by number.
type File struct {
	lists  map[string][]Object
	buffer []byte
	placed []int // the nodes of the bodies
	plain  map[look]int
}

type look struct {
	color  string
	finish render.Finish
}

func New() *File { return &File{lists: map[string][]Object{}, plain: map[look]int{}} }

// Add puts a piece into a list of the file, such as "materials", and returns its number.
func (f *File) Add(list string, piece Object) int {
	f.lists[list] = append(f.lists[list], piece)
	return len(f.lists[list]) - 1
}

// Data stores bytes, such as a picture, and returns the number of their view.
func (f *File) Data(data []byte) int {
	view := Object{"buffer": 0, "byteOffset": len(f.buffer), "byteLength": len(data)}
	f.buffer = padded(append(f.buffer, data...), 0)
	return f.Add("bufferViews", view)
}

// widths are how many numbers the kinds have.
var widths = map[string]int{"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4}

// Floats stores a list of a kind, such as VEC3, and returns its number.
func (f *File) Floats(kind string, values []float64) int {
	width := widths[kind]
	data, lo, hi := make([]byte, 0, 4*len(values)), make([]float32, width), make([]float32, width)
	for i, v := range values {
		v, k := float32(v), i%width
		data = binary.LittleEndian.AppendUint32(data, math.Float32bits(v))
		if i < width {
			lo[k], hi[k] = v, v
		}
		lo[k], hi[k] = min(lo[k], v), max(hi[k], v)
	}
	return f.Add("accessors", Object{
		"bufferView": f.Data(data), "componentType": 5126, "count": len(values) / width, "type": kind, "min": lo, "max": hi,
	})
}

// Plain is the material of one color and finish.
func (f *File) Plain(color string, finish render.Finish) int {
	key := look{color, finish}
	at, ok := f.plain[key]
	if !ok {
		c := render.ParseColor(color)
		at = f.Add("materials", Object{"name": color, "pbrMetallicRoughness": Object{
			"baseColorFactor": [4]float64{c[0], c[1], c[2], 1}, "metallicFactor": finish.Metal, "roughnessFactor": 1 - finish.Gloss,
		}})
		f.plain[key] = at
	}
	return at
}

// Surface stores a body and returns it for Place. onPicture says where on the picture
// of its material a point lies, from the upper left corner; it is nil without one.
func (f *File) Surface(b render.Body, material int, onPicture func(render.Vec) [2]float64) Object {
	mesh := b.Mesh()
	flat := func(all []render.Vec) []float64 {
		out := make([]float64, 0, 3*len(all))
		for _, v := range all {
			out = append(out, v[:]...)
		}
		return out
	}
	attributes := Object{"POSITION": f.Floats("VEC3", flat(mesh.Points)), "NORMAL": f.Floats("VEC3", flat(mesh.Normals))}
	if onPicture != nil {
		var spots []float64
		for _, p := range mesh.Points {
			spot := onPicture(p)
			spots = append(spots, spot[:]...)
		}
		attributes["TEXCOORD_0"] = f.Floats("VEC2", spots)
	}
	var corners []byte
	for _, i := range mesh.Triangles {
		corners = binary.LittleEndian.AppendUint32(corners, i)
	}
	return Object{"attributes": attributes, "material": material, "indices": f.Add("accessors", Object{
		"bufferView": f.Data(corners), "componentType": 5125, "count": len(mesh.Triangles), "type": "SCALAR",
	})}
}

// Place puts a thing made of surfaces into the model and returns the number of its node.
func (f *File) Place(name string, at render.Vec, surfaces ...Object) int {
	mesh := f.Add("meshes", Object{"name": name, "primitives": surfaces})
	f.placed = append(f.placed, f.Add("nodes", Object{"name": name, "mesh": mesh, "translation": at}))
	return f.placed[len(f.placed)-1]
}

// Bytes finishes the file. Bodies are in millimetres with z up, while glTF counts in
// metres and has y up, so a node around all of them turns and shrinks the model.
func (f *File) Bytes() ([]byte, error) {
	half := math.Sqrt2 / 2
	model := f.Add("nodes", Object{"name": "model", "children": f.placed, "scale": [3]float64{0.001, 0.001, 0.001}, "rotation": [4]float64{-half, 0, 0, half}})
	scene := Object{
		"asset": Object{"version": "2.0", "generator": "NeoAgent"}, "scene": 0, "scenes": []Object{{"nodes": []int{model}}},
		"buffers": []Object{{"byteLength": len(f.buffer)}},
	}
	for name, list := range f.lists {
		scene[name] = list
	}
	text, err := json.Marshal(scene)
	if err != nil {
		return nil, err
	}
	text = padded(text, ' ')
	out := []byte("glTF")
	number := func(v int) { out = binary.LittleEndian.AppendUint32(out, uint32(v)) }
	number(2)
	number(12 + 8 + len(text) + 8 + len(f.buffer))
	number(len(text))
	out = append(append(out, "JSON"...), text...)
	number(len(f.buffer))
	return append(append(out, "BIN\x00"...), f.buffer...), nil
}

// padded fills data up to four bytes.
func padded(data []byte, with byte) []byte {
	for len(data)%4 != 0 {
		data = append(data, with)
	}
	return data
}
