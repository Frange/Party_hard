package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// A LITTLE MESSAGE every 10 kills (v1.9.1; experiment, OFF by default, DEBUG page REGLAS or -goretoast): "10!", "20, what a mess!"...
// a small sign of 1.5 s, 16 px from the top, under the stars, that gets out of the way of the players and of the pop-ups.
// (The ambient blood that used to live here was redone in v1.9.205: blood_ambient.go.)
//
// Kills = the ones of the players in this party. Nothing here uses g.rng, nothing is saved, and with the switch off nothing is
// drawn, nothing is ticked and nothing is allocated.
// ---------------------------------------------------------------------------

const (
	goreToastLife = 1.5
	goreToastTop  = 38.0 // under the stars (16..26) with 12 px of air
	goreToastEdge = 16.0
)

type goreState struct {
	inited bool
	lastT  float64
	level  int

	tens    int     // tens of kills already announced
	toastN  int     // kills named by the sign on show (0 = none)
	toastT  float64 // seconds it has been on
	fakeMsg int     // -goretoast: kills the sign names at the start (0 = none)
}

func (g *Game) goreMsgOn() bool {
	return g.dbg.goreMsg && g.mode == ModePlay && !thumbMode && !g.isHell()
}

// goreKills: kills of the players in this party.
func (g *Game) goreKills() int {
	return g.run.killsOf(0) + g.run.killsOf(1)
}

// goreTick: every frame of the party (Update).
func (g *Game) goreTick(dt float64) {
	st := &g.gore
	if !g.dbg.goreMsg && st.fakeMsg == 0 {
		return
	}
	if g.mode != ModePlay {
		return
	}
	if !st.inited || g.time < st.lastT || st.level != g.levelIdx { // a new party: the clock went back
		st.inited, st.level = true, g.levelIdx
		st.tens, st.toastN, st.toastT = 0, 0, 0
	}
	st.lastT = g.time
	if g.goreMsgOn() {
		if st.fakeMsg > 0 && g.titleT <= 0 { // the capture waits for the title card to go
			st.toastN, st.toastT, st.fakeMsg = st.fakeMsg, 0, 0
		}
		if t := g.goreKills() / 10; t > st.tens {
			st.tens = t
			st.toastN, st.toastT = t*10, 0
		}
		if st.toastN > 0 {
			st.toastT += dt
			if st.toastT > goreToastLife {
				st.toastN = 0
			}
		}
	}
}

// goreToastText: the little message of the tens of kills (Spanish, translated by tr).
func goreToastText(n int) string {
	t := n / 10
	if t < 1 {
		t = 1
	}
	if t > len(goreMsgs) {
		t = len(goreMsgs)
	}
	return goreMsgs[t-1]
}

var goreMsgs = []string{
	"¡10!",
	"¡20, qué barbaridad!",
	"¡30! Esto se pone feo",
	"¡40! Sin piedad",
	"¡50! Medio centenar",
	"¡60! La fiesta es tuya",
	"¡70! Ya vale, ¿no?",
	"¡80! Qué sangre fría",
	"¡90! Casi no queda nadie",
	"¡100! Leyenda de la fiesta",
}

// goreToastRect: where the sign is (x, y, w, h), and whether there is one. It goes under the stars, centred; under a
// pop-up of trophy or record when there is one; at the bottom (over the message bar's hint) if a player is there.
func (g *Game) goreToastRect() (x, y, w, h float64, ok bool) {
	st := &g.gore
	if !g.goreMsgOn() || st.toastN <= 0 {
		return
	}
	s := goreToastText(st.toastN)
	w, h = g.bubbleFor(s, 1, 8, 4, true)
	w, h = w+2, h+2 // the 1 px border
	w = math.Ceil(w/2) * 2
	x = math.Round(screenW/2 - w/2)
	y = goreToastTop
	if g.titleT > 0 {
		return 0, 0, 0, 0, false // the big name of the party is on: the sign waits
	}
	if len(g.rec.q) > 0 || g.recOtherPill() > 0 || (len(g.toasts) > 0 && g.mode == ModePlay) {
		y = 16 + 64 + 8 + 64 + 12 // under the pill and the record
	}
	if g.barPlayerNear(x, y, w, h, 8) {
		// a player is there: the bottom, two rows over the message bar
		y = screenH - 16 - 60 - h
		if g.barPlayerNear(x, y, w, h, 8) {
			return x, y, w, h, true // both busy: drawn very faint (see drawGoreToast)
		}
	}
	return x, y, w, h, true
}

// drawGoreToast: after the HUD (it has its own free place, checked above).
func (g *Game) drawGoreToast(dst *ebiten.Image) {
	x, y, w, h, ok := g.goreToastRect()
	if !ok {
		return
	}
	st := &g.gore
	s := goreToastText(st.toastN)
	a := 1.0
	switch {
	case st.toastT < 0.15:
		a = st.toastT / 0.15
	case st.toastT > goreToastLife-0.3:
		a = (goreToastLife - st.toastT) / 0.3
	}
	if g.barPlayerNear(x, y, w, h, 8) {
		a *= 0.45
	}
	a = clampF(a, 0, 1)
	al := func(v float64) uint8 { return uint8(math.Round(v * a)) }
	fillRect(dst, x, y, w, h, color.RGBA{al(22), 0, 0, al(190)})
	fillRect(dst, x, y, w, 1, color.RGBA{al(150), al(20), al(24), al(255)})
	fillRect(dst, x, y+h-1, w, 1, color.RGBA{al(150), al(20), al(24), al(255)})
	fillRect(dst, x, y, 1, h, color.RGBA{al(150), al(20), al(24), al(255)})
	fillRect(dst, x+w-1, y, 1, h, color.RGBA{al(150), al(20), al(24), al(255)})
	tc := color.RGBA{al(255), al(226), al(214), al(255)}
	g.textInBox(dst, s, x+1, y+1, w-2, h-2, tc, 1, true)
}

// goreFlags: the command-line capture -goretoast N shows the sign of N kills at the start (the messages on). Nothing is saved.
func (g *Game) goreFlags(toast int) {
	if toast > 0 {
		g.dbg.goreMsg = true
		g.gore.fakeMsg = toast
	}
}
