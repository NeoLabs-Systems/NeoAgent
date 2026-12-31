package fileview

import (
	"bytes"
	"image"
	_ "image/gif" // formats that can be made smaller
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// maxPixels is the largest picture that is opened to make a small one of it.
const maxPixels = 24 << 20

// drawing keeps many large pictures from being open at once.
var drawing = make(chan struct{}, 2)

// smaller is the picture at the given width, or nil when it is small enough or
// not one that can be drawn. content is at its start again afterwards.
func smaller(content io.ReadSeeker, width int) (io.ReadSeeker, string) {
	defer func() { _, _ = content.Seek(0, io.SeekStart) }()
	info, _, err := image.DecodeConfig(content)
	if err != nil || info.Width <= width || info.Width*info.Height > maxPixels {
		return nil, ""
	}
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		return nil, ""
	}
	drawing <- struct{}{}
	defer func() { <-drawing }()
	full, _, err := image.Decode(content)
	if err != nil {
		return nil, ""
	}
	small := image.NewRGBA(image.Rect(0, 0, width, max(1, info.Height*width/info.Width)))
	draw.ApproxBiLinear.Scale(small, small.Bounds(), full, full.Bounds(), draw.Src, nil)
	var out bytes.Buffer
	contentType := "image/jpeg"
	if small.Opaque() {
		err = jpeg.Encode(&out, small, &jpeg.Options{Quality: 82})
	} else {
		contentType = "image/png"
		err = png.Encode(&out, small)
	}
	if err != nil {
		return nil, ""
	}
	return bytes.NewReader(out.Bytes()), contentType
}

// Reduced is a picture of at most limit bytes and its type, made smaller when it
// is larger. One that cannot be is returned as it is.
func Reduced(content []byte, contentType string, limit int) ([]byte, string) {
	for width := 2048; len(content) > limit && width >= 512; width /= 2 {
		small, smallType := smaller(bytes.NewReader(content), width)
		if small == nil {
			continue
		}
		if out, err := io.ReadAll(small); err == nil {
			content, contentType = out, smallType
		}
	}
	return content, contentType
}
