package video

import (
	"bytes"
	"encoding/binary"
	"image"
)

// A sample is one encoded picture. A key picture needs none before it.
type sample struct {
	data []byte
	key  bool
}

// Times in the file: one picture lasts ticks, and the clock of the whole film
// counts milliseconds.
const (
	ticks       = 512
	clock       = 1000
	videoUnits  = 72 // per inch, as 16.16
	trackID     = 1
	allPictures = 1
)

// box is a part of an MP4 file: its length, its name and what is in it, which
// may be numbers, bytes and other boxes.
func box(name string, parts ...any) []byte {
	var body bytes.Buffer
	for _, part := range parts {
		_ = binary.Write(&body, binary.BigEndian, part) // a Buffer takes everything
	}
	out := binary.BigEndian.AppendUint32(nil, uint32(body.Len()+8))
	return append(append(out, name...), body.Bytes()...)
}

// mp4 puts the samples into a file. The index comes first, so that a player can
// start before it has all of it.
func mp4(size image.Point, rate int, sequence, pictures []byte, samples []sample) []byte {
	var media []byte
	sizes, keys := make([]uint32, len(samples)), []uint32(nil)
	for i, s := range samples {
		sizes[i] = uint32(len(s.data))
		media = append(media, s.data...)
		if s.key {
			keys = append(keys, uint32(i+1))
		}
	}
	kind := box("ftyp", []byte("isom"), uint32(0x200), []byte("isomiso2avc1mp41"))
	index := func(mediaAt int) []byte {
		count := uint32(len(samples))
		table := box("stbl",
			box("stsd", uint32(0), uint32(1), picturesEntry(size, sequence, pictures)),
			box("stts", uint32(0), uint32(1), count, uint32(ticks)),
			box("stss", uint32(0), uint32(len(keys)), keys),
			box("stsc", uint32(0), uint32(1), uint32(1), count, uint32(allPictures)),
			box("stsz", uint32(0), uint32(0), count, sizes),
			box("stco", uint32(0), uint32(1), uint32(mediaAt)),
		)
		length := uint32(len(samples) * clock / rate)
		matrix := []uint32{1 << 16, 0, 0, 0, 1 << 16, 0, 0, 0, 1 << 30}
		return box("moov",
			box("mvhd", uint32(0), uint32(0), uint32(0), uint32(clock), length, uint32(1<<16), uint16(1<<8),
				make([]byte, 10), matrix, make([]byte, 24), uint32(trackID+1)),
			box("trak",
				box("tkhd", uint32(3), uint32(0), uint32(0), uint32(trackID), uint32(0), length, make([]byte, 16), matrix,
					uint32(size.X<<16), uint32(size.Y<<16)),
				box("mdia",
					box("mdhd", uint32(0), uint32(0), uint32(0), uint32(rate*ticks), count*ticks, uint16(0x55c4), uint16(0)),
					box("hdlr", uint32(0), uint32(0), []byte("vide"), make([]byte, 12), []byte("Video\x00")),
					box("minf",
						box("vmhd", uint32(1), make([]byte, 8)),
						box("dinf", box("dref", uint32(0), uint32(1), box("url ", uint32(1)))),
						table,
					),
				),
			),
		)
	}
	// Where the pictures begin depends on the length of the index, which does not
	// depend on where they begin.
	head := append(kind, index(len(kind)+len(index(0))+8)...)
	return append(head, box("mdat", media)...)
}

// picturesEntry says how the pictures are encoded, and that their colors are BT.709.
func picturesEntry(size image.Point, sequence, pictures []byte) []byte {
	return box("avc1", make([]byte, 6), uint16(1), make([]byte, 16), uint16(size.X), uint16(size.Y),
		uint32(videoUnits<<16), uint32(videoUnits<<16), uint32(0), uint16(1), make([]byte, 32), uint16(24), uint16(0xffff),
		box("avcC", []byte{1}, sequence[1:4], []byte{0xff, 0xe1}, uint16(len(sequence)), sequence, []byte{1}, uint16(len(pictures)), pictures),
		box("colr", []byte("nclx"), uint16(1), uint16(1), uint16(1), uint8(0)),
	)
}
