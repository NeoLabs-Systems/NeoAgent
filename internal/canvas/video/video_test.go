package video

import (
	"encoding/binary"
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/canvastest"
)

// inside finds a box of an MP4 file by its path of names.
func inside(t *testing.T, file []byte, path ...string) []byte {
	t.Helper()
	for _, name := range path {
		for {
			if len(file) < 8 {
				t.Fatalf("there is no %s in the file", name)
			}
			size := binary.BigEndian.Uint32(file)
			if string(file[4:8]) == name {
				file = file[8:size]
				break
			}
			file = file[size:]
		}
	}
	return file
}

// TestFilm checks what players and messengers look for in a file.
func TestFilm(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	const rate, pictures = 12, 30
	size := image.Pt(96, 64)
	film, err := New(t.Context(), size, rate)
	if err != nil {
		t.Fatal(err)
	}
	defer film.Close(t.Context())
	if _, err := film.File(); err == nil {
		t.Error("a film without a picture can be saved")
	}
	for i := range pictures {
		picture := image.NewNRGBA(image.Rectangle{Max: size})
		for k := 0; k < len(picture.Pix); k += 4 {
			copy(picture.Pix[k:], []byte{200, 190, 180, 255})
		}
		for y := 20; y < 40; y++ { // something moves
			for x := 2 * i; x < 2*i+20; x++ {
				picture.Set(x, y, color.NRGBA{20, 60, 120, 255})
			}
		}
		if err := film.Add(t.Context(), picture); err != nil {
			t.Fatal(err)
		}
	}
	file, err := film.File()
	if err != nil {
		t.Fatal(err)
	}
	if string(file[4:8]) != "ftyp" {
		t.Errorf("the file begins with %q", file[:12])
	}
	table := []string{"moov", "trak", "mdia", "minf", "stbl"}
	entry := inside(t, file, append(slices.Clone(table), "stsd")...)[8:]
	if string(entry[4:8]) != "avc1" || binary.BigEndian.Uint16(entry[32:]) != 96 || binary.BigEndian.Uint16(entry[34:]) != 64 {
		t.Errorf("the pictures are described as %x", entry[:40])
	}
	head := inside(t, file, "moov", "mvhd")
	if clock, length := binary.BigEndian.Uint32(head[12:]), binary.BigEndian.Uint32(head[16:]); float64(length)/float64(clock) != pictures/float64(rate) {
		t.Errorf("the film lasts %d/%d seconds", length, clock)
	}
	sizes, sum := inside(t, file, append(slices.Clone(table), "stsz")...), 0
	for i := range pictures {
		sum += int(binary.BigEndian.Uint32(sizes[12+4*i:]))
	}
	if media := inside(t, file, "mdat"); binary.BigEndian.Uint32(sizes[8:]) != pictures || sum != len(media) {
		t.Errorf("%d pictures of %d bytes in %d", binary.BigEndian.Uint32(sizes[8:]), sum, len(media))
	}
	keys := inside(t, file, append(slices.Clone(table), "stss")...)
	if binary.BigEndian.Uint32(keys[4:]) != 2 || binary.BigEndian.Uint32(keys[8:]) != 1 || binary.BigEndian.Uint32(keys[12:]) != keySeconds*rate+1 {
		t.Errorf("one can jump to %x", keys)
	}
	// The first picture stands where the index says it does.
	at := binary.BigEndian.Uint32(inside(t, file, append(slices.Clone(table), "stco")...)[8:])
	if kind := file[at+4] & 31; kind != unitKey {
		t.Errorf("the film starts with a unit of kind %d", kind)
	}
}

func TestFilmRefusesWhatDoesNotFit(t *testing.T) {
	canvastest.SkipUnderRace(t)
	t.Parallel()
	if _, err := New(t.Context(), image.Pt(97, 64), 24); err == nil {
		t.Error("a film can have an odd width")
	}
	film, err := New(t.Context(), image.Pt(64, 64), 24)
	if err != nil {
		t.Fatal(err)
	}
	defer film.Close(t.Context())
	if err := film.Add(t.Context(), image.NewNRGBA(image.Rect(0, 0, 64, 32))); err == nil {
		t.Error("a picture of another size fits")
	}
}
