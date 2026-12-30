package browser

import (
	"context"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/browserx"
)

// Viewport is a page size.
type Viewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Point is a position in the page.
type Point struct{ X, Y float64 }

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// clamp is the position inside the viewport closest to p.
func (v Viewport) clamp(p Point) Point {
	return Point{clamp(math.Round(p.X), 0, float64(v.Width-1)), clamp(math.Round(p.Y), 0, float64(v.Height-1))}
}

func pageViewport(ctx context.Context, p *browserx.Page) (Viewport, error) {
	var v Viewport
	err := p.EvalJSON(ctx, `({ width: innerWidth, height: innerHeight })`, &v)
	return v, err
}

// randInt is an integer in [lo, hi].
func randInt(lo, hi int) int { return lo + rand.IntN(hi-lo+1) }

func bezier(points []Point, t float64) Point {
	current := append([]Point(nil), points...)
	for len(current) > 1 {
		next := make([]Point, len(current)-1)
		for i := range next {
			next[i] = Point{current[i].X + (current[i+1].X-current[i].X)*t, current[i].Y + (current[i+1].Y-current[i].Y)*t}
		}
		current = next
	}
	return current[0]
}

// HumanMousePath is a curved, eased path from one point to another with a
// little jitter, as a hand would move the mouse.
func HumanMousePath(from, to Point, viewport Viewport) []Point {
	distance := math.Hypot(to.X-from.X, to.Y-from.Y)
	if distance < 2 {
		return []Point{from, to}
	}
	steps := int(math.Max(12, math.Min(90, math.Round(18+distance/18+float64(randInt(-5, 8))))))
	boundary := math.Min(90, math.Max(10, distance*0.12))
	controlCount := randInt(1, 3)
	curve := []Point{from}
	for i := 1; i <= controlCount; i++ {
		ratio := float64(i) / float64(controlCount+1)
		jx := float64(randInt(int(-boundary), int(boundary)))
		jy := float64(randInt(int(-boundary), int(boundary)))
		curve = append(curve, viewport.clamp(Point{from.X + (to.X-from.X)*ratio + jx, from.Y + (to.Y-from.Y)*ratio + jy}))
	}
	curve = append(curve, to)
	tweens := []func(float64) float64{
		func(t float64) float64 {
			if t < 0.5 {
				return 2 * t * t
			}
			return 1 - math.Pow(-2*t+2, 2)/2
		},
		func(t float64) float64 { return 1 - (1-t)*(1-t) },
		func(t float64) float64 { return -(math.Cos(math.Pi*t) - 1) / 2 },
	}
	tween := tweens[randInt(0, len(tweens)-1)]
	path := make([]Point, steps)
	for i := range path {
		p := bezier(curve, tween(float64(i)/float64(steps-1)))
		if i > 0 && i < steps-1 {
			p.Y += float64(randInt(-1, 1))
		}
		path[i] = viewport.clamp(p)
	}
	path[0], path[steps-1] = viewport.clamp(from), viewport.clamp(to)
	return path
}

// pointer is where the mouse rests: the middle of the page until it has moved.
func (c *Controller) pointer(vp Viewport) Point {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.mouse == (Point{}) {
		return vp.clamp(Point{float64(vp.Width) / 2, float64(vp.Height) / 2})
	}
	return vp.clamp(c.mouse)
}

func (c *Controller) moveMouseTo(ctx context.Context, p *browserx.Page, target Point) error {
	vp, err := pageViewport(ctx, p)
	if err != nil {
		return err
	}
	target = vp.clamp(target)
	for _, pt := range HumanMousePath(c.pointer(vp), target, vp) {
		if err := p.Mouse.Move(ctx, pt.X, pt.Y); err != nil {
			return err
		}
		if err := c.pause(ctx, 2, 10); err != nil {
			return err
		}
	}
	c.mu.Lock()
	c.mouse = target
	c.mu.Unlock()
	return nil
}

// keyHold is how long a finger rests on a key.
func keyHold() time.Duration { return time.Duration(randInt(25, 70)) * time.Millisecond }

// needsShift reports a character the US layout only has with Shift held.
func needsShift(r rune) bool {
	return 'A' <= r && r <= 'Z' || strings.ContainsRune(`~!@#$%^&*()_+{}|:"<>?`, r)
}

// typeText types into whatever has focus, each key held and followed by a
// pause of its own length. Characters the US layout lacks are inserted.
func (c *Controller) typeText(ctx context.Context, p *browserx.Page, text string) error {
	for _, r := range text {
		key := string(r)
		var err error
		switch {
		case !browserx.HasKey(key):
			err = p.Keyboard.InsertText(ctx, key)
		case needsShift(r):
			err = p.Keyboard.Press(ctx, "Shift+"+key, keyHold())
		default:
			err = p.Keyboard.Press(ctx, key, keyHold())
		}
		if err != nil {
			return err
		}
		if err := c.pause(ctx, 15, 85); err != nil {
			return err
		}
	}
	return nil
}
