package datasheet

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/klippa-app/go-pdfium"
	pdferrors "github.com/klippa-app/go-pdfium/errors"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/wasm"
)

const (
	memoryPages = 512 << 20 >> 16
	atOnce      = 2 // documents that are read at the same time
	timeLimit   = time.Minute
	idleLimit   = 5 * time.Minute
)

// engine runs PDFium in WebAssembly, without files or a network. A document gets a
// memory of its own that is gone afterwards; the compiled program goes when nobody
// needed it for a while.
type engine struct {
	mu      sync.Mutex
	pool    pdfium.Pool
	users   int
	resting *time.Timer
}

func (e *engine) acquire() (pdfium.Pool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.pool == nil {
		wasm.Ready()
		pool, err := webassembly.Init(webassembly.Config{
			MaxTotal: atOnce, FSConfig: wazero.NewFSConfig(), Stdout: io.Discard, Stderr: io.Discard,
			RuntimeConfig: wazero.NewRuntimeConfig().WithMemoryLimitPages(memoryPages).WithCloseOnContextDone(true).
				WithCoreFeatures(api.CoreFeaturesV2 | experimental.CoreFeaturesExceptionHandling),
		})
		if err != nil {
			return nil, fmt.Errorf("the PDF reader does not start: %w", err)
		}
		e.pool = pool
	}
	if e.resting != nil {
		e.resting.Stop()
	}
	e.users++
	return e.pool, nil
}

func (e *engine) release() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.users--
	if e.users == 0 {
		e.resting = time.AfterFunc(idleLimit, e.rest)
	}
}

// rest gives the compiled program back.
func (e *engine) rest() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.users == 0 && e.pool != nil {
		_ = e.pool.Close()
		e.pool = nil
	}
}

// open reads a document and hands it to use. When ctx ends or time runs out, the
// reader is killed, whatever it was doing.
func (e *engine) open(ctx context.Context, pdf []byte, use func(pdfium.Pdfium, references.FPDF_DOCUMENT) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	pool, err := e.acquire()
	if err != nil {
		return err
	}
	defer e.release()
	reader, err := pool.GetInstanceWithContext(ctx)
	if err != nil {
		return cmp.Or(ctx.Err(), fmt.Errorf("the PDF reader does not start: %w", err))
	}
	// The time is that of the document: a slow machine needs a while to start the reader,
	// and others may be read before it.
	limited, cancel := context.WithTimeout(ctx, timeLimit)
	defer cancel()
	killed := make(chan struct{})
	stop := context.AfterFunc(limited, func() {
		defer close(killed)
		_ = reader.Kill()
	})
	defer func() {
		if stop() {
			_ = reader.Close()
		} else {
			<-killed
		}
	}()
	document, err := reader.OpenDocument(&requests.OpenDocument{File: &pdf})
	switch {
	case errors.Is(err, pdferrors.ErrPassword), errors.Is(err, pdferrors.ErrSecurity):
		return errors.New("this PDF is locked with a password")
	case err != nil:
		return ended(ctx, limited, errors.New("this PDF is damaged and cannot be read"))
	}
	return ended(ctx, limited, use(reader, document.Document))
}

// ended says why reading stopped: a killed reader fails with an error that does not.
func ended(ctx, limited context.Context, err error) error {
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case limited.Err() != nil:
		return fmt.Errorf("this PDF takes longer than %d seconds to read", int(timeLimit.Seconds()))
	}
	return err
}
