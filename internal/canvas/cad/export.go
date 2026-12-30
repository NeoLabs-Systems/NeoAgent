package cad

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/gltf"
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

// plastic is how printed parts look in other programs.
var plastic = render.Finish{Gloss: 0.4}

// glb writes the model with its motion for other 3D programs.
func glb(m model) ([]byte, error) {
	f := gltf.New()
	var samplers, channels []gltf.Object
	times := 0
	if slices.ContainsFunc(m.parts, func(p part) bool { return p.Poses != nil }) {
		moments := make([]float64, m.motion.Frames+1)
		for i := range moments {
			moments[i] = m.motion.Seconds * float64(i) / float64(m.motion.Frames)
		}
		times = f.Floats("SCALAR", moments)
	}
	for i, b := range assembled(m.parts) {
		// A part that moves is written around its pivot, and its node puts it there.
		pivot, poses := m.parts[i].Pivot, m.parts[i].Poses
		node := f.Place(b.Name, pivot, f.Surface(b.Moved(pivot.Scale(-1)), f.Plain(b.Color, plastic), nil))
		if poses == nil {
			continue
		}
		var places, turns []float64
		for _, p := range poses {
			at := pivot.Add(render.Vec{float64(p[0]), float64(p[1]), float64(p[2])})
			places = append(places, at[:]...)
			for _, v := range p[3:] {
				turns = append(turns, float64(v))
			}
		}
		animate := func(path string, values int) {
			samplers = append(samplers, gltf.Object{"input": times, "output": values})
			channels = append(channels, gltf.Object{"sampler": len(samplers) - 1, "target": gltf.Object{"node": node, "path": path}})
		}
		animate("translation", f.Floats("VEC3", places))
		animate("rotation", f.Floats("VEC4", turns))
	}
	if len(channels) > 0 {
		f.Add("animations", gltf.Object{"name": "motion", "samplers": samplers, "channels": channels})
	}
	return f.Bytes()
}
