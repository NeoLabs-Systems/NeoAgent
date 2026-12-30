// Package kernel runs CAD scripts: QuickJS and the Manifold geometry library in
// one WebAssembly module (build/), executed by wazero. A script has no files,
// no network and no clock, and every run starts from nothing. Memory and time
// are bounded from outside, so a runaway script costs only itself.
package kernel

import (
	"context"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	wasi "github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/wasm"
)

//go:embed kernel.wasm
var program []byte

const (
	memoryPages = 768 << 20 >> 16
	timeLimit   = 45 * time.Second
)

var (
	// ErrTimeout: the script did not finish in time.
	ErrTimeout = fmt.Errorf("it did not finish within %d seconds", int(timeLimit.Seconds()))
	// ErrCrashed: the script used up its memory or broke the geometry library.
	ErrCrashed = errors.New("it needs more memory than there is, or the geometry library could not cope with it")
)

// ScriptError is an exception the script threw.
type ScriptError struct{ Message, Stack string }

func (e *ScriptError) Error() string { return e.Message }

// Source is a script; its name appears in the stacks of errors.
type Source struct{ Name, Code string }

// Mesh is a closed surface: x, y and z of every point, and three points per
// triangle, counter-clockwise seen from outside.
type Mesh struct {
	Positions []float32
	Triangles []uint32
}

// Kernel is safe for concurrent use.
type Kernel struct {
	open    func() (engine, error)
	running chan struct{}
}

type engine struct {
	runtime wazero.Runtime
	module  wazero.CompiledModule
}

// New prepares a kernel. The module is compiled at the first run, which takes
// about half a second.
func New() *Kernel {
	return &Kernel{
		running: make(chan struct{}, max(1, runtime.NumCPU()/2)),
		open:    sync.OnceValues(func() (engine, error) { return compile(context.Background()) }),
	}
}

func compile(ctx context.Context) (engine, error) {
	wasm.Ready()
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().
		WithMemoryLimitPages(memoryPages).WithCloseOnContextDone(true))
	if _, err := wasi.Instantiate(ctx, rt); err != nil {
		return engine{}, err
	}
	if _, err := rt.NewHostModuleBuilder("host").NewFunctionBuilder().
		WithFunc(textOutline).Export("text_outline").Instantiate(ctx); err != nil {
		return engine{}, err
	}
	module, err := rt.CompileModule(ctx, program)
	return engine{rt, module}, err
}

// Run executes the sources one after the other in one script world. It returns
// what the last one evaluates to, and the meshes that one emitted.
func (k *Kernel) Run(ctx context.Context, sources ...Source) (string, []Mesh, error) {
	e, err := k.open()
	if err != nil {
		return "", nil, fmt.Errorf("the CAD kernel does not start: %w", err)
	}
	select {
	case k.running <- struct{}{}:
		defer func() { <-k.running }()
	case <-ctx.Done():
		return "", nil, ctx.Err()
	}
	limited, cancel := context.WithTimeout(ctx, timeLimit)
	defer cancel()
	module, err := e.runtime.InstantiateModule(limited, e.module, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize"))
	if err != nil {
		return "", nil, stopped(ctx, limited)
	}
	defer module.Close(context.WithoutCancel(ctx))
	var output []byte
	for _, source := range sources {
		output, err = eval(limited, module, source)
		var thrown *ScriptError
		if errors.As(err, &thrown) {
			return "", nil, thrown
		}
		if err != nil {
			return "", nil, stopped(ctx, limited)
		}
	}
	return decode(output)
}

// stopped says why the module died: the caller left, time ran out, or a trap.
func stopped(caller, limited context.Context) error {
	if caller.Err() != nil {
		return caller.Err()
	}
	if limited.Err() != nil {
		return ErrTimeout
	}
	return ErrCrashed
}

func eval(ctx context.Context, m api.Module, source Source) ([]byte, error) {
	code := append([]byte(source.Code), 0)
	input := append(append(code, source.Name...), 0)
	at, err := write(ctx, m, input)
	if err != nil {
		return nil, err
	}
	ok, err := m.ExportedFunction("cad_eval").Call(ctx, uint64(at), uint64(len(source.Code)), uint64(at)+uint64(len(code)))
	if err != nil {
		return nil, err
	}
	output, err := read(ctx, m)
	if err != nil {
		return nil, err
	}
	if ok[0] == 0 {
		message, stack, _ := strings.Cut(string(output), "\n")
		return nil, &ScriptError{Message: message, Stack: stack}
	}
	return output, nil
}

// write copies data into memory the module allocated.
func write(ctx context.Context, m api.Module, data []byte) (uint32, error) {
	at, err := m.ExportedFunction("cad_alloc").Call(ctx, uint64(len(data)))
	if err != nil {
		return 0, err
	}
	if at[0] == 0 || !m.Memory().Write(uint32(at[0]), data) {
		return 0, ErrCrashed
	}
	return uint32(at[0]), nil
}

func read(ctx context.Context, m api.Module) ([]byte, error) {
	at, err := m.ExportedFunction("cad_output").Call(ctx)
	if err != nil {
		return nil, err
	}
	size, err := m.ExportedFunction("cad_output_size").Call(ctx)
	if err != nil {
		return nil, err
	}
	view, ok := m.Memory().Read(uint32(at[0]), uint32(size[0]))
	if !ok {
		return nil, ErrCrashed
	}
	return append([]byte(nil), view...), nil
}

// decode takes an output apart: meshes, then the value, then its length.
func decode(output []byte) (string, []Mesh, error) {
	if len(output) < 4 {
		return "", nil, ErrCrashed
	}
	body, tail := output[:len(output)-4], output[len(output)-4:]
	length := int(binary.LittleEndian.Uint32(tail))
	if length > len(body) {
		return "", nil, ErrCrashed
	}
	value, rest := string(body[len(body)-length:]), body[:len(body)-length]
	var meshes []Mesh
	for len(rest) >= 8 {
		points, triangles := int(binary.LittleEndian.Uint32(rest)), int(binary.LittleEndian.Uint32(rest[4:]))
		rest = rest[8:]
		if len(rest) < 12*(points+triangles) {
			return "", nil, ErrCrashed
		}
		mesh := Mesh{Positions: make([]float32, 3*points), Triangles: make([]uint32, 3*triangles)}
		for i := range mesh.Positions {
			mesh.Positions[i] = math.Float32frombits(binary.LittleEndian.Uint32(rest[4*i:]))
		}
		rest = rest[12*points:]
		for i := range mesh.Triangles {
			mesh.Triangles[i] = binary.LittleEndian.Uint32(rest[4*i:])
		}
		rest = rest[12*triangles:]
		meshes = append(meshes, mesh)
	}
	return value, meshes, nil
}
