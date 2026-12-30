package look

import (
	"encoding/binary"
	"math"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/render"
)

// finest is the smallest step between points in the viewer, in mm.
const finest = 0.005

// grainOf is the step with which 16 bits reach everywhere on these bodies.
func grainOf(bodies []render.Body) float64 {
	lo, hi := render.Extent(bodies)
	return max(finest, max(hi[0], hi[1], hi[2], -lo[0], -lo[1], -lo[2])/math.MaxInt16)
}

// solidInfo describes a body in the file of bodies. There, one after the other and
// without gaps but filled up to four bytes each, are for every body: the points in
// steps of the grain as three int16, the normals as three int8 and a zero, and the
// triangles as three uint16, or uint32 if there are more than 65535 points.
type solidInfo struct {
	Comp      int     `json:"comp"` // board.NoComp for the board
	Color     string  `json:"color"`
	Metal     float64 `json:"metal"`
	Rough     float64 `json:"rough"`
	Face      string  `json:"face,omitempty"` // "top" or "back": has a picture on it
	Points    int     `json:"points"`
	Triangles int     `json:"triangles"`
}

// pack appends a surface to the file of bodies.
func pack(to []byte, m render.Mesh, grain float64) []byte {
	fill := func() {
		for len(to)%4 != 0 {
			to = append(to, 0)
		}
	}
	for _, p := range m.Points {
		for _, v := range p {
			to = binary.LittleEndian.AppendUint16(to, uint16(int16(math.Round(v/grain))))
		}
	}
	fill()
	for _, n := range m.Normals {
		to = append(to, byte(int8(math.Round(n[0]*127))), byte(int8(math.Round(n[1]*127))), byte(int8(math.Round(n[2]*127))), 0)
	}
	for _, i := range m.Triangles {
		if len(m.Points) > math.MaxUint16 {
			to = binary.LittleEndian.AppendUint32(to, i)
		} else {
			to = binary.LittleEndian.AppendUint16(to, uint16(i))
		}
	}
	fill()
	return to
}
