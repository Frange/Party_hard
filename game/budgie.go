package game

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The tame budgie of the room (v1.9.1, the picture 220: a blue and white one). It flies loose about the room (a curved
// path with little waves, the wings beating in four frames), lands on the window frame, the pictures, the TV or the
// cage, turns its head and pecks. When no music bothers (the window of the neighbours is dead: bronze, silver, gold, or the
// sound is muted) it flies to its cage, goes in, stays on the perch with its eyes shut and a small z; when the bass is back
// (or an alarm clock rings) it wakes up with a start and flutters away. It has its own dice (bedDice), no sound, and it
// never leaves the free band of the room (budgieClamp): the lists, the HUD, the text of the mode and the beds stay clear.
// ---------------------------------------------------------------------------

const (
	bPerch = iota
	bFly
	bSleep
	bStartle
)

var budStateNames = [4]string{"posado", "vuela", "duerme", "se sobresalta"}

type budSpot struct {
	name string
	x, y float64 // where its feet stand
}

// the places where it lands
func budgieSpots(two bool) []budSpot {
	s := []budSpot{
		{"marco izq", 362, 22}, {"marco der", 676, 22}, {"cuadro izq", 306, 40}, {"cuadro der", 756, 24},
		{"tele", 844, 202}, {"vitrina", 800, 126},
		{"jaula", decCage.x + decCage.w/2, decCage.y + 22 + 27}, // the perch inside the cage: always the last
	}
	if !two {
		s = append(s[:len(s)-1], budSpot{"libreria", 884, 262}, s[len(s)-1])
	}
	return s
}

// budgieClamp keeps a position inside the free band of the room: right of the lists, left of the right edge, clear of
// the HUD at the top right, and above the beds' text.
func budgieClamp(x, y float64) (float64, float64) {
	x = math.Max(304, math.Min(930, x))
	y = math.Max(8, math.Min(300, y))
	if y < 100 && x > 800 {
		x = 800
	}
	return x, y
}

type budgie struct {
	seed       uint32
	rng        *rand.Rand
	init       bool
	st, spot   int
	x, y       float64
	fx, fy     float64
	tx, ty     float64
	toSpot     int
	t0, t1     float64
	amp, wob   float64
	phase      float64
	face       int
	last       float64
	quietSince float64
	napAfter   float64
	noisePrev  bool
	goSleep    bool
	fast       bool
	peckT      float64
	lookT      float64
	two        bool
	flights    int
}

var bedBud budgie

// budEnv: what the room tells the bird
type budEnv struct {
	noise bool // the party is alive and the sound is on
	two   bool
	scene bool // a cinematic: it does not wait long to go to bed (bedroom_scene.go)
}

func (b *budgie) reset(now float64, env budEnv) {
	b.seed = bedSeed()
	b.rng = rand.New(rand.NewSource(int64(b.seed)*31 + 7))
	b.init = true
	sp := budgieSpots(env.two)
	b.spot = b.rng.Intn(len(sp) - 1)
	b.x, b.y = sp[b.spot].x, sp[b.spot].y
	b.st, b.t1 = bPerch, now+1+b.rng.Float64()*3
	b.face = 1
	b.quietSince, b.napAfter, b.noisePrev = -1, 0, env.noise
	b.last, b.two, b.flights = now, env.two, 0
}

func (b *budgie) flyTo(now float64, spot int, env budEnv, fast bool) {
	sp := budgieSpots(env.two)
	if spot < 0 || spot >= len(sp) {
		spot = 0
	}
	b.fx, b.fy = b.x, b.y
	b.tx, b.ty = sp[spot].x, sp[spot].y
	b.toSpot = spot
	d := math.Hypot(b.tx-b.fx, b.ty-b.fy)
	speed := 85 + b.rng.Float64()*45
	b.amp = (14 + b.rng.Float64()*26) * float64(1-2*b.rng.Intn(2))
	b.wob = 2 + b.rng.Float64()*4
	if fast {
		speed *= 1.6
		b.amp *= 1.5
		b.wob = 6 + b.rng.Float64()*5
	}
	b.fast = fast
	b.phase = b.rng.Float64() * 6.28
	b.t0, b.t1 = now, now+math.Max(0.9, d/speed)
	if b.tx != b.fx {
		b.face = 1
		if b.tx < b.fx {
			b.face = -1
		}
	}
	b.st = bFly
	b.flights++
}

// nextSpot: where it lands next. In the room of the cinematics there is no decor to perch on: only the two corners of the
// window frame (the first two places) and the cage.
func (b *budgie) nextSpot(cage int, env budEnv) int {
	if env.scene {
		if b.spot == 0 {
			return 1
		}
		return 0
	}
	next := b.rng.Intn(cage)
	if next == b.spot {
		next = (next + 1) % cage
	}
	return next
}

// startle: it wakes with a start (the bass is back, an alarm clock rings)
func (b *budgie) startle(now float64) {
	if b.st == bSleep {
		b.st, b.t0, b.t1 = bStartle, now, now+0.7
	}
}

func (b *budgie) step(now float64, env budEnv) {
	if !b.init || b.seed != bedSeed() || b.two != env.two || now < b.last-0.5 {
		b.reset(now, env)
	}
	b.last = now
	if env.noise && !b.noisePrev {
		b.startle(now)
	}
	b.noisePrev = env.noise
	if env.noise {
		b.quietSince = -1
	} else if b.quietSince < 0 {
		b.quietSince, b.napAfter = now, 5+b.rng.Float64()*9
		if env.scene {
			b.napAfter = 2.5 + b.rng.Float64()*3 // the scenes are short: it flies to its cage and sleeps soon
		}
	}
	cage := len(budgieSpots(env.two)) - 1
	for n := 0; n < 12; n++ {
		switch b.st {
		case bPerch:
			if now < b.t1 {
				return
			}
			switch {
			case !env.noise && b.spot == cage:
				b.st, b.t1 = bSleep, 1e18
			case !env.noise && b.quietSince >= 0 && now-b.quietSince > b.napAfter:
				b.goSleep = true
				b.flyTo(now, cage, env, false)
			default:
				next := b.nextSpot(cage, env)
				b.goSleep = false
				b.flyTo(now, next, env, false)
			}
		case bFly:
			if now < b.t1 {
				return
			}
			b.x, b.y, b.spot = b.tx, b.ty, b.toSpot
			if b.goSleep && b.spot == cage && !env.noise {
				b.st, b.t1 = bSleep, 1e18
			} else {
				b.st, b.t1 = bPerch, now+2+b.rng.Float64()*4.5
				if b.spot == cage { // it came in but the noise is back: out again
					b.t1 = now + 0.4
				}
			}
		case bSleep:
			if env.noise {
				b.startle(now)
			}
			return
		case bStartle:
			if now < b.t1 {
				return
			}
			next := b.nextSpot(cage, env)
			b.goSleep = false
			b.flyTo(now, next, env, true)
		}
	}
}

// pos: where the bird is at time now (its feet when perched, its middle when flying) and the frame of its wings.
func (b *budgie) pos(now float64) (x, y float64, frame int) {
	switch b.st {
	case bFly:
		u := (now - b.t0) / math.Max(0.01, b.t1-b.t0)
		u = math.Max(0, math.Min(1, u))
		e := u * u * (3 - 2*u)
		dx, dy := b.tx-b.fx, b.ty-b.fy
		d := math.Max(1, math.Hypot(dx, dy))
		nx, ny := -dy/d, dx/d
		off := b.amp*math.Sin(math.Pi*u) + b.wob*math.Sin(2*math.Pi*3*u+b.phase)*math.Sin(math.Pi*u)
		x = b.fx + dx*e + nx*off
		y = b.fy + dy*e + ny*off - 5 + 1.5*math.Sin(now*28)
		rate := 14.0
		if b.fast {
			rate = 22
		}
		return x, y, int(now*rate) % 4
	case bStartle:
		return b.x + 1.5*math.Sin(now*40), b.y - 3 - 2*math.Abs(math.Sin(now*18)), int(now*24) % 4
	}
	return b.x, b.y, 0
}

func (g *Game) budgieEnv() budEnv {
	dead := g.windowDead()
	muted := g.snd != nil && g.snd.muted
	return budEnv{noise: !dead && !muted, two: bedTwo, scene: bedSceneBird}
}

// drawBudgie steps the bird and draws it (over the room, under the vignette).
func (g *Game) drawBudgie(dst *ebiten.Image, t float64) {
	env := g.budgieEnv()
	bedBud.step(t, env)
	b := &bedBud
	x, y, f := b.pos(t)
	x, y = budgieClamp(x, y)
	switch b.st {
	case bFly, bStartle:
		im := budgieFlyImg(f)
		op := &ebiten.DrawImageOptions{}
		if b.face < 0 {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(11, 0)
		}
		op.GeoM.Translate(math.Round(x)-5, math.Round(y)-4)
		dst.DrawImage(im, op)
		g.murfxBudgieHat(dst, g.murfxCosmeticNow(b.seed), x-5, y-4, 11, b.face, true) // the cosmetic of an optional trophy (murfx_budgie.go)
	default:
		sleeping := b.st == bSleep
		im := budgiePerchImg(sleeping)
		yy := y
		if !sleeping { // it bobs its head, now and then it pecks
			if int(t*1.3+float64(b.seed%7))%5 == 0 && math.Mod(t*1.3, 1) < 0.5 {
				yy += 1
			}
			if int(t*0.4+float64(b.seed%5))%4 == 0 {
				b.face = 1 - 2*int((t*0.4+float64(b.seed%5))/4)%2
				if b.face == 0 {
					b.face = 1
				}
			}
		} else {
			yy += math.Round(0.6 * math.Sin(t*1.6)) // it breathes
		}
		op := &ebiten.DrawImageOptions{}
		if b.face < 0 {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(6, 0)
		}
		op.GeoM.Translate(math.Round(x)-3, math.Round(yy)-12)
		dst.DrawImage(im, op)
		g.murfxBudgieHat(dst, g.murfxCosmeticNow(b.seed), x-3, yy-12, 6, b.face, false)
		if sleeping { // a discreet z
			k := math.Mod(t*0.4, 1)
			zx, zy := math.Round(x)+5, math.Round(yy)-14-math.Round(k*8)
			a := uint8(200 * (1 - k))
			c := rgba(0xe8f0ff, a)
			fillRect(dst, zx, zy, 4, 1, c)
			fillRect(dst, zx+2, zy+1, 1, 1, c)
			fillRect(dst, zx+1, zy+2, 1, 1, c)
			fillRect(dst, zx, zy+3, 4, 1, c)
		}
	}
	g.murfxBudgieSay(dst, t, x, y) // C5: the bird talks now and then (murfx_budgie.go)
}
