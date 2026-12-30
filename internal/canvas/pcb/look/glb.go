package look

import (
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/gltf"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// GLB is the board with its components as one file that 3D programs open.
func GLB(b Board) ([]byte, error) {
	pictures, err := faces(b)
	if err != nil {
		return nil, err
	}
	f := gltf.New()
	// Pictures are smooth from close by and from far away, and end at the edge.
	sampler := f.Add("samplers", gltf.Object{"magFilter": 9729, "minFilter": 9987, "wrapS": 33071, "wrapT": 33071})
	texture := func(name string) gltf.Object {
		picture := f.Add("images", gltf.Object{"mimeType": "image/png", "bufferView": f.Data(pictures[name+".png"].Content)})
		return gltf.Object{"index": f.Add("textures", gltf.Object{"source": picture, "sampler": sampler})}
	}
	plain, walls := plate(b)
	var surfaces []gltf.Object
	for layer, body := range plain {
		name, size := faceNames[layer], b.Layout.Outline
		material := f.Add("materials", gltf.Object{
			"name":                 "board " + name,
			"pbrMetallicRoughness": gltf.Object{"baseColorTexture": texture(name), "metallicRoughnessTexture": texture(name + "-finish")},
			"normalTexture":        texture(name + "-relief"),
			"alphaMode":            "MASK",
		})
		surfaces = append(surfaces, f.Surface(body, material, func(p render.Vec) [2]float64 { return [2]float64{p[0] / size.W, 1 - p[1]/size.H} }))
	}
	add := func(bodies []render.Body) {
		for _, body := range bodies {
			surfaces = append(surfaces, f.Surface(body, f.Plain(body.Color, body.Finish), nil))
		}
	}
	add(walls)
	f.Place(b.Design.Name, render.Vec{}, surfaces...)
	for _, part := range Bodies(b) {
		surfaces = nil
		add(part.Bodies)
		f.Place(b.Design.Comps[part.Comp].Ref, render.Vec{}, surfaces...)
	}
	return f.Bytes()
}
