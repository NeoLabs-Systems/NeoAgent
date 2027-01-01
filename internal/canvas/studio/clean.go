package studio

import "context"

// layer is one kind of light over the whole picture, and how unsure it is: the
// variance of what was measured.
type layer struct {
	light []vec
	noise []float32
}

func newLayer(pixels int) layer { return layer{make([]vec, pixels), make([]float32, pixels)} }

// sheet is what is known for sure about the surfaces in every pixel.
type sheet struct {
	width, height int
	at            []vec
	// normal is missing if all of it looks up, and made if all is the same. made is the
	// material: how much metal, how rough, and how clear or glowing.
	normal, made []vec
	there        []bool // whether there is anything
	// grain is how large a pixel is at a distance of 1 from the eye.
	eye   vec
	grain float32
}

// rings is how often clean goes over the picture. Each time it looks twice as far.
const rings = 5

// clean smooths away the noise of a light, and nothing else: it averages over places
// that lie on the same surface, are of the same material, and differ no more than their
// noise explains (Dammertz et al. 2010, Schied et al. 2017). upright is how alike the
// directions of two surfaces have to be.
func (s *sheet) clean(ctx context.Context, c Crew, l layer, upright float32) (layer, error) {
	next := newLayer(len(l.light))
	for ring := range rings {
		err := c.rows(ctx, s.height, func(y int) {
			for x := range s.width {
				if i := y*s.width + x; s.there[i] {
					next.light[i], next.noise[i] = s.around(l, x, y, 1<<ring, upright)
				}
			}
		})
		if err != nil {
			return l, err
		}
		l, next = next, l
	}
	return l, nil
}

// around is the mean of a pixel and the eight around it that are step away.
func (s *sheet) around(l layer, x, y, step int, upright float32) (vec, float32) {
	i := y*s.width + x
	own, at, n := l.light[i], s.at[i], vec{z: 1}
	noisy := s.blurred(l.noise, x, y)
	if noisy == 0 { // such as the floor far from everything
		return own, 0
	}
	if s.normal != nil {
		n = s.normal[i]
	}
	bright := own.light()
	unsure := 6*sqrt(noisy) + 1e-4 + 0.002*bright
	apart := 1 / (s.grain * sqrt(square(at.sub(s.eye))) * float32(step) * 1.5)
	sum, noise, weights := own, l.noise[i], float32(1)
	for dy := -step; dy <= step; dy += step {
		if y+dy < 0 || y+dy >= s.height {
			continue
		}
		for dx := -step; dx <= step; dx += step {
			k := i + dy*s.width + dx
			if x+dx < 0 || x+dx >= s.width || k == i || !s.there[k] {
				continue
			}
			rest := abs(l.light[k].light()-bright)/unsure + abs(s.at[k].sub(at).dot(n))*apart
			if s.normal != nil {
				rest += upright*(1-n.dot(s.normal[k])) + 30*square(s.made[i].sub(s.made[k]))
			}
			if rest > 6 {
				continue
			}
			w := 1 - rest/8 // to the eighth, which is nearly e to the minus rest
			w *= w
			w *= w
			w *= w * 0.5
			if dx != 0 && dy != 0 {
				w *= 0.5
			}
			sum, noise, weights = sum.plus(l.light[k], w), noise+w*w*l.noise[k], weights+w
		}
	}
	return sum.scale(1 / weights), noise / (weights * weights)
}

// blurred is the noise around a pixel, which one pixel alone does not know well.
func (s *sheet) blurred(noise []float32, x, y int) float32 {
	var sum, weights float32
	for dy := max(0, y-1); dy <= min(s.height-1, y+1); dy++ {
		for dx := max(0, x-1); dx <= min(s.width-1, x+1); dx++ {
			if k := dy*s.width + dx; s.there[k] {
				w := float32(1)
				if dx == x {
					w *= 2
				}
				if dy == y {
					w *= 2
				}
				sum, weights = sum+w*noise[k], weights+w
			}
		}
	}
	return sum / weights
}
