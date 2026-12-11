package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// THE BAND ACROSS THE TOP (v1.9.213): the scoreboard, the news of the party and the bar of the boss, for good in the
// first five parties of the list (bandMaps, bandlower.go). Their scenario is lowered so that nothing of it is under the
// band, and nobody walks where the band would cover him.

const (
	bandH      = 52.0
	bandFoot   = bandH + 46 // no feet above this line: a head and its J1/J2 tag stand 46 px over them
	bandLeftW  = 284.0      // the scoreboard, from x 16
	bandMidX   = 312.0      // the middle part: news or boss
	bandMidW   = 312.0
	bandMaxL   = 3     // lines of news
	bandSideX  = 640.0 // the right part: the police stars, the time and the kills of J1 / J2; under them the chips
	bandSideW  = helpBtnX - 12 - bandSideX
	bandStarsW = 76.0 // room of the police stars
	bandChipY  = 17.0
	bandChipDY = 17.0
)

// bandLevel: does this scenario have the band?
func bandLevel(def *LevelDef) bool { return def != nil && def.Band }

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

// bandForces: the forces on the scene as one line that fits the left part: the full names, or short ones when there are
// many (never cut).
func (g *Game) bandForces(forces []string) string {
	full := strings.Join(forces, " ")
	if g.textW(full, 1) <= bandLeftW {
		return full
	}
	short := strings.NewReplacer("PAWER RANGERS", "RANGERS", "MILITAR", "MIL", "POLICIA", "POL", "ASESINO", "ASES")
	var out []string
	for _, f := range forces {
		out = append(out, short.Replace(tr(f)))
	}
	return strings.Join(out, " ")
}

// bandChipLines: the chips (RETO, OBJ, CADENA) packed into the rows of the right part.
func (g *Game) bandChipLines() [][]hudChip {
	var out [][]hudChip
	var cur []hudChip
	for _, c := range g.hudChips() {
		if len(cur) > 0 && g.hudChipsW(append(append([]hudChip(nil), cur...), c)) > bandSideW {
			out = append(out, cur)
			cur = nil
		}
		cur = append(cur, c)
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// drawTopBand: the band itself, in the place of the HUD panel (drawHUD).
func (g *Game) drawTopBand(dst *ebiten.Image) {
	fillRect(dst, 0, 0, screenW, bandH, rgb(0x0a0c14))
	fillRect(dst, 0, bandH-2, screenW, 2, rgb(0x6a4ab0))
	cnt := g.hudCounts()
	// the scoreboard: people, guards, kills and points
	col := g.hudPeopleColor(cnt.people)
	drawPersonIcon(dst, 16, 8, col)
	ns := itoa(cnt.people)
	g.drawText(dst, ns, 31, 0, col, 2)
	x := 31 + math.Max(g.textW(ns, 2), 24) + 8
	drawGuardIcon(dst, x, 11)
	g.drawText(dst, itoa(cnt.guards), x+10, 8, rgb(0xff9a60), 1)
	x += 10 + math.Max(g.textW(itoa(cnt.guards), 1), 12) + 8
	g.drawText(dst, "BAJAS", x, 8, rgb(0xff6aa8), 1)
	g.drawText(dst, g.hudKillText(), x+g.textW("BAJAS ", 1), 0, rgb(0xff6aa8), 2)
	pts := g.points
	if g.mode == ModePlay {
		pts = int(math.Round(g.hud.pts))
	}
	ps := fmt.Sprintf("%04d", pts)
	g.drawText(dst, ps, 16+bandLeftW-g.textW(ps, 2), 0, rgb(0xb88cff), 2)
	// the progress bar, with the status icons after it, and the forces on the scene under them
	g.paintHUDBar(dst, 16, 28, 140, 4)
	g.drawHUDStatus(dst, 166, 25)
	if len(cnt.forces) > 0 {
		g.drawText(dst, g.bandForces(cnt.forces), 16, 34, rgb(0x90c8ff), 1)
	}
	// the middle: the boss or the news
	if g.bandBoss() {
		g.drawBandBoss(dst)
	} else if ls := g.bandNews(); len(ls) > 0 {
		y := math.Round((bandH - float64(len(ls))*15) / 2)
		for i, l := range ls {
			g.drawTextC(dst, l.s, bandMidX+bandMidW/2, y+float64(i)*15-1, l.c, 1)
		}
	}
	// the right part: the time, the kills of each player and the chips (the stars: drawStars)
	g.drawHUDClockAt(dst, bandSideX+bandStarsW, 4, 0)
	if g.is2P() {
		x := bandSideX + bandSideW
		pl := g.players()
		for i := len(pl) - 1; i >= 0; i-- {
			c := ringColor(pl[i])
			s := itoa(g.run.killsOf(i))
			x -= g.textW(s, 1)
			g.drawText(dst, s, x, 0, color.RGBA{c[0], c[1], c[2], 255}, 1)
			x -= 8
		}
	}
	for k, cl := range g.bandChipLines() {
		g.drawChipList(dst, cl, bandSideX, bandChipY+bandChipDY*float64(k), false)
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
		fillRect(dst, math.Round(bandMidX+bandMidW/2-float64(pips*16-2)/2)+float64(i)*16, 45, 14, 3, c)
	}
}
