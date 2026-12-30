// Package parallel runs pieces of work side by side. A panic in a goroutine ends the
// whole server, so here it arrives where the work was asked for and ends only that.
package parallel

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
)

// Panic is what a piece of work panicked with, and where.
type Panic struct {
	Value any
	Stack []byte
}

func (p *Panic) String() string { return fmt.Sprintf("%v\n%s", p.Value, p.Stack) }

// Group is a sync.WaitGroup that hands on a panic.
type Group struct {
	wait  sync.WaitGroup
	mu    sync.Mutex
	broke *Panic // the first one
}

// Go runs a piece of work on its own.
func (g *Group) Go(work func()) {
	g.wait.Go(func() {
		defer func() {
			if broke := Caught(recover()); broke != nil {
				g.mu.Lock()
				defer g.mu.Unlock()
				if g.broke == nil {
					g.broke = broke
				}
			}
		}()
		work()
	})
}

// Wait returns when all pieces are done. If one panicked, it panics.
func (g *Group) Wait() {
	g.wait.Wait()
	if g.broke != nil {
		panic(g.broke)
	}
}

// Caught wraps what recover returned, nil for nothing. It keeps the stack of a panic
// that was handed on.
func Caught(value any) *Panic {
	switch value := value.(type) {
	case nil:
		return nil
	case *Panic:
		return value
	}
	return &Panic{value, debug.Stack()}
}

// Rows runs a function for every number below n on all processors.
func Rows(n int, each func(i int)) {
	var g Group
	workers := min(runtime.GOMAXPROCS(0), n)
	for w := range workers {
		g.Go(func() {
			for i := w; i < n; i += workers {
				each(i)
			}
		})
	}
	g.Wait()
}
