package cad

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// stl writes the bodies as one binary STL file.
func stl(bodies []body) []byte {
	var triangles int
	for _, b := range bodies {
		triangles += len(b.triangles) / 3
	}
	out := make([]byte, 80, 84+50*triangles)
	copy(out, "NeoAgent, millimetres")
	out = binary.LittleEndian.AppendUint32(out, uint32(triangles))
	for _, b := range bodies {
		for t := 0; t < len(b.triangles); t += 3 {
			p, q, r := b.corner(t), b.corner(t+1), b.corner(t+2)
			for _, v := range [4]vec{q.sub(p).cross(r.sub(p)).unit(), p, q, r} {
				out = appendVec(out, v)
			}
			out = append(out, 0, 0)
		}
	}
	return out
}

func appendVec(out []byte, v vec) []byte {
	for _, c := range v {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(float32(c)))
	}
	return out
}

// threeMF writes the bodies as a 3MF package: named, colored and in millimetres.
func threeMF(bodies []body) ([]byte, error) {
	var model strings.Builder
	model.WriteString(xml.Header + `<model unit="millimeter" xml:lang="en-US" xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02"><resources><basematerials id="1">`)
	for _, b := range bodies {
		fmt.Fprintf(&model, `<base name="%s" displaycolor="%s"/>`, escape(b.name), escape(strings.ToUpper(b.color)))
	}
	model.WriteString(`</basematerials>`)
	for i, b := range bodies {
		fmt.Fprintf(&model, `<object id="%d" type="model" name="%s" pid="1" pindex="%d"><mesh><vertices>`, i+2, escape(b.name), i)
		for _, p := range b.points {
			model.WriteString(`<vertex x="` + short(p[0]) + `" y="` + short(p[1]) + `" z="` + short(p[2]) + `"/>`)
		}
		model.WriteString(`</vertices><triangles>`)
		for t := 0; t < len(b.triangles); t += 3 {
			fmt.Fprintf(&model, `<triangle v1="%d" v2="%d" v3="%d"/>`, b.triangles[t], b.triangles[t+1], b.triangles[t+2])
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

// glb writes the bodies as binary glTF for viewers and game engines, which
// count in metres and look along another axis.
func glb(bodies []body) ([]byte, error) {
	type object = map[string]any
	var data []byte
	var views, accessors, meshes, materials, nodes []object
	children := make([]int, len(bodies))
	for i, b := range bodies {
		lo, hi := b.bounds()
		count, start := len(b.triangles), len(data)
		for k := range b.triangles {
			data = appendVec(data, b.corner(k))
		}
		for _, n := range b.normals() {
			data = appendVec(data, n)
		}
		views = append(views, object{"buffer": 0, "byteOffset": start, "byteLength": 12 * count},
			object{"buffer": 0, "byteOffset": start + 12*count, "byteLength": 12 * count})
		accessors = append(accessors,
			object{"bufferView": 2 * i, "componentType": 5126, "count": count, "type": "VEC3", "min": float32s(lo), "max": float32s(hi)},
			object{"bufferView": 2*i + 1, "componentType": 5126, "count": count, "type": "VEC3"})
		c := parseColor(b.color)
		materials = append(materials, object{"name": b.name, "pbrMetallicRoughness": object{
			"baseColorFactor": []float64{c[0], c[1], c[2], 1}, "metallicFactor": 0, "roughnessFactor": 0.6,
		}})
		meshes = append(meshes, object{"name": b.name, "primitives": []object{{
			"attributes": object{"POSITION": 2 * i, "NORMAL": 2*i + 1}, "material": i,
		}}})
		nodes = append(nodes, object{"name": b.name, "mesh": i})
		children[i] = i
	}
	nodes = append(nodes, object{
		"name": "model", "children": children, "scale": []float64{0.001, 0.001, 0.001},
		"rotation": []float64{-math.Sqrt2 / 2, 0, 0, math.Sqrt2 / 2},
	})
	head, err := json.Marshal(object{
		"asset": object{"version": "2.0", "generator": "NeoAgent"}, "scene": 0,
		"scenes": []object{{"nodes": []int{len(bodies)}}}, "nodes": nodes, "meshes": meshes, "materials": materials,
		"accessors": accessors, "bufferViews": views, "buffers": []object{{"byteLength": len(data)}},
	})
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

func float32s(v vec) []float32 { return []float32{float32(v[0]), float32(v[1]), float32(v[2])} }
