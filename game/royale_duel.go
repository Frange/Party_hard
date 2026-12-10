package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// ROYALE, the DUEL (v1.9.204): with two players, when the last two alive are the two of them, the plaza is cleared and they
// fight Street Fighter style: "ROUND n" / "FIGHT!" (1.5 s in which nobody moves), three hearts each, a blow that lands takes
// ONE heart and throws the other royKnock px back with a short stun (a blow is a blow: the cooldown and the 0.6 s immunity of
// the one who got it stop any chain). Best of three rounds. The hearts are the usual box of the royale (s.hp).
// ---------------------------------------------------------------------------

const (
	royKnock       = 56.0 // fixed distance the blow throws the other back
	royKnockStun   = 0.35
	royDuelReach   = 30.0
	royDuelImm     = 0.6
	royRoundT      = 0.8 // "ROUND n"
	royFightT      = 0.7 // "FIGHT!"; total 1.5 s before they can move
	royKoT         = 1.6
	royRoundsToWin = 2
)

type royDuel struct {
	on     bool
	phase  int // 1 round card, 2 fight card, 3 fighting, 4 K.O.
	t      float64
	round  int
	wins   [2]int
	loser  int
	winner int // match winner (-1 none yet)
}

func (g *Game) royaleDuelStart() {
	s := g.royale
	s.duel = royDuel{on: true, winner: -1}
	g.bodies, g.decals, g.parts = nil, nil, nil
	g.royaleDuelRound()
	g.say("¡Solo quedáis vosotros dos!")
}

// royaleDuelRound: positions, hearts and the round card.
func (g *Game) royaleDuelRound() {
	s := g.royale
	d := &s.duel
	d.round++
	d.phase, d.t = 1, 0
	ps := g.players()
	pos := [2]Vec{{170, 330}, {790, 330}}
	dirs := [2]Dir{DirRight, DirLeft}
	for i, p := range ps {
		if p == nil {
			continue
		}
		p.pos, p.dir = g.lvl.NearestFree(pos[i]), dirs[i]
		p.knockT, p.stunT, p.cooldown, p.dead = 0, 0, 0, false
		s.hp[i], s.imm[i] = royHearts, 0
	}
}

func (g *Game) royaleDuelTick(dt float64) {
	s := g.royale
	d := &s.duel
	d.t += dt
	for _, p := range g.players() {
		if p != nil && d.phase < 3 {
			p.stunT = math.Max(p.stunT, 0.1) // nobody moves during the cards
		}
	}
	switch d.phase {
	case 1:
		if d.t >= royRoundT {
			d.phase, d.t = 2, 0
		}
	case 2:
		if d.t >= royFightT {
			d.phase, d.t = 3, 0
			g.snd.Play("alert")
		}
	case 3:
		for i := 0; i < 2; i++ {
			if s.hp[i] <= 0 {
				d.loser, d.phase, d.t = i, 4, 0
				d.wins[1-i]++
				g.snd.Play("thud")
				if d.wins[1-i] >= royRoundsToWin {
					d.winner = 1 - i
				}
				break
			}
		}
	case 4:
		for _, p := range g.players() {
			if p != nil {
				p.stunT = math.Max(p.stunT, 0.1)
			}
		}
		if d.t >= royKoT {
			if d.winner >= 0 {
				d.on = false
				s.alive = 0
				g.royaleWin()
				d.on = true // the party is over: no new round
				d.phase = 5
				return
			}
			g.royaleDuelRound()
		}
	}
}

// royaleStab: the hook of stab() (after the cooldown was set). True = the blow was taken by the duel.
func (g *Game) royaleStab(p *Player) bool {
	s := g.royale
	if s == nil {
		return false
	}
	g.royaleHideStab(p)
	if !s.duel.on {
		return false
	}
	d := &s.duel
	if d.phase != 3 {
		return true // cards, K.O.: no blows
	}
	o := g.otherPlayer(p)
	if o == nil || o.dead {
		return true
	}
	oi, pi := minI(maxI(o.idx, 0), 1), minI(maxI(p.idx, 0), 1)
	if dist(p.pos, o.pos) > royDuelReach || s.imm[oi] > 0 || o.knockT > 0 || s.hp[pi] <= 0 {
		return true // missed (or he is still reeling)
	}
	s.hp[oi]--
	s.imm[oi] = royDuelImm
	o.knockT = royKnockStun
	g.royaleKnockFixed(o, p.pos)
	g.snd.Play("stab")
	g.shake = math.Max(g.shake, 0.15)
	g.burst(Vec{o.pos.X, o.pos.Y - 12}, 8, 70, rgb(0xb01818), 0.4, 2, 200)
	return true
}

// royaleKnockFixed: throw o royKnock px away from a point (shorter only where a solid or the end of the arena stops him).
func (g *Game) royaleKnockFixed(o *Player, from Vec) {
	d := math.Max(1, dist(o.pos, from))
	ux, uy := (o.pos.X-from.X)/d, (o.pos.Y-from.Y)/d
	if d < 2 {
		ux, uy = 1, 0
	}
	o.pos = g.royaleSlide(o.pos, ux, uy, royKnock)
}

// royaleDuelCards: the big letters of the duel (centred, crisp) and the wins of each one.
func (g *Game) royaleDuelDraw(dst *ebiten.Image) {
	s := g.royale
	if s == nil || !s.duel.on || g.mode != ModePlay {
		return
	}
	d := &s.duel
	// the centre line: the action split in two halves
	for y := 0.0; y < screenH; y += 12 {
		fillRect(dst, screenW/2-1, y, 2, 6, rgba(0xe040a0, 150))
	}
	txt, col := "", rgb(0xf0d85a)
	switch d.phase {
	case 1:
		txt = fmt.Sprintf(tr("ROUND %d"), d.round)
	case 2:
		txt, col = tr("¡LUCHA!"), rgb(0xff5a4a)
	case 4, 5:
		txt = tr("K.O.")
		if d.winner >= 0 {
			txt = fmt.Sprintf(tr("GANA J%d"), d.winner+1)
		}
	}
	if txt != "" {
		g.royBanner(dst, txt, col, 6, screenH/2-40)
	}
	// the rounds won, one box under the title: "J1 0/2   J2 1/2"
	t := fmt.Sprintf("J1  %d/%d     J2  %d/%d", d.wins[0], royRoundsToWin, d.wins[1], royRoundsToWin)
	b := g.royaleDuelBox()
	fillRect(dst, b.X, b.Y, b.W, b.H, rgba(0x08060f, 190))
	g.textInBox(dst, t, b.X, b.Y, b.W, b.H, rgb(0xe8e0f8), pxScale(2), true)
}

// royaleDuelBox: the box of the rounds won (the markers of the players keep clear of it, royale_marker.go).
func (g *Game) royaleDuelBox() Rect {
	var wins [2]int
	if g.royale != nil {
		wins = g.royale.duel.wins
	}
	t := fmt.Sprintf("J1  %d/%d     J2  %d/%d", wins[0], royRoundsToWin, wins[1], royRoundsToWin)
	w, h := g.bubbleFor(t, pxScale(2), 8, 4, true)
	return Rect{math.Round(screenW/2 - w/2), g.royaleTopY(112), w, h}
}

// royBanner: a line of big text on a dark band, centred on the screen at y (top of the text).
func (g *Game) royBanner(dst *ebiten.Image, txt string, col color.RGBA, scale float64, y float64) {
	sc := pxScale(scale)
	w, h := g.bubbleFor(txt, sc, 0, 0, true)
	bw, bh := math.Round(w+32), math.Round(h+24)
	bx := math.Round(screenW/2 - bw/2)
	fillRect(dst, bx, y-12, bw, bh, rgba(0x08060f, 215))
	fillRect(dst, bx, y-12, bw, 2, rgba(0xe040a0, 255))
	fillRect(dst, bx, y-12+bh-2, bw, 2, rgba(0xe040a0, 255))
	g.textInBox(dst, txt, bx+16, y, w, h, col, sc, true)
}
