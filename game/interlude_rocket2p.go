package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The rocket interlude for two players: the same roof, the same guard and the same barrel with a
// toilet for a nose, which now has two seats. The blue one (patient) waits his turn and checks his
// list; the red one (nervous) searches all his pockets for a ticket he never had, offers a chewing
// gum, climbs in first and sits on the wrong seat, wants the countdown to go faster and is the first to say
// "I told you so" when it fizzles.
// ---------------------------------------------------------------------------

// rocketHeroPos2: where the red one is (feet) on the roof / in the barrel at time t.
func (g *Game) rocketHeroPos2(t float64) (x, y float64, inside bool) {
	hx, hy, in1 := g.rocketHeroPos(t)
	rest := -64 + 22*math.Sin(t*1.7)
	x, y = hx+rest, hy
	if t >= rkStop { // he stays behind the blue one, fidgeting
		x = rkHeroX - 64 + 8*math.Sin(t*3)
	}
	if t >= rkBoard { // up and into the second seat (the right one)
		u := math.Min(1, (t-rkBoard)/0.9)
		topY := rkBase - 14 - rkTop + 72
		fromX := rkHeroX - 64
		x = fromX + (rkX+26-fromX)*introEase(u)
		y = (interGround + 12) + (topY-(interGround+12))*introEase(u) - math.Sin(math.Pi*u)*80
		inside = u >= 1
	}
	_ = in1
	return
}

func (g *Game) rocketHero2(c *ebiten.Image, in *interState, h, oy float64) {
	t := in.t
	cs := in.heroes[1]
	if cs == nil {
		return
	}
	x, y, _ := g.rocketHeroPos2(t)
	anim, ph, dir := AnimWalk, g.interPhase(in)*1.45, DirRight
	lean := 0.0
	if t < rkStop && t > 2.2 {
		lean = 0.1
	}
	switch {
	case t >= rkAsk && t < rkBoard-0.2: // pockets, pockets, pockets...
		anim, ph, dir = AnimPanic, t*9, DirRight
		lean = 0
	case t >= rkStop && t < rkAsk:
		anim, ph = AnimIdle, 0
	}
	if t >= rkBoard && t < rkBoard+0.9 {
		anim, ph = AnimRun, t*10
	}
	if t >= rkBoard+0.9 {
		anim, ph, dir = AnimIdle, 0, DirDown
	}
	bob := 0.0
	if t < rkStop {
		bob = -math.Abs(math.Sin(ph*math.Pi*2/float64(animFrames[AnimWalk]))) * 7
	}
	if t >= rkBoard+0.9 && t < rkLift { // his foot goes at twice the speed
		bob = -math.Abs(math.Sin(t*12)) * 3
	}
	if t >= rkLift {
		bob = 0
		switch {
		case t >= rkLoop && t < rkRoll, t >= rkTumble && t < rkHit:
			anim, ph = AnimPanic, t*9
		case t >= rkHit+0.6:
			anim, ph = AnimWave, t*8
		default:
			anim, ph = AnimCheer, t*8
		}
	}
	tint := sceneTint(1, in.heroes[0], in.heroes[1])
	g.sceneChar(c, cs, anim, dir, ph, x, y-h+oy+bob, interScale, 1, 0, lean, tint)
	if t < rkScrollEnd-0.8 && t > 2.2 {
		g.interAnger(c, x, y-h+oy+bob, math.Mod(t, 1.7)+0.2)
	}
}

// rocketTwoSays: the balloons of the roof with two players (who 0 = the blue one, 1 = the guard, 2 = the red one), in seconds
// of the timeline of rktTwoClock (readtime.go gives each window its real time). The blue one and the red one never talk
// at once; the guard keeps his own windows. The texts are the ones of the tables of the one player roof and of interTwoLines.
func rocketTwoSays() []saySlot {
	rs := rocketSays
	return []saySlot{
		{0, rs[0].a, rs[0].b, rs[0].text},
		{2, 3.6, 5.0, interTwoLines[1][0]},
		{0, 5.0, 6.6, rs[1].text},
		{2, 6.6, 7.6, interTwoLines[1][1]},
		{1, rs[2].a, rs[2].b, rs[2].text},
		{2, rkTicket + 0.2, rkLook, "¡Lo tenía por aquí!"},
		{1, rs[3].a, rs[3].b, rs[3].text},
		{0, rs[4].a, rs[4].b, rs[4].text},
		{1, rs[5].a, rs[5].b, rs[5].text},
		{2, rs[4].b, rkBoard + 0.5, "¿Vale un chicle?"},
		{2, rkBoard + 0.9, rkBoard + 2.0, "¡Yo me pido delante!"},
		{2, rkBoard + 2.0, rkCount0 + 1.8, "¡¡Más deprisa!!"},
		{2, rkLift + 0.3, rkLift + 1.4, "¡¡LO SABÍA!!"},
	}
}

// rktTwoClock: the clock of the two player rocket interlude.
var rktTwoClock = twoClock{base: rateInterRkt, segs: []rateSeg{{2.00, 3.55, 0.97}, {3.60, 6.60, 0.88}, {6.60, 7.60, 0.62}, {8.80, 9.80, 0.62}, {9.80, 12.90, 0.97}, {12.90, 13.90, 0.62}, {13.90, 14.30, 0.98}, {14.30, 15.40, 0.69}, {15.40, 16.40, 0.62}, {17.50, 18.60, 0.69}, {19.21, 21.51, 0.99}, {21.51, 23.11, 0.97}}}

// the two voices: the blue one calm, the red one hot, and the guard
func (g *Game) rocketTwoSay(dst *ebiten.Image, in *interState) {
	t := in.t
	x2, y2, _ := g.rocketHeroPos2(t)
	hx, hy, _ := g.rocketHeroPos(t)
	h := rocketHeight(t)
	cam := rocketCam(t)
	for _, sl := range rocketTwoSays() {
		if !sceneIn(t, sl.a, sl.b) {
			continue
		}
		switch sl.who {
		case 1:
			g.speechBubble(dst, in.guardX+10, interGround+14-34*interScale-4, sl.text)
		case 0:
			g.speechBubble(dst, hx+10, hy-34*interScale-4, sl.text)
		default:
			// once he is in the barrel the bubble floats above the toilet and the heads (not on them), a bit to
			// the right so it clears the countdown digit
			bx := x2 + 10 + 40*b2f(t >= rkBoard)
			if t < rkBoard && t > rkStop {
				bx -= 130 // clear of the guard's bubble
			}
			g.speechBubble(dst, bx, y2-h+cam-34*interScale-4+3*b2f(t >= rkBoard), sl.text)
		}
	}
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

var _ = ebiten.NewImage
