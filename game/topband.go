package game

import (
	"flag"
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// PROTOTYPE (v1.9.212, UI212): a band across the top of the screen with the scoreboard, the news of the party and the
// bar of the boss. Off unless the switch of DEBUG (page FIESTAS) or the flag -topband turns it on, and only in the three
// parties of bandParties. The map keeps its size: what changes is that nobody walks where the band would cover him.

var topBandOn bool

func init() {
	flag.BoolVar(&topBandOn, "topband", false, "prototype: the band across the top, in house, Barcelona and the ski station (topband.go, debug)")
}

const (
	bandH    = 52.0
	bandFoot = bandH + 46 // no feet above this line: a head and its J1/J2 tag stand 46 px over them
	bandMidX = 300.0      // the middle part: news or boss
	bandMidW = 360.0
	bandMaxL = 3 // lines of news
)

var bandParties = map[string]bool{"house": true, bcnIcon: true, "snow": true}

// bandLevel: does this party have the band (the switch on and one of the three)?
func bandLevel(def *LevelDef) bool { return topBandOn && def != nil && bandParties[def.Icon] }

func (g *Game) bandOn() bool { return g.lvl != nil && bandLevel(g.lvl.Def) }

// bandWall: what closes the strip under the band to walkers (buildLevelRaw).
func bandWall(w float64) Rect { return Rect{0, 0, w, bandFoot - 3} }

// bandClamp: whoever still got up there (a spawn, a push, a flight, a vehicle) goes back below the line.
func (g *Game) bandClamp() {
	if !g.bandOn() {
		return
	}
	walk := func(p *Vec) {
		if p.Y < bandFoot {
			*p = g.lvl.NearestFree(Vec{p.X, bandFoot})
			p.Y = math.Max(p.Y, bandFoot)
		}
	}
	for _, p := range g.players() {
		walk(&p.pos)
	}
	for _, gu := range g.guests {
		if !gu.out() {
			walk(&gu.pos)
		}
	}
	for _, gd := range g.guards {
		if !gd.dead {
			walk(&gd.pos)
		}
	}
	for _, c := range g.cops {
		walk(&c.pos)
	}
	for _, s := range g.allSlashers() {
		walk(&s.pos)
	}
	for _, a := range g.animals {
		walk(&a.pos)
	}
	for _, v := range g.veh {
		if !v.isHeli() {
			v.y = math.Max(v.y, bandFoot)
		}
	}
	if b := g.boss; b != nil {
		b.pos.Y = math.Max(b.pos.Y, bandFoot)
	}
}

// bandNews: the lines of the news of the middle part (nothing while a boss fights: his bar is there).
func (g *Game) bandNews() []barLine {
	if g.mode != ModePlay || g.bandBoss() || g.barCovered() {
		return nil
	}
	var out []barLine
	for _, l := range g.barItemNow().lines {
		if g.textW(l.s, 1) <= bandMidW-16 {
			out = append(out, l)
			continue
		}
		for _, s := range g.wrapText(l.s, 1, bandMidW-16) {
			out = append(out, barLine{s, l.c})
		}
	}
	if len(out) > bandMaxL {
		out = out[:bandMaxL]
		out[bandMaxL-1].s = g.barCut(tr(out[bandMaxL-1].s)+"...", bandMidW-16)
	}
	return out
}

func (g *Game) bandBoss() bool {
	return g.boss != nil && g.boss.phase >= bpJump && g.boss.phase < bpDone
}

// drawTopBand: the band itself, in the place of the HUD panel (drawHUD).
func (g *Game) drawTopBand(dst *ebiten.Image) {
	fillRect(dst, 0, 0, screenW, bandH, rgb(0x0a0c14))
	fillRect(dst, 0, bandH-2, screenW, 2, rgb(0x6a4ab0))
	cnt := g.hudCounts()
	// the scoreboard
	drawPersonIcon(dst, 16, 10, g.hudPeopleColor(cnt.people))
	g.drawText(dst, itoa(cnt.people), 34, 3, g.hudPeopleColor(cnt.people), 2)
	drawGuardIcon(dst, 76, 11)
	g.drawText(dst, itoa(cnt.guards), 90, 9, rgb(0xd8d4c0), 1)
	g.drawText(dst, "BAJAS", 112, 9, rgb(0xc0607a), 1)
	g.drawText(dst, g.hudKillText(), 152, 3, rgb(0xff6a8a), 2)
	pts := fmt.Sprintf("%05d", int(g.hud.pts))
	g.drawText(dst, pts, 288-g.textW(pts, 2), 3, rgb(0xa890f0), 2)
	g.paintHUDBar(dst, 16, 38, 112, 5)
	g.drawText(dst, fmt.Sprintf("%d:%02d", int(g.time)/60, int(g.time)%60), 136, 33, rgb(0x60e090), 1)
	if len(cnt.forces) > 0 {
		s := ""
		for _, f := range cnt.forces {
			s += f + " "
		}
		g.drawText(dst, g.barCut(s, 112), 176, 33, rgb(0xffa060), 1)
	}
	// the middle: the boss or the news
	if g.bandBoss() {
		g.drawBandBoss(dst)
	} else if ls := g.bandNews(); len(ls) > 0 {
		y := math.Round((bandH - float64(len(ls))*15) / 2)
		for i, l := range ls {
			g.drawTextC(dst, l.s, screenW/2, y+float64(i)*15-1, l.c, 1)
		}
	}
}

// drawBandBoss: the life of the boss (two bars with the two DJs), in the middle of the band.
func (g *Game) drawBandBoss(dst *ebiten.Image) {
	b := g.boss
	names, hp, top := []string{b.def.name}, []int{b.hp}, []int{b.maxHP}
	if b.tw != nil {
		names, hp, top = twinNames[:], b.tw.hp[:], b.tw.max[:]
	}
	const gap = 16.0
	w := math.Floor((bandMidW - gap*float64(len(names)-1)) / float64(len(names)))
	for i := range names {
		x := bandMidX + float64(i)*(w+gap)
		n := maxI(top[i], 1)
		c := itoa(maxI(hp[i], 0)) + "/" + itoa(n)
		g.drawText(dst, g.barCut(tr(names[i]), w-g.textW(c, 1)-8), x, 3, rgb(0xf8c8f0), 1)
		g.drawText(dst, c, x+w-g.textW(c, 1), 3, rgb(0xf0e0a0), 1)
		fillRect(dst, x, 21, w, 10, rgb(0x2a1238))
		col := rgb(0xc82a98)
		if b.flash > 0 {
			col = rgb(0xfff0c0)
		}
		fillRect(dst, x, 21, math.Round(w*clampF(float64(hp[i])/float64(n), 0, 1)), 10, col)
		for k := 1; k < n && w/float64(n) >= 6; k++ { // the notches of the segments
			fillRect(dst, x+math.Round(w*float64(k)/float64(n)), 21, 2, 10, rgb(0x0a0c14))
		}
		if tw := b.tw; tw != nil { // where each of the two is
			st := "EN CABINA"
			switch {
			case tw.down[i]:
				st = "K.O."
			case tw.fase == 2 || i == tw.act:
				st = "EN PISTA"
			}
			s := tr(st)
			g.drawText(dst, s, x+math.Round((w-g.textW(s, 1))/2), 30, rgb(0xd8d0e8), 1)
		}
	}
	pips, lit := len(b.def.phases), b.ph+1 // the phase
	if b.tw != nil {
		pips, lit = 2, b.tw.fase
	}
	for i := 0; i < pips; i++ {
		c := rgb(0x3a2a48)
		if i < lit {
			c = bossGold
		}
		fillRect(dst, math.Round(screenW/2-float64(pips*16-2)/2)+float64(i)*16, 45, 14, 3, c)
	}
}
