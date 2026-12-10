package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The secret ending, the party with the dinosaurs and the family photo (endparty.go): KaiserJabali, PixelKing and MuppetNotFound (the three kids
// of the game, kids.go) are in it too (v1.9.1). They run laps along the front of the island, stop every few seconds to look at the
// camera and wave with a hand up, and in the family photo they stand in the front row, waving. They never come near the heroes
// (the front row of the crowd is 14+ px behind them), and the caption of the party is drawn at the TOP of the screen so that nothing
// covers them. Everything is a pure function of the time of the scene (partyKidAt): the tests replay it.
// ---------------------------------------------------------------------------

const (
	partyKidLapX0   = 40.0 // the lap: along the bottom edge of the picture, between these two x
	partyKidLapX1   = 440.0
	partyKidRun     = 4.4 // seconds running, then...
	partyKidWave    = 2.6 // ...seconds standing and waving at the camera
	partyKidWaveEnd = partyFlashAt - 0.6
)

// the three kids, in the order of the riders of the final card: MuppetNotFound, PixelKing, KaiserJabali
var partyKidSlugs = [3]string{"diego", "cesar", "sam_sam"}

// partyKidNames: the speech balloons find them by "kid:slug" (pMember.name).
func partyKidName(i int) string { return "kid:" + partyKidSlugs[i] }

var (
	partyKidOff   = [3]float64{4.6, 2.3, 0} // where each one is in his cycle (so they do not wave all at once)
	partyKidSpeed = [3]float64{70, 60, 76}
	partyKidY     = [3]float64{266, 262, 269}
	partyKidPhoto = [3]float64{400, 160, 320} // the spot of each one in the family photo (front row, away from the heroes)
)

// partyKidLap: where kid i is on his lap after r seconds of running: x and the way he is facing (true = right).
func partyKidLap(i int, r float64) (x float64, right bool) {
	u := math.Mod(r*partyKidSpeed[i]/(partyKidLapX1-partyKidLapX0)+float64(i)*0.31, 2)
	if u < 1 {
		return partyKidLapX0 + (partyKidLapX1-partyKidLapX0)*u, true
	}
	return partyKidLapX0 + (partyKidLapX1-partyKidLapX0)*(2-u), false
}

// partyKidAt: kid i at time t: where he stands, what he does and how he looks at us.
func partyKidAt(i int, t float64) (x, y float64, anim int, dir Dir, ph, hop float64) {
	y = partyKidY[i]
	if t >= partyActPhoto { // the family photo: he walks to his spot at the front and waves
		x0 := partyKidPosBeforePhoto(i)
		u := arrSmooth((t - partyActPhoto) / 2.4)
		x = lerp(x0, partyKidPhoto[i], u)
		if t < partyActPhoto+2.4 {
			dir = DirRight
			if partyKidPhoto[i] < x0 {
				dir = DirLeft
			}
			return x, y, AnimRun, dir, t * 11, 0
		}
		return x, y, AnimWave, DirDown, t * 6, 2 * math.Abs(math.Sin(t*5+float64(i)))
	}
	x, anim, dir, ph, hop = partyKidState(i, t)
	return
}

// partyKidPosBeforePhoto: where he is the instant the photo act begins.
func partyKidPosBeforePhoto(i int) float64 {
	x, _, _, _, _ := partyKidState(i, partyActPhoto)
	return x
}

// partyKidState: the laps and the waves of the first three acts.
func partyKidState(i int, t float64) (x float64, anim int, dir Dir, ph, hop float64) {
	tt := t + partyKidOff[i]
	cycle := partyKidRun + partyKidWave
	n := math.Floor(tt / cycle)
	frac := tt - n*cycle
	r := n*partyKidRun + math.Min(frac, partyKidRun) // seconds he has run so far
	x, right := partyKidLap(i, r)
	dir = DirLeft
	if right {
		dir = DirRight
	}
	if frac < partyKidRun {
		return x, AnimRun, dir, t*11 + float64(i), 0
	}
	// stopped: he looks at the camera and waves
	return x, AnimWave, DirDown, t * 6, 2 * math.Abs(math.Sin(t*5+float64(i)))
}

// partyKids: the three kids as members of the crowd (they come in with the first frame).
func (g *Game) partyKids(t float64) []pMember {
	cs := finRideKids()
	var out []pMember
	for i := range cs {
		if cs[i] == nil {
			continue
		}
		x, y, anim, dir, ph, hop := partyKidAt(i, t)
		out = append(out, pMember{name: partyKidName(i), cs: cs[i], hero: -1, x: x, y: y, hop: hop, anim: anim, dir: dir, ph: ph, alpha: 1})
	}
	return out
}

// partyCaptionTop: the caption of the party at the top of the screen (the bottom belongs to the kids).
func (g *Game) partyCaptionTop(dst *ebiten.Image, line string) {
	if line == "" { // the balloons have the screen (animtext.go): no empty bar
		return
	}
	animNote("caption", line)
	w := g.textW(tr(line), 1.5) + 40
	fillRect(dst, 480-w/2, 14, w, 34, rgba(0x000000, 170))
	g.drawTextC(dst, line, 480, 22, rgb(0xf4f0ff), 1.5)
}
