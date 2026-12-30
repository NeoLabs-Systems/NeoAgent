package datasheet

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/pcbtest"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas/pcb/units"
)

func TestPageText(t *testing.T) {
	t.Parallel()
	d := open(t, pcbtest.Datasheet())
	if d.Pages() != 6 || len(d.Checksum) != 64 {
		t.Fatalf("%d pages with checksum %q", d.Pages(), d.Checksum)
	}
	limits, err := d.Page(3)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"6.1 Absolute Maximum Ratings\n",
		"VIN | Supply voltage | -0.3 | 6.5 | V\n", // the name and its subscript are one word
		"IOUT | Output current | 0 | 500 | mA\n",
	} {
		if !strings.Contains(limits, want) {
			t.Errorf("%q is missing in:\n%s", want, limits)
		}
	}
	if drawing, _ := d.Page(6); !strings.Contains(drawing, "2X 0.95") || !strings.Contains(drawing, "1.9") {
		t.Errorf("the drawing reads:\n%s", drawing)
	}
	for _, number := range []int{0, 7} {
		if _, err := d.Page(number); err == nil {
			t.Errorf("there is a page %d", number)
		}
	}
}

func TestFind(t *testing.T) {
	t.Parallel()
	d := open(t, pcbtest.Datasheet())
	for words, want := range map[string]Hit{
		"absolute maximum ratings":          {3, "6.1 Absolute Maximum Ratings"}, // and not the table of contents
		"dropout voltage max":               {4, "VDO | Dropout voltage, 3.3V ≤ VOUT < 5.0V | 150 | 215 | mV"},
		"capacitor OUT stability":           {5, "Connect a 2.2-µF ceramic capacitor from OUT to GND for stability."},
		"thermal resistance to ambient θJA": {4, "Junction-to-ambient thermal resistance | 231.1 | 92.5 | °C/W"},
	} {
		if found := d.Find(words); len(found) == 0 || found[0].Page != want.Page || units.Plain(found[0].Text) != units.Plain(want.Text) {
			t.Errorf("%s: got %v", words, found[:min(len(found), 3)])
		}
	}
	if found := d.Find("zebra"); len(found) > 0 {
		t.Errorf("a zebra was found: %v", found)
	}
}

func TestFilesThatAreNoDatasheet(t *testing.T) {
	t.Parallel()
	many := &pcbtest.PDF{}
	for range maxPages + 1 {
		many.Page()
	}
	good := pcbtest.Datasheet()
	for name, c := range map[string]struct {
		file []byte
		want string
	}{
		"a web page": {[]byte("<!doctype html><title>Not found</title>"), "no PDF"},
		"nothing":    {nil, "no PDF"},
		"too large":  {make([]byte, maxBytes+1), "more than the 40 MB"},
		"broken":     {[]byte("%PDF-1.4\nand then nothing that makes sense"), "damaged"},
		"a catalog":  {many.Bytes(), "601 pages"},
		"locked":     {bytes.Replace(good, []byte("/Root 1 0 R"), []byte("/Encrypt << /Filter /Standard /V 1 /R 2 /O <"+strings.Repeat("41", 32)+"> /U <"+strings.Repeat("42", 32)+"> /P -4 >> /ID [<00> <00>] /Root 1 0 R"), 1), "locked with a password"},
	} {
		if _, err := shared.Open(t.Context(), c.file); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
	if _, err := shared.Open(t.Context(), good); err != nil {
		t.Errorf("a good file after the bad ones: %v", err)
	}
}

func TestReaderStopsWithItsContext(t *testing.T) {
	t.Parallel()
	open(t, pcbtest.Datasheet()) // the reader runs
	long := &pcbtest.PDF{}
	for range maxPages {
		long.Page()
		for y := range 50 {
			long.Put(60, float64(60+15*y), "a row of a datasheet that nobody has the time to read to its end")
		}
	}
	pdf := long.Bytes()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := shared.Open(ctx, pdf); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("it stopped after %s", took)
	}
	if _, err := shared.Picture(t.Context(), pcbtest.Datasheet(), 1, Part{}); err != nil {
		t.Errorf("the reader does not go on: %v", err)
	}
}

func TestReaderRemembers(t *testing.T) {
	t.Parallel()
	r := &Reader{engine: shared.engine} // it remembers nothing yet
	var first [6]*Document
	var wg sync.WaitGroup
	for i := range first {
		wg.Go(func() {
			d, err := r.Open(t.Context(), pcbtest.Datasheet())
			if err != nil {
				t.Error(err)
			}
			first[i] = d
		})
	}
	wg.Wait()
	if len(r.recent) != 1 {
		t.Errorf("one file is remembered %d times", len(r.recent))
	}
	again, err := r.Open(t.Context(), pcbtest.Datasheet())
	if err != nil || again != r.recent[0] {
		t.Errorf("the file was read again: %v", err)
	}
	for range keep + 1 {
		r.remember(&Document{Checksum: string(rune('a' + len(r.recent)))})
	}
	if len(r.recent) > keep {
		t.Errorf("%d documents are kept", len(r.recent))
	}
}

func TestPicture(t *testing.T) {
	t.Parallel()
	draw := func(number int, part Part) image.Image {
		t.Helper()
		data, err := shared.Picture(t.Context(), pcbtest.Datasheet(), number, part)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	ink := func(img image.Image) (n int) {
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
					n++
				}
			}
		}
		return n
	}
	if whole := draw(6, Part{}); whole.Bounds().Dx() != pictureWidth || ink(whole) == 0 {
		t.Errorf("a page is %v with %d dark pixels", whole.Bounds(), ink(whole))
	}
	// The lower right quarter of the drawing is empty, the upper left one is not.
	if n := ink(draw(6, Part{0.5, 0.75, 1, 1})); n != 0 {
		t.Errorf("an empty part has %d dark pixels", n)
	}
	if img := draw(6, Part{0, 0, 0.5, 0.25}); img.Bounds().Dx() != pictureWidth || ink(img) == 0 {
		t.Errorf("a part is %v with %d dark pixels", img.Bounds(), ink(img))
	}
	for _, bad := range []struct {
		number int
		part   Part
	}{{0, Part{}}, {7, Part{}}, {1, Part{0.5, 0, 0.4, 1}}, {1, Part{0, 0, 2, 1}}} {
		if _, err := shared.Picture(t.Context(), pcbtest.Datasheet(), bad.number, bad.part); err == nil {
			t.Errorf("page %d, part %v was drawn", bad.number, bad.part)
		}
	}
}
