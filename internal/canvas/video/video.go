// Package video makes films from pictures: MP4 files with H.264, which browsers,
// phones and messengers play. It needs no program beside the server.
package video

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
)

// Type is the content type of a finished film.
const Type = "video/mp4"

// keySeconds is how far apart the pictures are that a player can jump to.
const keySeconds = 2

// The kinds of units in a stream that matter here.
const (
	unitKey      = 5
	unitSequence = 7
	unitPictures = 8
)

// Film is a film in the making. Close it when done, finished or not.
type Film struct {
	encoder            *encoder
	size               image.Point
	rate               int
	sequence, pictures []byte
	samples            []sample
}

// New begins a film of a size, with rate pictures per second.
func New(ctx context.Context, size image.Point, rate int) (*Film, error) {
	if size.X <= 0 || size.Y <= 0 || size.X%2 != 0 || size.Y%2 != 0 {
		return nil, fmt.Errorf("a film needs an even width and height, not %d × %d", size.X, size.Y)
	}
	encoder, err := newEncoder(ctx, size, keySeconds*rate)
	if err != nil {
		return nil, err
	}
	return &Film{encoder: encoder, size: size, rate: rate}, nil
}

// Add appends a picture. It has to be as large as the film and opaque.
func (f *Film) Add(ctx context.Context, picture *image.NRGBA) error {
	if picture.Rect.Size() != f.size {
		return fmt.Errorf("a picture of %v does not fit a film of %v", picture.Rect.Size(), f.size)
	}
	units, err := f.encoder.add(ctx, picture)
	if err != nil {
		return err
	}
	var next sample
	for _, unit := range units {
		if len(unit) == 0 {
			continue
		}
		switch kind := unit[0] & 31; kind {
		case unitSequence:
			f.sequence = unit
		case unitPictures:
			f.pictures = unit
		default:
			next.key = next.key || kind == unitKey
			next.data = append(binary.BigEndian.AppendUint32(next.data, uint32(len(unit))), unit...)
		}
	}
	f.samples = append(f.samples, next)
	return nil
}

// File is the film so far.
func (f *Film) File() ([]byte, error) {
	if len(f.sequence) < 4 || len(f.pictures) == 0 {
		return nil, errors.New("there is no picture in this film")
	}
	return mp4(f.size, f.rate, f.sequence, f.pictures, f.samples), nil
}

// Close frees the encoder.
func (f *Film) Close(ctx context.Context) { f.encoder.close(ctx) }
