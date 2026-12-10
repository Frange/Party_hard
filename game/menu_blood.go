package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The blood transition (v1.8.2): after the player accepts Murray's offer (menu_murray.go) the GOLD menu turns blood red,
// streams of blood fall from the top of the screen with drops at their tips, they widen and merge until the whole screen
// is solid red, and then the last party starts (bloodStartHell). It is a pure animation of time t (seconds since the start):
// nothing here touches Progress, g.menuTier() or the saved MenuTier; the red menu is the real menu drawn into a buffer
// and tinted (the letters, sheet, case and logo all follow), never a tier of its own.
// ---------------------------------------------------------------------------

const (
	bloodDur    = 7.0 // whole transition (s)
	bloodSolid  = 6.0 // from here the screen fades to solid red...
	bloodSolidE = 6.6 // ...and it is 100 % red from here
	bloodCols   = 26  // streams across the screen
	bloodTintT  = 2.4 // the menu is fully red after this
	// bloodFullHalf: final half width of a stream: > (spacing 37 + jitter 20) / 2, so the streams overlap with no gap
	bloodFullHalf = 34.0
)

// bloodCol: one stream. delay is when it starts falling, dur how long its tip takes to leave the screen.
type bloodCol struct{ cx, w, delay, dur float64 }

// bloodColumns: the streams, always the same (a fixed seed: tests and captures see the same blood).
var bloodColumns = func() []bloodCol {
	r := rand.New(rand.NewSource(1866))
	cs := make([]bloodCol, bloodCols)
	for i := range cs {
		cs[i] = bloodCol{
			cx:    (float64(i)+0.5)*screenW/bloodCols + float64(r.Intn(21)-10),
			w:     22 + float64(r.Intn(17)),
			delay: r.Float64() * 2.2,
			dur:   2.4 + r.Float64()*1.4,
		}
	}
	return cs
}()

func bloodSmooth(u float64) float64 {
	u = clampF(u, 0, 1)
	return u * u * (3 - 2*u)
}

// bloodTip: y of the lowest point of the stream c at time t (negative before it starts).
func bloodTip(c bloodCol, t float64) float64 {
	u := clampF((t-c.delay)/c.dur, 0, 1)
	if u <= 0 {
		return -1
	}
	return (screenH + 40) * math.Pow(u, 1.35)
}

// bloodHalfW: half the width of the stream at the end of its fall at time t (they widen until they merge).
func bloodHalfW(c bloodCol, t float64) float64 {
	k := bloodSmooth(t / bloodSolid)
	return c.w/2*0.6*(1-k) + bloodFullHalf*k // by the end of the fall every stream is wide enough to touch its neighbours
}

// bloodColHalf: half the width of the stream c at height y at time t (0 where there is none): a thin neck that swells into a
// round drop at the tip.
func bloodColHalf(c bloodCol, t, y float64) float64 {
	tip := bloodTip(c, t)
	if tip < 0 || y > tip || y < 0 {
		return 0
	}
	hw := bloodHalfW(c, t)
	neck := hw * (0.62 + 0.38*bloodSmooth(t/bloodSolid))
	if y > tip-2*hw { // the drop: a circle of radius hw under the neck
		dy := y - (tip - hw)
		if dy >= 0 {
			if dy >= hw {
				return 0
			}
			return math.Sqrt(hw*hw - dy*dy)
		}
	}
	return neck + (hw-neck)*bloodSmooth((y-(tip-hw-44))/44)
}

// bloodPoolBottom: the lower edge of the blood that gathers along the top of the screen at x (wavy).
func bloodPoolBottom(t, x float64) float64 {
	h := screenH * 0.4 * math.Pow(bloodSmooth((t-1.0)/5.0), 2)
	if h <= 0 {
		return 0
	}
	return h + 8*math.Sin(x*0.05+t*2) + 5*math.Sin(x*0.13-t*1.3)
}

// bloodCovered: is the pixel (x, y) blood at time t? The same geometry the drawing uses (tests measure the coverage with it).
func bloodCovered(t, x, y float64) bool {
	if t >= bloodSolidE {
		return true
	}
	if y < bloodPoolBottom(t, x) {
		return true
	}
	for _, c := range bloodColumns {
		if hw := bloodColHalf(c, t, y); hw > 0 && math.Abs(x-c.cx) <= hw {
			return true
		}
	}
	return false
}

// bloodCoverage: the fraction of the screen that is blood at time t (a sample every 8 px).
func bloodCoverage(t float64) float64 {
	n, in := 0, 0
	for y := 4.0; y < screenH; y += 8 {
		for x := 4.0; x < screenW; x += 8 {
			n++
			if bloodCovered(t, x, y) {
				in++
			}
		}
	}
	return float64(in) / float64(n)
}

// bloodSolidAlpha: how much of the final flat red is laid over everything (0 until bloodSolid, 255 from bloodSolidE).
func bloodSolidAlpha(t float64) uint8 {
	return uint8(255 * bloodSmooth((t-bloodSolid)/(bloodSolidE-bloodSolid)))
}

// bloodTintAmount: how red the menu is (0 gold ... 1 blood).
func bloodTintAmount(t float64) float64 { return bloodSmooth(t / bloodTintT) }

var (
	bloodBright = rgb(0xe0101c)
	bloodDark   = rgb(0x7a0510)
	bloodFinal  = rgb(0x9a0a14)
)

// drawBlood paints the streams, the pool and the final flat red over dst.
func drawBlood(dst *ebiten.Image, t float64) {
	// the pool along the top
	for x := 0.0; x < screenW; x += 4 {
		b := math.Floor(bloodPoolBottom(t, x))
		if b <= 0 {
			continue
		}
		fillRect(dst, x, 0, 4, b, bloodBright)
		fillRect(dst, x, b-6, 4, 6, mixc(bloodBright, bloodDark, 0.55))
	}
	for _, c := range bloodColumns {
		tip := bloodTip(c, t)
		if tip < 0 {
			continue
		}
		for y := 0.0; y <= tip && y < screenH; y += 2 {
			hw := math.Floor(bloodColHalf(c, t, y))
			if hw <= 0 {
				continue
			}
			f := clampF(y/(tip+1), 0, 1)
			col := mixc(bloodBright, bloodDark, f*f*0.9)
			fillRect(dst, math.Round(c.cx-hw), y, 2*hw, 2, col)
		}
	}
	if a := bloodSolidAlpha(t); a > 0 {
		fillRect(dst, 0, 0, screenW, screenH, color.RGBA{bloodFinal.R, bloodFinal.G, bloodFinal.B, a})
	}
}

// ---------------------------------------------------------------------------
// state

type bloodFx struct {
	on     bool
	t      float64
	demo   bool // DEBUG: plays once, saves nothing, never starts the hell
	frozen bool // -bloodshot: t does not advance (captures)
	called bool // bloodStartHell already called
	buf    *ebiten.Image
}

// bloodMenuDrawn: frames of the red menu painted (the tests cannot read pixels).
var bloodMenuDrawn int

// bloodStartHell: what the end of the transition does: g.startHell() (hell.go) when it exists. Kept as a variable so the tests can
// check the call without starting the hell.
var bloodStartHell = func(g *Game) { g.startHell() } // hell.go

// startBlood begins the transition (demo: the DEBUG loop).
func (g *Game) startBlood(demo bool) {
	g.blood = bloodFx{on: true, demo: demo}
	if !bloodOn() { // SANGRE: NO (blood_switch.go): nothing turns red; the next frame ends it as if it had run (the fall into hell, or the end of the demo)
		g.blood.t = bloodDur + 1
		return
	}
	g.snd.Play("splash")
}

// updateBlood advances the transition; true while it runs (the menu is frozen).
func (g *Game) updateBlood() bool {
	b := &g.blood
	if !b.on {
		return false
	}
	if b.demo && actBack.just() {
		g.endDemoFx()
		return true
	}
	if b.frozen {
		return true
	}
	if actBack.just() && !b.called { // ESC: the blood is skipped, the fall into hell starts now (the offer was accepted already)
		b.called = true
		bloodStartHell(g)
		b.on = false
		return true
	}
	b.t += 1.0 / 60
	if b.demo {
		if b.t >= bloodDur+0.4 { // the demo plays once and leaves cleanly (no loop)
			g.endDemoFx()
		}
		return true
	}
	if b.t >= bloodDur && !b.called {
		b.called = true
		bloodStartHell(g)
		b.on = false
	}
	return true
}

// endDemoFx: the end of a DEBUG demo (the blood or a forced offer): the effect is cleared, nothing started, nothing saved, and
// the player comes back to the DEBUG screen (the session goes on) or, without a session (captures), stays on the menu.
func (g *Game) endDemoFx() {
	g.blood = bloodFx{}
	g.murray = murrayOffer{iconForce: g.murray.iconForce, mx: g.murray.mx, my: g.murray.my}
	if debugSnap != nil {
		g.mode = ModeDebug
	}
}

// drawMenuFx draws the main menu (menu_murray.go: with Murray's offer on top) or the menu turning to blood.
func (g *Game) drawMenuFx(dst *ebiten.Image) {
	b := &g.blood
	if !b.on || !bloodOn() { // SANGRE: NO: the menu as it is, never the red one
		g.drawMenu(dst)
		g.drawMurray(dst)
		return
	}
	bloodMenuDrawn++
	if b.buf == nil {
		b.buf = ebiten.NewImage(screenW, screenH)
	}
	b.buf.Clear()
	g.drawMenu(b.buf)
	k := bloodTintAmount(b.t)
	op := &ebiten.DrawImageOptions{}
	// gold (0xe0b030, 0xfff0a0) x (0.95, 0.12, 0.10) = deep red; every colour of the menu follows
	op.ColorScale.Scale(float32(1-0.1*k), float32(1-0.88*k), float32(1-0.9*k), 1)
	dst.DrawImage(b.buf, op)
	drawBlood(dst, b.t)
}
