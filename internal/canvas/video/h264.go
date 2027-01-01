package video

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"image"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/wasm"
)

// The encoder is minih264, compiled to WebAssembly (build/).
//
//go:embed h264.wasm
var program []byte

const (
	memoryPages = 256 << 20 >> 16
	// quantizer is how coarse the pictures are stored: clean edges, and soft
	// shadows without steps.
	quantizer = 16
)

type engine struct {
	runtime wazero.Runtime
	module  wazero.CompiledModule
}

var compiled = sync.OnceValues(func() (engine, error) {
	wasm.Ready()
	ctx := context.Background()
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(memoryPages).WithCloseOnContextDone(true))
	module, err := rt.CompileModule(ctx, program)
	return engine{rt, module}, err
})

var errEncoder = errors.New("the video encoder broke off")

// encoder turns pictures into H.264. It remembers the picture before.
type encoder struct {
	module api.Module
	size   image.Point
	pixels uint32
}

func newEncoder(ctx context.Context, size image.Point, keyEvery int) (*encoder, error) {
	e, err := compiled()
	if err != nil {
		return nil, fmt.Errorf("the video encoder does not start: %w", err)
	}
	module, err := e.runtime.InstantiateModule(ctx, e.module, wazero.NewModuleConfig().WithName(""))
	if err != nil {
		return nil, fmt.Errorf("the video encoder does not start: %w", err)
	}
	at, err := module.ExportedFunction("film_open").Call(ctx, uint64(size.X), uint64(size.Y), uint64(keyEvery))
	if err != nil || at[0] == 0 {
		_ = module.Close(context.WithoutCancel(ctx))
		return nil, errors.Join(errEncoder, err)
	}
	return &encoder{module: module, size: size, pixels: uint32(at[0])}, nil
}

func (e *encoder) close(ctx context.Context) { _ = e.module.Close(context.WithoutCancel(ctx)) }

// add encodes one picture and returns its units.
func (e *encoder) add(ctx context.Context, picture *image.NRGBA) ([][]byte, error) {
	pixels, ok := e.module.Memory().Read(e.pixels, uint32(e.size.X*e.size.Y*3/2))
	if !ok {
		return nil, errEncoder
	}
	toYUV(pixels, picture)
	size, err := e.module.ExportedFunction("film_add").Call(ctx, quantizer)
	if err != nil || int32(size[0]) <= 0 {
		return nil, errors.Join(errEncoder, err, ctx.Err())
	}
	at, err := e.module.ExportedFunction("film_coded").Call(ctx)
	if err != nil {
		return nil, errors.Join(errEncoder, err)
	}
	coded, ok := e.module.Memory().Read(uint32(at[0]), uint32(size[0]))
	if !ok {
		return nil, errEncoder
	}
	return units(coded), nil
}

// units splits a byte stream at its start codes: three zeros (or two) and a one.
func units(stream []byte) [][]byte {
	var out [][]byte
	start := -1
	for i := 0; i+3 <= len(stream); i++ {
		if stream[i] != 0 || stream[i+1] != 0 || stream[i+2] != 1 {
			continue
		}
		if start >= 0 {
			out = append(out, trimmed(stream[start:i]))
		}
		start = i + 3
		i += 2
	}
	if start >= 0 {
		out = append(out, trimmed(stream[start:]))
	}
	return out
}

// trimmed copies a unit without the zeros that belong to the next start code.
func trimmed(unit []byte) []byte {
	for len(unit) > 0 && unit[len(unit)-1] == 0 {
		unit = unit[:len(unit)-1]
	}
	return append([]byte(nil), unit...)
}

// toYUV writes a picture as BT.709 with a quarter of the color samples, which is
// what every player expects.
func toYUV(out []byte, picture *image.NRGBA) {
	w, h := picture.Rect.Dx(), picture.Rect.Dy()
	u, v := out[w*h:w*h*5/4], out[w*h*5/4:]
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			var red, green, blue float32
			for _, at := range [4]image.Point{{X: x, Y: y}, {X: x + 1, Y: y}, {X: x, Y: y + 1}, {X: x + 1, Y: y + 1}} {
				p := picture.Pix[at.Y*picture.Stride+at.X*4:]
				r, g, b := float32(p[0]), float32(p[1]), float32(p[2])
				out[at.Y*w+at.X] = uint8(16.5 + 0.18259*r + 0.61423*g + 0.06201*b)
				red, green, blue = red+r/4, green+g/4, blue+b/4
			}
			at := y/2*(w/2) + x/2
			u[at] = uint8(128.5 - 0.10064*red - 0.33857*green + 0.43922*blue)
			v[at] = uint8(128.5 + 0.43922*red - 0.39894*green - 0.04027*blue)
		}
	}
}
