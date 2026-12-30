package cad

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// stl writes the bodies as one binary STL file.
func stl(bodies []render.Body) []byte {
	var triangles int
	for _, b := range bodies {
		triangles += len(b.Triangles) / 3
	}
	out := make([]byte, 80, 84+50*triangles)
	copy(out, "NeoAgent, millimetres")
	out = binary.LittleEndian.AppendUint32(out, uint32(triangles))
	for _, b := range bodies {
		for t := 0; t < len(b.Triangles); t += 3 {
			p, q, r := b.Corner(t), b.Corner(t+1), b.Corner(t+2)
			for _, v := range [4]render.Vec{q.Sub(p).Cross(r.Sub(p)).Unit(), p, q, r} {
				out = appendVec(out, v)
			}
			out = append(out, 0, 0)
		}
	}
	return out
}

func appendVec(out []byte, v render.Vec) []byte {
	for _, c := range v {
		out = appendFloat(out, c)
	}
	return out
}

func appendFloat(out []byte, v float64) []byte {
	return binary.LittleEndian.AppendUint32(out, math.Float32bits(float32(v)))
}

// threeMF writes the bodies as a 3MF package: named, colored and in millimetres.
func threeMF(bodies []render.Body) ([]byte, error) {
	var model strings.Builder
	model.WriteString(xml.Header + `<model unit="millimeter" xml:lang="en-US" xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02"><resources><basematerials id="1">`)
	for _, b := range bodies {
		fmt.Fprintf(&model, `<base name="%s" displaycolor="%s"/>`, escape(b.Name), escape(strings.ToUpper(b.Color)))
	}
	model.WriteString(`</basematerials>`)
	for i, b := range bodies {
		fmt.Fprintf(&model, `<object id="%d" type="model" name="%s" pid="1" pindex="%d"><mesh><vertices>`, i+2, escape(b.Name), i)
		for _, p := range b.Points {
			model.WriteString(`<vertex x="` + short(p[0]) + `" y="` + short(p[1]) + `" z="` + short(p[2]) + `"/>`)
		}
		model.WriteString(`</vertices><triangles>`)
		for t := 0; t < len(b.Triangles); t += 3 {
			fmt.Fprintf(&model, `<triangle v1="%d" v2="%d" v3="%d"/>`, b.Triangles[t], b.Triangles[t+1], b.Triangles[t+2])
		}
		model.WriteString(`</triangles></mesh></object>`)
	}
	model.WriteString(`</resources><build>`)
	for i := range bodies {
		fmt.Fprintf(&model, `<item objectid="%d"/>`, i+2)
	}
	model.WriteString(`</build></model>`)

	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for _, f := range [][2]string{
		{"[Content_Types].xml", xml.Header + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="model" ContentType="application/vnd.ms-package.3dmanufacturing-3dmodel+xml"/></Types>`},
		{"_rels/.rels", xml.Header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Target="/3D/3dmodel.model" Id="rel0" Type="http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel"/></Relationships>`},
		{"3D/3dmodel.model", model.String()},
	} {
		w, err := archive.Create(f[0])
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(w, f[1]); err != nil {
			return nil, err
		}
	}
	err := archive.Close()
	return out.Bytes(), err
}

func short(v float64) string { return strconv.FormatFloat(math.Round(v*1e5)/1e5, 'f', -1, 64) }

func escape(s string) string {
	var out strings.Builder
	_ = xml.EscapeText(&out, []byte(s)) // a Builder takes everything
	return out.String()
}

// partsList is a table of what has to be printed and bought.
func partsList(parts []part) ([]byte, error) {
	var out bytes.Buffer
	table := csv.NewWriter(&out)
	rows := [][]string{{"part", "group", "count", "made", "x mm", "y mm", "z mm", "volume cm3"}}
	for _, p := range parts {
		made := "printed"
		if p.Bought {
			made = "bought"
		}
		rows = append(rows, []string{p.Name, p.Group, strconv.Itoa(max(1, p.Count)), made, render.Number(p.Size[0]), render.Number(p.Size[1]), render.Number(p.Size[2]), render.Number(p.Volume / 1000)})
	}
	err := table.WriteAll(rows)
	return out.Bytes(), err
}

// glb writes the model as binary glTF for viewers and game engines, which count
// in metres and look along another axis.
func glb(m model) ([]byte, error) {
	type object = map[string]any
	var data []byte
	var views, accessors, meshes, materials, nodes, samplers, channels []object
	// store adds floats of a type and returns the number they are known by.
	store := func(from, count int, kind string, more object) int {
		views = append(views, object{"buffer": 0, "byteOffset": from, "byteLength": len(data) - from})
		one := object{"bufferView": len(views) - 1, "componentType": 5126, "count": count, "type": kind}
		maps.Copy(one, more)
		accessors = append(accessors, one)
		return len(accessors) - 1
	}
	times := 0
	if m.motion != nil {
		for i := range m.motion.Frames + 1 {
			data = appendFloat(data, m.motion.Seconds*float64(i)/float64(m.motion.Frames))
		}
		times = store(0, m.motion.Frames+1, "SCALAR", object{"min": []float64{0}, "max": []float32{float32(m.motion.Seconds)}})
	}
	bodies := assembled(m.parts)
	children := make([]int, len(bodies))
	for i, b := range bodies {
		// A part that moves is written around its pivot, and its node puts it there.
		pivot, poses := m.parts[i].Pivot, m.parts[i].Poses
		b = b.Moved(pivot.Scale(-1))
		lo, hi := b.Bounds()
		start := len(data)
		for k := range b.Triangles {
			data = appendVec(data, b.Corner(k))
		}
		position := store(start, len(b.Triangles), "VEC3", object{"min": float32s(lo), "max": float32s(hi)})
		start = len(data)
		for _, n := range b.Normals() {
			data = appendVec(data, n)
		}
		normal := store(start, len(b.Triangles), "VEC3", nil)
		animate := func(path, kind string) {
			samplers = append(samplers, object{"input": times, "output": store(start, len(poses), kind, nil)})
			channels = append(channels, object{"sampler": len(samplers) - 1, "target": object{"node": i, "path": path}})
		}
		if poses != nil {
			start = len(data)
			for _, p := range poses {
				data = appendVec(data, pivot.Add(render.Vec{float64(p[0]), float64(p[1]), float64(p[2])}))
			}
			animate("translation", "VEC3")
			start = len(data)
			for _, p := range poses {
				for _, v := range p[3:] {
					data = appendFloat(data, float64(v))
				}
			}
			animate("rotation", "VEC4")
		}
		c := render.ParseColor(b.Color)
		materials = append(materials, object{"name": b.Name, "pbrMetallicRoughness": object{
			"baseColorFactor": []float64{c[0], c[1], c[2], 1}, "metallicFactor": 0, "roughnessFactor": 0.6,
		}})
		meshes = append(meshes, object{"name": b.Name, "primitives": []object{{
			"attributes": object{"POSITION": position, "NORMAL": normal}, "material": i,
		}}})
		nodes = append(nodes, object{"name": b.Name, "mesh": i, "translation": pivot})
		children[i] = i
	}
	nodes = append(nodes, object{
		"name": "model", "children": children, "scale": []float64{0.001, 0.001, 0.001},
		"rotation": []float64{-math.Sqrt2 / 2, 0, 0, math.Sqrt2 / 2},
	})
	scene := object{
		"asset": object{"version": "2.0", "generator": "NeoAgent"}, "scene": 0,
		"scenes": []object{{"nodes": []int{len(bodies)}}}, "nodes": nodes, "meshes": meshes, "materials": materials,
		"accessors": accessors, "bufferViews": views, "buffers": []object{{"byteLength": len(data)}},
	}
	if len(channels) > 0 {
		scene["animations"] = []object{{"name": "motion", "samplers": samplers, "channels": channels}}
	}
	head, err := json.Marshal(scene)
	if err != nil {
		return nil, err
	}
	for len(head)%4 != 0 {
		head = append(head, ' ')
	}
	out := []byte("glTF")
	for _, n := range []int{2, 28 + len(head) + len(data), len(head)} {
		out = binary.LittleEndian.AppendUint32(out, uint32(n))
	}
	out = append(append(out, "JSON"...), head...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(data)))
	return append(append(out, "BIN\x00"...), data...), nil
}

func float32s(v render.Vec) []float32 { return []float32{float32(v[0]), float32(v[1]), float32(v[2])} }
