package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// THE BAND ACROSS THE TOP: the scoreboard of the party. Since 1.9.214 it is in EVERY party (campaign and secret ones)
// and it takes no room from the scenery: it is the top strip of the 960x600 canvas and the whole stage of 960x540 goes
// under it (canvas.go). It is painted on its own image (g.bandLayer, 960x60). Fixed columns that never move:
//
//	J1/J2 (hearts, kills, points, state) | ONE message | QUEDAN / TIEMPO / stars | RETO / OBJ | "?" and trophies
//
// The texts of the middle box come from the same queue as the bar at the bottom (msgbar.go), see hudcentre.go.

const (
	bandH       = 60.0
	bandMidX    = 310.0 // the middle box: one message, or the life of the boss
	bandMidW    = 246.0
	bandMidY    = 8.0
	bandMidH    = 44.0
	bandStateX  = 214.0 // the state chip of each player
	bandStateW  = 76.0
	bandNumX    = 574.0 // QUEDAN / TIEMPO: label from here...
	bandNumR    = 660.0 // ...value ending here
	bandSideX   = 676.0 // the RETO / OBJ rows...
	bandSideR   = 842.0 // ...ending here
	bandRowH    = 18.0
	bandQuedanY = 15.0 // the plate of the QUEDAN count (scale 2: 22 rows of ink + 2 px of paper each side)
	bandQuedanH = 26.0
	bandTimeY   = 42.0 // the TIEMPO row under it
	bandRow1Y   = 10.0
	bandRow2Y   = 32.0
	bandStarsX  = 614.0 // the police stars: right of the QUEDAN label, 8 px each
	bandStarsY  = 5.0
	bandPadY    = 4.0 // the rows of the boss are centred in the band
)

// bandSepX: the thin rules between the columns.
var bandSepX = [4]float64{300, 566, 668, 848}

// bandHUD: the HUD of the parties is the band. Only the tests of the old corner panel (hud.go) switch it off.
var bandHUD = true

func (g *Game) bandOn() bool { return bandHUD && g.lvl != nil }

// bandNoteTop: g.hud.bottom with the band: the column of notes of the stage (countdown, OBJETO, ambulance) starts at
// hudY, where the corner panel used to be (hudSide, countdown.go).
const bandNoteTop = hudY + 3 - hudSideGap

// cornerImg: where the "?" and the trophy counter are painted, and cornerDY what to add to a cursor of the stage to
// compare it with them: in a party they are in the band, over the stage.
func (g *Game) cornerImg(dst *ebiten.Image) *ebiten.Image {
	if g.cornerInBand() {
		return g.bandLayer()
	}
	return dst
}

func (g *Game) cornerInBand() bool { return g.bandOn() && g.partyScreen() }

func (g *Game) cornerDY() int {
	if g.cornerInBand() {
		return int(bandH)
	}
	return 0
}

func (g *Game) bandBoss() bool {
	return g.boss != nil && g.boss.phase >= bpJump && g.boss.phase < bpDone
}

// bandForces: the forces on the scene as one line of at most w px: the full names, or short ones when there are many
// (never cut).
func (g *Game) bandForces(forces []string, w float64) string {
	full := strings.Join(forces, " ")
	if g.textW(full, 1) <= w {
		return full
	}
	short := strings.NewReplacer("PAWER RANGERS", "RANGERS", "MILITAR", "MIL", "POLICIA", "POL", "ASESINO", "ASES")
	var out []string
	for _, f := range forces {
		out = append(out, short.Replace(tr(f)))
	}
	s := strings.Join(out, " ")
	if g.textW(s, 1) <= w {
		return s
	}
	// every force at once: initials
	return strings.NewReplacer("POLICE:", "P:", "POL:", "P:", "MILY:", "M:", "MIL:", "M:", "RANGERS:", "PR:", "KILLER:", "K:", "ASES:", "A:").Replace(s)
}

// bandFrame: a 1 px frame.
func bandFrame(dst *ebiten.Image, x, y, w, h float64, c color.RGBA) {
	fillRect(dst, x, y, w, 1, c)
	fillRect(dst, x, y+h-1, w, 1, c)
	fillRect(dst, x, y, 1, h, c)
	fillRect(dst, x+w-1, y, 1, h, c)
}

// bandTextR: s ending at x.
func (g *Game) bandTextR(dst *ebiten.Image, s string, x, y float64, c color.RGBA) {
	g.hiAlign = hiRight
	g.drawText(dst, s, math.Round(x-g.textW(s, 1)), y, c, 1)
}

// drawTopBand: the band itself, in the place of the HUD panel (drawHUD); dst is the image of the band.
func (g *Game) drawTopBand(dst *ebiten.Image) {
	fillRect(dst, 0, 0, screenW, bandH, rgb(0x0a0c14))
	fillRect(dst, 0, bandH-2, screenW, 2, rgb(0x6a4ab0))
	for _, x := range bandSepX {
		fillRect(dst, x, 10, 1, 40, rgb(0x2a2e44))
	}
	g.drawBandPlayers(dst)
	if g.bandBoss() {
		g.drawBandBoss(dst)
	} else {
		g.drawBandCentre(dst)
	}
	g.drawBandNumbers(dst)
	g.drawBandGoals(dst)
}

// bandRowY: the top of the row of player i (one player: centred in the band).
func (g *Game) bandRowY(i int) float64 {
	if !g.is2P() {
		return (bandH - 2 - bandRowH) / 2
	}
	if i == 0 {
		return bandRow1Y
	}
	return bandRow2Y
}

// bandHearts: the hearts of player i, only in the parties that use them.
func (g *Game) bandHearts(i int) (hp, top int, blink, ok bool) {
	k := minI(i, 1)
	switch {
	case g.maze != nil && g.mazeFogOn():
		return g.maze.hp[k], mazeHearts, g.maze.imm[k] > 0, true
	case g.bonus != nil && g.bonus.kind == huntedIcon:
		return g.bonus.hp[k], huntHearts, g.bonus.imm[k] > 0, true
	case g.royale != nil:
		return g.royale.hp[k], royHearts, g.royale.imm[k] > 0, true
	}
	return 0, 0, false, false
}

// bandState: one thing that is happening to a player.
type bandState struct {
	s    string
	fill float64 // >0: a gauge behind the text (WALLY's fatigue)
	hot  bool
}

// bandStates: everything player i has on him now; the chip shows them in turn.
func (g *Game) bandStates(i int, p *Player) []bandState {
	var out []bandState
	add := func(s string) { out = append(out, bandState{s: s}) }
	if p.dead {
		if left := g.reviveHurtLeft(p); left > 0 {
			return []bandState{{s: tr("HERIDO") + " " + reviveClock(left), hot: true}}
		}
		return []bandState{{s: tr("CAÍDO"), hot: true}}
	}
	if p.jail.held {
		s := tr("DETENIDO")
		if p.jail.picks {
			left := int(math.Ceil(jailBreakT - p.jail.t))
			s = fmt.Sprintf("%d:%02d", left/60, left%60) + " " + tr("PRESO")
		}
		return []bandState{{s: s, hot: true}}
	}
	if p.jail.lastLife {
		out = append(out, bandState{s: tr("ÚLTIMA VIDA"), hot: true})
	}
	if g.isSuspectP(p) {
		out = append(out, bandState{s: tr("BUSCADO"), hot: true})
	} else if g.playerAlert(p) {
		out = append(out, bandState{s: tr("TE VIERON"), hot: true})
	}
	if p.suitT > 0 {
		add(tr("TRAJE VIP"))
	}
	if p.item == "disguise" || p.spare == "disguise" || p.disguised {
		add(tr("DISFRAZ"))
	}
	if p.item == "poison" || p.spare == "poison" {
		s := tr("VENENO")
		if p.doses > 0 {
			s += " x" + itoa(p.doses)
		}
		add(s)
	}
	if p.item == "smoke" || p.spare == "smoke" {
		add(tr("HUMO") + " x1")
	}
	if n := g.chainNow(i); n >= 2 {
		add(fmt.Sprintf(tr("CADENA x%d"), n))
	}
	if s := g.bonus; s != nil && s.kind == wallyIcon && s.introT <= 0 {
		k := minI(i, 1)
		st := bandState{s: tr("CANSANCIO"), fill: clampF(s.fat[k], 0, 1)}
		if s.tired[k] > 0 {
			st = bandState{s: tr("¡CANSADO!"), fill: 1, hot: true}
		}
		return append([]bandState{st}, out...) // the gauge is always the one seen
	}
	return out
}

// drawBandPlayers: one row per player, in his colour, the columns aligned. The points are those of the party (shared).
func (g *Game) drawBandPlayers(dst *ebiten.Image) {
	pts := g.points
	if g.mode == ModePlay {
		pts = int(math.Round(g.hud.pts))
	}
	for i, p := range g.players() {
		if p == nil {
			continue
		}
		y := g.bandRowY(i)
		col := playerColor(i)
		light := hudLerp(col, rgb(0xffffff), 0.65)
		fillRect(dst, 16, y, 24, bandRowH, col)
		name := g.playerName(p)
		g.hiAlign = hiCentre
		g.drawText(dst, name, math.Round(28-g.textW(name, 1)/2), y+1, rgb(0x0a0c14), 1)
		if hp, top, blink, ok := g.bandHearts(i); ok {
			for k := 0; k < top; k++ {
				c := col
				if k >= hp {
					c = rgb(0x3a3040)
				} else if blink && int(g.time*10)%2 == 0 {
					c = rgb(0xffffff)
				}
				for r, row := range mazeHeartRows {
					for x := 0; x < len(row); x++ {
						if row[x] == '#' {
							fillRect(dst, 48+float64(k)*11+float64(x), y+6+float64(r), 1, 1, c)
						}
					}
				}
			}
		}
		g.drawText(dst, "BAJAS", 90, y+1, col, 1)
		g.bandTextR(dst, itoa(g.run.killsOf(i)), 152, y+1, light)
		if !g.is2P() {
			g.bandTextR(dst, fmt.Sprintf("%06d", pts), 204, y+1, rgb(0xb88cff))
		}
		if sts := g.bandStates(i, p); len(sts) > 0 {
			st := sts[0]
			if st.fill == 0 {
				st = sts[int(g.time/2)%len(sts)]
			}
			if st.fill > 0 {
				c := rgb(0x2c6a36)
				switch {
				case st.hot || st.fill >= 0.8:
					c = rgb(0x8a2236)
				case st.fill >= 0.5:
					c = rgb(0x7a5a18)
				}
				fillRect(dst, bandStateX, y, math.Round(bandStateW*st.fill), bandRowH, c)
			}
			edge := col
			if st.hot && int(g.time*3)%2 == 0 {
				edge = rgb(0xffffff)
			}
			bandFrame(dst, bandStateX, y, bandStateW, bandRowH, edge)
			g.hiAlign = hiCentre
			g.drawText(dst, st.s, math.Round(bandStateX+bandStateW/2-g.textW(st.s, 1)/2), y+1, light, 1)
		}
	}
	if g.is2P() { // the points of the party, once, between the two rows
		g.bandTextR(dst, fmt.Sprintf("%06d", pts), 204, (bandRow1Y+bandRow2Y)/2+1, rgb(0xb88cff))
	}
}

// bandLeft: the guests still standing, "n/N" (BATTLE ROYALE: the ones alive).
func (g *Game) bandLeft() string {
	switch {
	case g.royale != nil:
		return itoa(g.royale.alive)
	case g.total <= 0:
		return itoa(g.aliveCount())
	}
	return fmt.Sprintf("%d/%d", g.aliveCount(), g.total)
}

// drawBandNumbers: QUEDAN (the number that matters: big, in a plate), TIEMPO (the closing time of the party takes its
// place) and the police stars (right of the QUEDAN label). v1.9.215: the count is at scale 2 on a dark plate framed in
// its colour, the most striking thing of the band.
func (g *Game) drawBandNumbers(dst *ebiten.Image) {
	grey := rgb(0x8a8fa8)
	g.drawText(dst, "QUEDAN", bandNumX, 0, grey, 1)
	pc := g.hudPeopleColor(g.hudCounts().people)
	fillRect(dst, bandNumX-2, bandQuedanY, bandNumR-bandNumX+4, bandQuedanH, rgb(0x14081c))
	bandFrame(dst, bandNumX-2, bandQuedanY, bandNumR-bandNumX+4, bandQuedanH, pc)
	val := g.bandLeft()
	vc := hudLerp(pc, rgb(0xffffff), 0.35)
	vx := math.Round(bandNumR - 4 - g.textW(val, 2))
	g.drawText(dst, val, vx, bandQuedanY+2-fontInkTop*2, vc, 2)
	label, tv, c := objLang([2]string{"TIEMPO", "TIME"}), hudClockText(g.clockTime()), hudClockColor(g.clockTime())
	if left, ok := g.cdLeft(); ok {
		_, c = g.cdText()
		label, tv = objLang([2]string{"CIERRA", "CLOSES"}), hudClockText(math.Ceil(left))
	}
	g.drawText(dst, label, bandNumX, bandTimeY, grey, 1)
	g.bandTextR(dst, tv, bandNumR, bandTimeY, c)
	g.drawStars(dst)
}

// bandGoal: one row of the RETO / OBJ column.
type bandGoal struct {
	tag, name, num string
	c              color.RGBA
	state          int // rsActive, rsSafe, rsFailed
	info           int // hudInfoReto / hudInfoObj
}

func (g *Game) bandGoalRows() []bandGoal {
	if g.stealth || g.mode != ModePlay {
		return nil
	}
	var out []bandGoal
	if g.challenge {
		num := "x3"
		if left, ok := g.dailyTimeLeft(); ok {
			num = hudClockText(left)
		}
		out = append(out, bandGoal{tag: "RETO", name: "De hoy", num: num, c: rgb(0xff9a3c)})
	}
	if r := g.rt; r != nil {
		d := r.def()
		row := bandGoal{tag: "RETO", name: retoShort(d.id, d.name), c: rgb(0xff9a3c), state: r.state, info: hudInfoReto}
		switch d.kind {
		case rkCount:
			row.num = fmt.Sprintf("%d/%d", minI(g.retoProgress(), d.need), d.need)
		case rkCalm:
			row.num = hudClockText(math.Max(0, retoCalmS-g.clockTime()))
		case rkFast:
			row.num = hudClockText(math.Max(0, retoFastS-g.clockTime()))
		}
		out = append(out, row)
	}
	if r := g.obj; r != nil {
		o := r.o
		row := bandGoal{tag: "OBJ", name: objShort(o.key, objLang(o.name)), c: rgb(0xffd84a), state: r.state, info: hudInfoObj}
		switch o.kind {
		case rkCount:
			row.num = fmt.Sprintf("%d/%d", minI(g.objProgress(), o.need), o.need)
			if o.key == "casino" {
				row.name = fmt.Sprintf("VIP · extra %d/%d", maxI(0, objCasSpare-g.objCount(objCasOtherK)), objCasSpare)
			}
		case rkFast:
			row.num = hudClockText(math.Max(0, o.secs-g.clockTime()))
		}
		out = append(out, row)
	}
	if len(out) > 2 {
		out = out[len(out)-2:]
	}
	return out
}

// drawBandGoals: the tag, the short name and n/m; green with a tick when done, grey and struck through when lost.
func (g *Game) drawBandGoals(dst *ebiten.Image) {
	for k, r := range g.bandGoalRows() {
		y := bandRow1Y + float64(k)*(bandRow2Y-bandRow1Y)
		tag, txt, num := r.c, rgb(0xffffff), r.c
		switch r.state {
		case rsSafe:
			tag, txt, num = rgb(0x60e090), rgb(0x60e090), rgb(0x60e090)
		case rsFailed:
			tag, txt, num = rgb(0x5a5a6a), rgb(0x8a8a9a), rgb(0x8a8a9a)
		}
		if r.info != hudInfoNone && g.hudChipHot(r.info) {
			fillRect(dst, bandSideX-2, y-1, bandSideR-bandSideX+4, bandRowH+2, rgba(0xffffff, 40))
		}
		fillRect(dst, bandSideX, y, 34, bandRowH, tag)
		name := r.tag
		if uiLang == "en" { // short words that fit the tag, never translated again
			name = map[string]string{"RETO": "DARE", "OBJ": "GOAL"}[r.tag]
		}
		g.hiAlign = hiCentre
		g.drawText(dst, name, math.Round(bandSideX+17-g.textW(name, 1)/2), y+1, rgb(0x0a0c14), 1)
		const nameX = bandSideX + 40
		g.drawText(dst, r.name, nameX, y+1, txt, 1)
		switch r.state {
		case rsSafe: // a tick of pixels
			for i, d := range [9][2]float64{{0, 4}, {1, 5}, {2, 6}, {3, 5}, {4, 4}, {5, 3}, {6, 2}, {7, 1}, {8, 0}} {
				_ = i
				fillRect(dst, bandSideR-10+d[0], y+5+d[1], 2, 2, num)
			}
		case rsFailed:
			fillRect(dst, nameX, y+9, math.Ceil(g.textW(r.name, 1)), 1, txt)
		default:
			g.bandTextR(dst, r.num, bandSideR, y+1, num)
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
		g.drawText(dst, g.barCut(tr(names[i]), w-g.textW(c, 1)-8), x, 3+bandPadY, rgb(0xf8c8f0), 1)
		g.hiAlign = hiRight
		g.drawText(dst, c, x+w-g.textW(c, 1), 3+bandPadY, rgb(0xf0e0a0), 1)
		fillRect(dst, x, 21+bandPadY, w, 10, rgb(0x2a1238))
		col := rgb(0xc82a98)
		if b.flash > 0 {
			col = rgb(0xfff0c0)
		}
		fillRect(dst, x, 21+bandPadY, math.Round(w*clampF(float64(hp[i])/float64(n), 0, 1)), 10, col)
		for k := 1; k < n && w/float64(n) >= 6; k++ { // the notches of the segments
			fillRect(dst, x+math.Round(w*float64(k)/float64(n)), 21+bandPadY, 2, 10, rgb(0x0a0c14))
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
			g.hiAlign = hiCentre
			g.drawText(dst, s, x+math.Round((w-g.textW(s, 1))/2), 30+bandPadY, rgb(0xd8d0e8), 1)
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
		fillRect(dst, math.Round(bandMidX+bandMidW/2-float64(pips*16-2)/2)+float64(i)*16, 45+bandPadY, 14, 3, c)
	}
}
