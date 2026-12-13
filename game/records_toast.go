package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The pop-up of a RECORD (records_core.go): the same dark pill as the trophies, smaller (the size of the medal pill), that
// slides in from the top, with its own soft jingle ("record", not the "win" of the trophies). Two lines (a gold heading and
// the numbers) and, the first time the score of a party is beaten, a third one: a line of Murrey.
// If a trophy pill (or the 100 % one) is on screen at that moment the record goes right under it, 8 px below.
// ---------------------------------------------------------------------------

const (
	recToastLife = 5.0
	recToastH2   = 46.0 // two lines
	recToastH3   = 64.0 // with Murrey's line
	recToastMinW = 300.0
	recToastPadL = 52.0 // the medal circle, then the text
	recToastPadR = 16.0
	recToastTop  = 16.0 // the resting place of the first pill
)

// recordsTick: every frame (Update): the pop-up on screen ages and leaves.
func (g *Game) recordsTick(dt float64) {
	g.recDemoTick()
	q := g.rec.q
	if len(q) == 0 {
		return
	}
	if g.mode == ModePlay && g.bandOn() && g.bar.kind != barRec {
		return // it waits for the box of the band
	}
	q[0].t += dt
	life := q[0].life
	if g.mode == ModePlay && g.bandOn() { // in the box of the band every page gets its seconds
		life = math.Max(life, centrePageS*float64(maxI(1, g.bar.pages)))
	}
	if q[0].t > life {
		g.rec.q = q[1:]
	}
}

// recSfx: the jingle, built the first time it is needed (a few soft bell notes going up, with a quiet low chord under them).
func (g *Game) recSfx() {
	g.sfxOnce("record", func() []byte {
		return mix(
			tone(220, 0.55, 0.10, 4, 0), tone(330, 0.55, 0.08, 4, 0),
			tone(784, 0.30, 0.22, 7, 0),
			shift(tone(988, 0.30, 0.22, 7, 0), 0.09),
			shift(tone(1319, 0.34, 0.22, 6, 0), 0.18),
			shift(tone(1568, 0.55, 0.20, 4, 0), 0.28),
			shift(tone(3136, 0.30, 0.05, 9, 0), 0.30), // a glint on top
		)
	})
	if g.snd != nil {
		g.snd.Play("record")
	}
}

// recToastW: the width of the pill for these texts.
func (g *Game) recToastW(t recToast) float64 {
	w := maxF(g.textW(t.head, 1), g.textW(t.sub, 1))
	if t.murrey != "" {
		w = maxF(w, g.textW(tr("Murrey")+": "+t.murrey, 1))
	}
	w = recToastPadL + w + recToastPadR
	return float64(int(math.Min(maxF(recToastMinW, w), screenW-32)+1) &^ 1)
}

// recToastRect: where the pill is now (x, y, w, h); y follows the slide in and out like the trophy pill.
func (g *Game) recToastRect(t recToast) (x, y, w, h float64) {
	w, h = g.recToastW(t), recToastH2
	if t.murrey != "" {
		h = recToastH3
	}
	slide := 1.0
	switch {
	case t.t < 0.45:
		slide = t.t / 0.45
	case t.t > t.life-0.45:
		slide = (t.life - t.t) / 0.45
	}
	slide = slide * slide * (3 - 2*slide)
	rest := recToastTop
	if o := g.recOtherPill(); o > 0 {
		rest += o + 8
	}
	x = math.Round(screenW/2 - w/2)
	y = math.Round(-h - 6 + (h+6+rest)*slide)
	return
}

// recOtherPill: the height of the trophy pill (or the 100 % one) on screen now, 0 when there is none.
func (g *Game) recOtherPill() float64 {
	if g.mode == ModeLevelDone && g.done100Res > 0 {
		return 64
	}
	if g.mode == ModePlay && len(g.toasts) > 0 && !g.toastHeld() && trophyPill(g.toasts[0]) {
		return 64
	}
	return 0
}

// drawRecordToast: called at the start of drawToast (trophies.go).
func (g *Game) drawRecordToast(dst *ebiten.Image) {
	if len(g.rec.q) == 0 || (g.mode == ModePlay && g.bandOn()) {
		return
	}
	t := g.rec.q[0]
	x, y, w, h := g.recToastRect(t)
	fillRect(dst, x-2, y-2, w+4, h+4, rgba(0xffffff, 40))
	fillRect(dst, x+8, y, w-16, h, rgb(0x14161e))
	fillRect(dst, x, y+8, w, h-16, rgb(0x14161e))
	for _, c := range [][2]float64{{x + 10, y + 10}, {x + w - 10, y + 10}, {x + 10, y + h - 10}, {x + w - 10, y + h - 10}} {
		filledEllipse(dst, c[0], c[1], 10, 10, rgb(0x14161e))
	}
	// the medal: a gold circle with a little star
	cx, cy := x+26, y+recToastH2/2
	filledEllipse(dst, cx, cy, 17, 17, rgb(0x2a2c3a))
	filledEllipse(dst, cx, cy, 14, 14, rgb(0xe8c040))
	drawRecStar(dst, math.Round(cx)-4, math.Round(cy)-4, rgb(0x5a3a08))
	tx := x + recToastPadL
	maxW := w - recToastPadL - recToastPadR
	g.drawText(dst, g.fitText(t.head, 1, maxW), tx, y+6, rgb(0xffe070), 1)
	g.drawText(dst, g.fitText(t.sub, 1, maxW), tx, y+23, rgb(0xf4f6ff), 1)
	if t.murrey != "" {
		name := tr("Murrey") + ": "
		nw := math.Round(g.textW(name, 1))
		g.drawText(dst, name, tx, y+40, rgb(0xff9a40), 1)
		g.drawText(dst, g.fitText(t.murrey, 1, maxW-nw), tx+nw, y+40, rgb(0xd8d0f0), 1)
	}
}

// recStarPix: a 9x9 star.
var recStarPix = [9]string{
	"....#....",
	"....#....",
	"...###...",
	"#########",
	".#######.",
	"..#####..",
	"..#####..",
	".###.###.",
	".##...##.",
}

func drawRecStar(dst *ebiten.Image, x, y float64, col color.RGBA) {
	for j, row := range recStarPix {
		for i, c := range row {
			if c == '#' {
				fillRect(dst, x+float64(i), y+float64(j), 1, 1, col)
			}
		}
	}
}
