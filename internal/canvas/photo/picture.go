package photo

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	_ "image/gif" // what a background can be
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"
)

// mostPixels is how large a background picture can be.
const mostPixels = 60 << 20

// hang reads a picture of the user as a background.
func (p Photographer) hang(ctx context.Context, userID int64, reference string) (image.Image, error) {
	unknown := func(err error) error {
		return wrong("there is no background %q: use \"transparent\", \"studio\", a color such as \"#dfe8f0\", two colors from top to bottom, or the path of a picture (%v)", reference, err)
	}
	content, err := p.Files.Read(ctx, userID, reference)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, unknown(err)
	}
	about, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return nil, unknown(err)
	}
	if about.Width*about.Height > mostPixels {
		return nil, wrong("the background %s is too large, with %d x %d pixels", reference, about.Width, about.Height)
	}
	picture, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, unknown(err)
	}
	return upright(picture, turnOf(content)), nil
}

// turnOf reads from a photo how the camera was held, as EXIF numbers it: 1 is upright.
func turnOf(jpeg []byte) int {
	const upright, tag = 1, 0x0112
	if !bytes.HasPrefix(jpeg, []byte{0xff, 0xd8}) {
		return upright
	}
	for at := 2; at+4 <= len(jpeg) && jpeg[at] == 0xff && jpeg[at+1] != 0xda; {
		size := int(binary.BigEndian.Uint16(jpeg[at+2:]))
		if size < 2 || at+2+size > len(jpeg) {
			return upright
		}
		segment, kind := jpeg[at+4:at+2+size], jpeg[at+1]
		at += 2 + size
		notes, ok := bytes.CutPrefix(segment, []byte("Exif\x00\x00"))
		if kind != 0xe1 || !ok || len(notes) < 8 {
			continue
		}
		var order binary.ByteOrder = binary.BigEndian
		if notes[0] == 'I' {
			order = binary.LittleEndian
		}
		first := int(order.Uint32(notes[4:]))
		if first < 8 || first+2 > len(notes) {
			return upright
		}
		for i := range int(order.Uint16(notes[first:])) {
			entry := first + 2 + 12*i
			if entry+12 > len(notes) {
				return upright
			}
			if order.Uint16(notes[entry:]) == tag {
				return int(order.Uint16(notes[entry+8:]))
			}
		}
	}
	return upright
}

// upright turns and mirrors a picture so that it stands as it was taken.
func upright(picture image.Image, turn int) image.Image {
	if turn < 2 || turn > 8 {
		return picture
	}
	from := picture.Bounds()
	wide, high := from.Dx(), from.Dy()
	size := image.Pt(wide, high)
	if turn > 4 { // lying on its side
		size = image.Pt(high, wide)
	}
	out := image.NewNRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		for x := range size.X {
			u, v := x, y
			if turn > 4 {
				u, v = y, x
			}
			if turn == 2 || turn == 3 || turn == 7 || turn == 8 {
				u = wide - 1 - u
			}
			if turn == 3 || turn == 4 || turn == 6 || turn == 7 {
				v = high - 1 - v
			}
			out.Set(x, y, picture.At(from.Min.X+u, from.Min.Y+v))
		}
	}
	return out
}
