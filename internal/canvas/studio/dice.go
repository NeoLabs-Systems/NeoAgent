package studio

import "math/bits"

// dice throws numbers from 0 to 1 that are spread evenly instead of at random, so that
// a picture gets smooth with few of them. They are Sobol points in an order of their
// own for every question (Burley 2020, "Practical Hash-based Owen Scrambling"). Pixels
// side by side take points that follow each other, so that what one of them lacks the
// other has (Ahmed and Wonka 2020). The same path always gets the same numbers.
type dice struct{ path, thrown uint32 }

// newDice is for one light path of a pixel, out of at most so many, a power of two.
func newDice(x, y, path, most int) dice {
	return dice{path: (spread(uint32(x))|spread(uint32(y))<<1)*uint32(most) + uint32(path)}
}

// spread puts a free bit before every one of the lower 16.
func spread(v uint32) uint32 {
	v = (v | v<<8) & 0x00ff00ff
	v = (v | v<<4) & 0x0f0f0f0f
	v = (v | v<<2) & 0x33333333
	return (v | v<<1) & 0x55555555
}

// sobol is the second Sobol sequence, for every byte of a number. The first one is the
// number written backwards.
var sobol = func() (out [4][256]uint32) {
	column := uint32(1) << 31
	for bit := range 32 {
		for i := range 256 {
			if i>>(bit%8)&1 != 0 {
				out[bit/8][i] ^= column
			}
		}
		column ^= column >> 1
	}
	return out
}()

func (d *dice) pair() (float32, float32) {
	d.thrown++
	seed := hash(d.thrown, 0)
	// i is written backwards here and below, as the shuffle wants it.
	i := shuffled(bits.Reverse32(d.path), seed)
	x := bits.Reverse32(shuffled(bits.Reverse32(i), hash(seed, 1)))
	n := bits.Reverse32(i)
	y := sobol[0][n&255] ^ sobol[1][n>>8&255] ^ sobol[2][n>>16&255] ^ sobol[3][n>>24]
	y = bits.Reverse32(shuffled(bits.Reverse32(y), hash(seed, 2)))
	const most = 1 << 24
	return float32(x>>8) / most, float32(y>>8) / most
}

func (d *dice) one() float32 {
	x, _ := d.pair()
	return x
}

func hash(a, b uint32) uint32 {
	h := a*0x9e3779b9 ^ b*0x85ebca6b
	h ^= h >> 16
	h *= 0x7feb352d
	h ^= h >> 15
	h *= 0x846ca68b
	return h ^ h>>16
}

// shuffled scrambles a number so that each bit only depends on the lower ones.
func shuffled(v, seed uint32) uint32 {
	v += seed
	v ^= v * 0x6c50b47c
	v ^= v * 0xb82f1e52
	v ^= v * 0xc7afe638
	v ^= v * 0x8d22f6e6
	return v
}
