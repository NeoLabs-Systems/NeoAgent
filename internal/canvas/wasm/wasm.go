// Package wasm is for those who start a WebAssembly runtime of their own.
package wasm

import (
	"context"
	"sync"

	"github.com/tetratelabs/wazero"
)

// Ready has to be called before a runtime is made. wazero remembers its own version
// when it makes the first one, without a lock, so two first ones at once are a race.
var Ready = sync.OnceFunc(func() {
	ctx := context.Background()
	_ = wazero.NewRuntime(ctx).Close(ctx)
})
