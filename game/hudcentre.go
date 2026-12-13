package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE MIDDLE BOX OF THE BAND: one message at a time. It is the queue of the message bar (msgbar.go: urgent news, hint
// of the start, cards and trophies, records, tips, news) wrapped to the box and shown by pages of two lines; every page
// stays centrePageS seconds at least. With nothing to say: the guards, the forces on the scene and the ambulances.
// While a boss fights his life is there and the messages go to the bar at the bottom.
// ---------------------------------------------------------------------------

const (
	centrePageS  = 5.0 // v1.9.215: every message stays 5 s at least (3 before); a long one has a page of 5 s per two lines
	centreTextW  = bandMidW - 12
	centreLines  = 2
	centreLineDY = 17.0
)

func (g *Game) centreOn() bool { return g.bandOn() && g.mode == ModePlay && !g.bandBoss() }

// centrePages: the lines of an item cut into pages. The hint keeps the goal and the objective on pages of their own.
func (g *Game) centrePages(it barItem) [][]barLine {
	groups := [][]barLine{it.lines}
	if it.kind == barHint && len(it.lines) > 2 {
		groups = [][]barLine{it.lines[:2], it.lines[2:]}
	}
	var out [][]barLine
	for _, gr := range groups {
		var cur []barLine
		for _, l := range gr {
			ws := []string{l.s}
			if g.textW(l.s, 1) > centreTextW {
				ws = g.wrapBalanced(l.s, centreTextW)
			}
			// a message keeps together on one page when it fits in it (no orphan word or line on the next one)
			if len(cur) > 0 && len(cur)+len(ws) > centreLines {
				out, cur = append(out, cur), nil
			}
			for _, w := range ws {
				if len(cur) == centreLines {
					out, cur = append(out, cur), nil
				}
				cur = append(cur, barLine{w, l.c})
			}
		}
		if len(cur) > 0 {
			out = append(out, cur)
		}
	}
	return out
}

// wrapBalanced: wrapText with the lines of about the same length (the narrowest width that gives the same number of
// lines), so a last line is never one orphan word ("... ni uno en / pie").
func (g *Game) wrapBalanced(s string, w float64) []string {
	ls := g.wrapText(s, 1, w)
	n := len(ls)
	if n < 2 {
		return ls
	}
	lo, hi := w/2, w
	for hi-lo > 1 {
		mid := math.Floor((lo + hi) / 2)
		if t := g.wrapText(s, 1, mid); len(t) <= n && g.maxLineW(t) <= mid+0.5 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return g.wrapText(s, 1, hi)
}

func (g *Game) maxLineW(ls []string) (m float64) {
	for _, l := range ls {
		m = math.Max(m, g.textW(l, 1))
	}
	return
}

// centreTick: the clock of the pages of what is shown.
func (g *Game) centreTick(it barItem, dt float64) {
	b := &g.bar
	if !g.centreOn() || g.face == nil || it.kind == barNone {
		b.pageKey, b.pageT, b.pages = "", 0, 0
		return
	}
	key := fmt.Sprint(it.kind, it.lines[0].s)
	if key != b.pageKey {
		b.pageKey, b.pageT = key, 0
	}
	b.pages = len(g.centrePages(it))
	if !g.barCovered() {
		b.pageT += dt
	}
}

// centreRead: what is shown has had its seconds (true without the box).
func (g *Game) centreRead() bool {
	return !g.centreOn() || g.bar.pageT >= centrePageS*float64(g.bar.pages)
}

// centreLeft: the part of its time what is shown still has, for the bar under it.
func (g *Game) centreLeft(it barItem) float64 {
	total := centrePageS * float64(maxI(1, g.bar.pages))
	done := g.bar.pageT
	switch it.kind {
	case barHint:
		total, done = g.lh.dur(), g.lh.t
	case barToast:
		total, done = math.Max(total, toastLifeOf(g.toasts[0])), g.toasts[0].t
	case barMsg:
		total = math.Max(total, sayLife)
	}
	return clampF(1-done/total, 0, 1)
}

// drawBandCentre: the box.
func (g *Game) drawBandCentre(dst *ebiten.Image) {
	g.bar.drawn, g.lh.drawn = false, false
	it := g.barItemNow()
	if it.kind == barNone {
		g.drawBandIdle(dst)
		return
	}
	pages := g.centrePages(it)
	if len(pages) == 0 {
		return
	}
	p := pages[minI(int(g.bar.pageT/centrePageS), len(pages)-1)]
	if it.kind == barHint { // the hint has its own clock: its pages share it
		p = pages[minI(int(g.lh.t/g.lh.dur()*float64(len(pages))), len(pages)-1)]
	}
	fillRect(dst, bandMidX, bandMidY, bandMidW, bandMidH, rgb(0x1a1220))
	bandFrame(dst, bandMidX, bandMidY, bandMidW, bandMidH, it.accent)
	y := 13.0
	if len(p) == 1 {
		y = 21
	}
	for i, l := range p {
		g.drawTextC(dst, l.s, bandMidX+bandMidW/2, y+float64(i)*centreLineDY, l.c, 1)
	}
	fillRect(dst, bandMidX+1, bandMidY+bandMidH-4, math.Round((bandMidW-2)*g.centreLeft(it)), 3, it.accent)
	g.bar.drawn, g.bar.rect = true, [4]float64{bandMidX, bandMidY - bandH, bandMidW, bandMidH}
	if it.kind == barHint {
		g.lh.drawn, g.lh.rect = true, g.bar.rect
	}
}

// drawBandIdle: with no message: the guards, who else is here and (2 players) the ambulances.
func (g *Game) drawBandIdle(dst *ebiten.Image) {
	cnt := g.hudCounts()
	cx := bandMidX + bandMidW/2
	first := fmt.Sprintf("%s %d", tr("GUARDIAS"), cnt.guards)
	if len(cnt.forces) > 0 {
		first = g.bandForces(cnt.forces, centreTextW)
		if both := fmt.Sprintf("%s %d · %s", tr("GUARDIAS"), cnt.guards, first); g.textW(both, 1) <= centreTextW {
			first = both
		}
	}
	second := ""
	if g.is2P() && !g.isHell() {
		second = g.reviveHudLine()
		if g.textW(second, 1) > centreTextW {
			second = g.barCut(tr(second), centreTextW)
		}
	}
	y := 13.0
	if second == "" {
		y = 21
	}
	g.drawTextC(dst, first, cx, y, rgb(0x9a94b8), 1)
	if second != "" {
		g.drawTextC(dst, second, cx, y+centreLineDY, rgb(0x9a94b8), 1)
	}
}

// sayUrgent: news that cannot wait: it takes the place of the one shown (which goes back to the front of the queue).
func (g *Game) sayUrgent(s string) {
	if !g.bandOn() {
		g.sayOffer(s)
		return
	}
	if sayRecent(s) {
		return
	}
	if len(g.msgs) > 0 && g.msgs[0].text != sayState.urgent {
		sayState.queue = append([]sayItem{{g.msgs[0].text, sayClock()}}, sayState.queue...)
	}
	g.msgs = g.msgs[:0]
	if sayState.mem == nil {
		sayState.mem = map[string]float64{}
	}
	sayState.urgent, sayState.last, sayState.lastAt, sayState.mem[s] = s, s, sayClock(), sayClock()
	g.sayShow(s)
}

// retoUnit: what a counting RETO counts, for the news of its progress.
var retoUnit = map[string][2]string{
	"cadena":    {"bajas seguidas", "kills in a row"},
	"limpieza":  {"cuerpos escondidos", "bodies hidden"},
	"trampero":  {"bajas con trampas", "trap kills"},
	"sinrastro": {"bajas limpias", "clean kills"},
}

// bandEvents: the things that used to be notes on the stage are said in the box, once each (updateMsgBar).
func (g *Game) bandEvents() {
	if !g.bandOn() || g.mode != ModePlay {
		return
	}
	b := &g.bar
	if r := g.rt; r != nil && r.state == rsActive && r.def().kind == rkCount {
		if n := g.retoProgress(); n > b.retoN && n < r.def().need {
			b.retoN = n
			g.sayOffer(fmt.Sprintf(tr("Reto: %d de %d %s"), n, r.def().need, objLang(retoUnit[r.def().id])))
		}
	}
	if r := g.obj; r != nil && r.state == rsActive && r.o.kind == rkCount {
		if n := g.objProgress(); n > b.objN && n < r.o.need {
			b.objN = n
			g.sayOffer(fmt.Sprintf(tr("Objetivo: %d de %d · %s"), n, r.o.need, objShort(r.o.key, objLang(r.o.name))))
		}
	}
	if left, ok := g.cdLeft(); ok && !g.cd.fired {
		if b.cdSaid == 0 || (b.cdSaid == 1 && left <= 60) {
			b.cdSaid = 1
			if left <= 60 {
				b.cdSaid = 2
			}
			g.sayUrgent(fmt.Sprintf(tr("LA FIESTA ACABA EN %d:%02d"), int(left)/60, int(left)%60))
		}
	}
	if !g.is2P() {
		return
	}
	for i, p := range g.players() {
		if i > 1 {
			break
		}
		if held := p.jail.held && !p.dead; held != b.held[i] {
			b.held[i] = held
			if held {
				o := g.otherPlayer(p)
				switch {
				case p.jail.picks:
					g.sayUrgent("Ganzúas entregadas: las cadenas ceden solas")
				case o != nil && o.jail.held:
					g.sayUrgent("Espera a que el otro se libere")
				default:
					g.sayUrgent("El otro: E junto a él, 5 s sin que le vean")
				}
			}
		}
		if hurt := p.dead && g.reviveHurtLeft(p) > 0; hurt != b.hurt[i] {
			b.hurt[i] = hurt
			if nb, ok := g.reviveNoticeBox(0); hurt && ok {
				g.sayUrgent(tr(nb.l1) + ". " + tr(nb.l2))
			}
		}
	}
}

func init() {
	for k, v := range map[string]string{
		"QUEDAN": "LEFT", "CAÍDO": "DOWN", "HERIDO": "HURT", "DETENIDO": "HELD", "PRESO": "HELD",
		"ÚLTIMA VIDA": "LAST LIFE", "BUSCADO": "WANTED", "TE VIERON": "SEEN", "TRAJE VIP": "VIP SUIT",
		"HUMO": "SMOKE", "CADENA x%d": "CHAIN x%d", "GUARDIAS": "GUARDS", "De hoy": "Daily",
		"Reto: %d de %d %s": "Challenge: %d of %d %s", "Objetivo: %d de %d · %s": "Goal: %d of %d · %s",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
