package game

import (
	"flag"
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE KNIFE GETS TIRED in "ENCUENTRA AL DISTINTO" (v1.9.208, user 2026-11-30): the others cannot die (bonusBlock), but the player
// cannot go and stab them one by one all the time: he has to LOOK for the odd one.
//   - every blow (against a ghost, against the air or against the odd one) fills the FATIGUE bar of THAT player by wallyFatHit;
//   - the bar empties by itself at wallyFatDecay per second (a calm pace never tires him);
//   - the blow that fills the bar still lands (so it is never lost against the odd one: no punishment for the last blow); then
//     the player is EXHAUSTED for wallyTiredSecs: no blows, the bar empties slowly and a blinking "¡CANSADO!" shows. Nothing in
//     the game tells the odd one from the others while he is exhausted: every blow is simply refused for everybody;
//   - each player has his own bar (two players), shown bottom right where the hearts of the other bonus parties go.
// ---------------------------------------------------------------------------

const (
	wallyFatHit    = 0.20 // fatigue of each blow (5 blows in a row exhaust)
	wallyFatDecay  = 0.18 // fatigue lost per second (about 1 blow every 1.1 s can go on for ever)
	wallyTiredSecs = 3.0  // seconds of exhaustion
)

// wallyTiredBlock: the player is exhausted: his blow is refused (no cooldown, no swing).
func (g *Game) wallyTiredBlock(p *Player) bool {
	s := g.bonus
	if s == nil || s.kind != wallyIcon || p == nil || g.mode != ModePlay {
		return false
	}
	return s.tired[minI(maxI(g.playerIndex(p), 0), 1)] > 0
}

// wallyFatigueHit: a blow was thrown; it fills the bar and, when full, starts the exhaustion (the blow itself goes on).
func (g *Game) wallyFatigueHit(p *Player) {
	s := g.bonus
	if s == nil || s.kind != wallyIcon || p == nil || g.mode != ModePlay {
		return
	}
	i := minI(maxI(g.playerIndex(p), 0), 1)
	s.fat[i] += wallyFatHit
	if s.fat[i] >= 1-1e-9 {
		s.fat[i], s.tired[i] = 1, wallyTiredSecs
	}
}

// wallyFatigueTick: the bar empties (slowly while exhausted, by the clock of the exhaustion).
func (g *Game) wallyFatigueTick(dt float64) {
	s := g.bonus
	for i := range s.fat {
		if s.tired[i] > 0 {
			s.tired[i] -= dt
			if s.tired[i] <= 0 {
				s.tired[i], s.fat[i] = 0, 0
			} else {
				s.fat[i] = s.tired[i] / wallyTiredSecs
			}
			continue
		}
		if s.fat[i] > 0 {
			s.fat[i] -= wallyFatDecay * dt
			if s.fat[i] < 0 {
				s.fat[i] = 0
			}
		}
	}
}

const (
	wallyBarW   = 168.0
	wallyBarPad = 8.0
	wallyBarH   = 8.0
)

// wallyFatRect: the box of the bar of player i (0 or 1): bottom right, 16 px from the edges, the second one above the first with 12 px between.
func wallyFatRect(i int, labelH float64) Rect {
	h := wallyBarPad + labelH + 6 + wallyBarH + wallyBarPad
	return R(screenW-16-wallyBarW, screenH-16-h-float64(i)*(h+12), wallyBarW, h)
}

func wallyFatLabel(g *Game, i int, tired bool) string {
	l := tr("CANSANCIO")
	if tired {
		l = tr("¡CANSADO!")
	}
	if g.is2P() {
		l = fmt.Sprintf("%s %d", l, i+1)
	}
	return l
}

// wallyFatDraw: the bars of the players.
func (g *Game) wallyFatDraw(dst *ebiten.Image) {
	s := g.bonus
	if s == nil || s.kind != wallyIcon || g.mode != ModePlay || s.introT > 0 || g.bandOn() {
		return
	}
	for i, p := range g.players() {
		if p == nil {
			continue
		}
		tired := s.tired[i] > 0
		label := wallyFatLabel(g, i, tired)
		_, lh := g.bubbleFor(label, pxScale(1), 0, 0, true)
		b := wallyFatRect(i, lh)
		fillRect(dst, b.X, b.Y, b.W, b.H, rgba(0x08060f, 190))
		edge := rgba(0x6a5a9a, 200)
		if i == 1 {
			edge = rgba(0xc85a6a, 200)
		}
		if tired {
			edge = rgba(0xe83a58, 255)
		}
		fillRect(dst, b.X, b.Y, b.W, 1, edge)
		fillRect(dst, b.X, b.Y+b.H-1, b.W, 1, edge)
		fillRect(dst, b.X, b.Y, 1, b.H, edge)
		fillRect(dst, b.X+b.W-1, b.Y, 1, b.H, edge)
		lc := rgb(0xe8e0f8)
		if tired && int(g.time*4)%2 == 0 {
			lc = rgb(0xff6a7a)
		}
		g.textInBox(dst, label, b.X+wallyBarPad, b.Y+wallyBarPad, b.W-2*wallyBarPad, lh, lc, pxScale(1), true)
		bx, by, bw := b.X+wallyBarPad, b.Y+wallyBarPad+lh+6, b.W-2*wallyBarPad
		fillRect(dst, bx, by, bw, wallyBarH, rgba(0x2a2238, 255))
		f := s.fat[i]
		var col color.RGBA
		switch {
		case tired || f >= 0.8:
			col = rgb(0xe83a58)
		case f >= 0.5:
			col = rgb(0xf0b030)
		default:
			col = rgb(0x58c85a)
		}
		fillRect(dst, bx, by, float64(int(bw*f)), wallyBarH, col)
	}
}

func init() {
	langDataEN["CANSANCIO"] = "FATIGUE"
	langDataEN["¡CANSADO!"] = "EXHAUSTED!"
}

// -wallydemo kind,seed,action (debug, captures): kind 1..4 and seed fix the odd one; action: "" nothing, "tired" (the bar
// at 80 %), "spent" (exhausted), "win" (the player stabs the odd one at once), "2p" nothing more. Progress is frozen by the flag.
var wallyDemoF = flag.String("wallydemo", "", "debug: WALLY with kind,seed,action (action: tired, spent, win); for captures")

func (g *Game) wallyDemoInit() {
	if *wallyDemoF == "" {
		return
	}
	var k int
	var sd int64
	fmt.Sscanf(*wallyDemoF, "%d,%d", &k, &sd)
	wallyKindOverride, wallySeedOverride = k, sd
}

func (g *Game) wallyDemoTick() {
	if *wallyDemoF == "" || g.bonus == nil || g.mode != ModePlay {
		return
	}
	act := ""
	if i := strings.LastIndex(*wallyDemoF, ","); i >= 0 {
		act = (*wallyDemoF)[i+1:]
	}
	s := g.bonus
	s.introT = 0
	switch act {
	case "tired":
		s.fat[0], s.fat[1] = 0.8, 0.4
	case "spent":
		s.fat[0], s.tired[0], s.fat[1] = 1, 2, 0.6
	case "win":
		if s.t > 0.5 && s.odd != nil && !s.odd.out() {
			wallyStabOdd(g, 0)
		}
	}
}

// wallyStabOdd: the first player stands next to the odd one and stabs him (demo and tests).
func wallyStabOdd(g *Game, pl int) {
	s := g.bonus
	p := g.players()[pl]
	p.pos = Vec{s.odd.pos.X, s.odd.pos.Y + 10}
	for _, gu := range g.guests {
		if gu != s.odd && dist(gu.pos, p.pos) < 30 {
			gu.pos = Vec{-500, -500}
		}
	}
	for _, an := range g.animals { // (a pet nearer than the odd one would take the blow)
		if dist(an.pos, p.pos) < 40 {
			an.pos = Vec{-500, -500}
		}
	}
	for _, gd := range g.guards { // (so is a guard on his patrol: the nearest target takes the blow)
		if dist(gd.pos, p.pos) < 40 {
			gd.pos = Vec{-500, -500}
		}
	}
	p.cooldown, p.hidden, p.knockT, p.stunT = 0, false, 0, 0
	g.asPlayer(pl, func() { g.stab() })
}
