package parallel

import (
	"strings"
	"sync/atomic"
	"testing"
)

func TestRowsReachesEveryRow(t *testing.T) {
	t.Parallel()
	for _, n := range []int{0, 1, 3, 1000} {
		var sum atomic.Int64
		Rows(n, func(i int) { sum.Add(int64(i + 1)) })
		if want := int64(n) * int64(n+1) / 2; sum.Load() != want {
			t.Errorf("%d rows add up to %d, want %d", n, sum.Load(), want)
		}
	}
}

func TestPanicArrivesWhereTheWorkWasAskedFor(t *testing.T) {
	t.Parallel()
	defer func() {
		broke := Caught(recover())
		if broke == nil || broke.Value != "row 3" || !strings.Contains(string(broke.Stack), "parallel_test.go") {
			t.Errorf("got %v", broke)
		}
	}()
	var outer Group
	outer.Go(func() {
		Rows(5, func(i int) {
			if i == 3 {
				panic("row 3")
			}
		})
	})
	outer.Wait()
}
