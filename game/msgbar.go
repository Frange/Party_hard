package game

import (
	"flag"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE MESSAGE BAR (owner, v1.7.0 point 8): the messages of the party took too much room at the top (up to two news
// lines, the trophy / RETO / objective pills, the hint plate...). Now, in a party, there is ONE message on screen at a
// time, at the very bottom (over the road / the foot of the map), in a small bar of one or two lines:
//
//   - (v1.9.207) the one-time tips of the first parties (tips.go) are shown here too, after the cards and before the news.
//   - what it shows, by priority: the hint plate of the start (the goal of the party and the objective of the level,
//     levelhint.go: it has the bar for its seconds, and the news wait for it even while the start marker blinks), then
//     the cards (objective met / failed, RETO, secret guest, trophies: g.toasts), then the news of g.say (bubbles.go).
//   - the news come one by one (sayShown = 1): with more waiting, each stays barMsgBusy seconds; the queue keeps the
//     newest sayQueued and drops what waited sayStale seconds once the bar was free (old news is no news). A message
//     already read (barMsgRead) and covered by a card is dropped instead of coming back.
//   - it never bothers the player: while a player walks under it (or barHideIn px around) it is not drawn, and the
//     clock of what it shows waits up to barHideHold seconds (barHintHold for the objectives of the start, as many
//     parties start right over the road) so it is not lost.
//   - margins: >= barEdge px to the bottom edge, >= barGap px over the key strips of the first seconds (1 and 2
//     players) and never wider than the screen minus its margins (barRoom), the text barPadX/barPadY inside.
//
// Out of a party (menus, newspaper) the trophy pill keeps its old place at the top (drawToast).
// ---------------------------------------------------------------------------

const (
	barEdge     = 16.0 // to the bottom edge of the screen
	barGap      = 16.0 // to the key strips of the first seconds (v1.9.207: 16, it was 12)
	barPadX     = 8.0  // text inside the bar, left and right
	barPadY     = 6.0  // ... and top and bottom
	barLineH    = 12.0 // the step of the two lines
	barMaxLines = 2
	barHideIn   = 10.0 // a player this close to the bar hides it...
	barHideOut  = 18.0 // ...and it comes back once he is this far (no blinking on the edge)
	barHideHold = 4.0  // seconds the clock of the shown message waits while hidden (then it runs again)
	barHintHold = 15.0 // ...the hint of the start (the objectives): the players often start right over the road
	barMsgRead  = 1.5  // a news line on screen this long and then covered by a card is dropped (already read)
	barMsgBusy  = 5.0  // seconds a news line stays at least when two or more wait (v1.9.215: 5, it was 2.5)
	sayLife     = 5.0  // seconds a news line stays alone
	keyStripT   = 16.0 // the one-player key strip of the foot (drawHUD) is on for these seconds
	barTagW     = 18.0 // the width of a player (and of his J1/J2 tag)
	barTagH     = 18.0 // the tag and the alert over his head
)

// What the bar shows.
const (
	barNone = iota
	barHint
	barToast
	barMsg
	barTip // a one-time tip of the first parties (tips.go)
	barRec // a record (only in the box of the band)
)

type barLine struct {
	s string // translated (or a Spanish key: drawText translates it)
	c color.RGBA
}

type barItem struct {
	kind   int
	lines  []barLine
	accent color.RGBA
}

// msgBarState: the bar of the party (g.bar); reset with the HUD at every party.
type msgBarState struct {
	kind   int     // what the bar showed in the last update
	hidden bool    // a player is under it: not drawn
	hold   float64 // seconds the current item has waited while hidden
	key    string  // the item those seconds belong to
	// what the last frame drew (tests)
	drawn bool
	rect  [4]float64
	// the box of the band (hudcentre.go)
	pageKey     string
	pageT       float64
	pages       int
	retoN, objN int
	cdSaid      int
	held, hurt  [2]bool
}

// msgBarDemo: the debug flag -msgbar N (captures): 1 says three news lines at the start (they wait for the hint),
// 2 also puts player 1 under the bar while it shows one (the bar hides), 3 shows the "objective met" card, 4 only
// walks the players away from the bar (to see the hint of the start).
var msgBarDemo = flag.Int("msgbar", 0, "in the party: queue news (1), and walk under the bar (2), the objective card (3), the hint with the players away (4), a trophy from the top (5) (debug)")

// barRoom: the widest the bar may be: centred, barEdge clear of both edges.
func barRoom() float64 { return screenW - 2*barEdge }

// barBottom: the lowest y of the bar: barEdge over the edge, or barGap over the key strips of the first seconds.
func (g *Game) barBottom() float64 {
	if g.mode == ModePlay && twoPlayerMode && g.time <= controlsHelpTime && g.keyStripOn() {
		return screenH - 64 - barGap // drawControlsHelp (players.go): its box starts at screenH-64
	}
	if g.mode == ModePlay && !twoPlayerMode && g.time < keyStripT && g.keyStripOn() {
		return screenH - 26 - barGap // the key strip of drawHUD starts at screenH-26
	}
	return screenH - barEdge
}

// levelHintPending: the hint plate of the start still has to be shown (or is on): the news wait for it.
func (g *Game) levelHintPending() bool {
	h := &g.lh
	return levelHintOn && !h.closed && len(h.lines) > 0 && h.t < h.dur() && g.mode == ModePlay && !g.stealth && g.lvl != nil
}

// barBusy: the news may not take the bar now (the hint of the start, or a card, goes first).
func (g *Game) barBusy() bool {
	return g.mode == ModePlay && (g.levelHintPending() || len(g.toasts) > 0 || g.tipActive()) // (a one-time tip too: tips.go)
}

// barToastLines: the two lines of a card in the bar and the colour of the first one.
func (g *Game) barToastLines(tt trophyToast) (string, string, color.RGBA) {
	switch {
	case tt.reto > 0:
		a, b := retoToastLines(tt.reto-1, tt.retoDone)
		if tt.retoDone {
			return a, b, rgb(0x60e090)
		}
		return a, b, rgb(0xff9030)
	case tt.secretGuest > 0:
		a, b := secretToastLines(tt)
		return a, b, rgb(0xf0c030)
	case tt.medal > 0:
		a, b := g.objToastLines(tt)
		if tt.objFail {
			return a, b, rgb(0xff4a3a)
		}
		return a, b, rgb(0xf0c030)
	}
	head := "¡Trofeo desbloqueado!"
	if tt.secret {
		head = "¡Trofeo secreto desbloqueado!"
	}
	return tr(head) + "  " + tr(tt.name), tr("Premio: ") + tr(tt.reward), rgb(0xe8c040)
}

// barItemNow: the one thing the bar shows now (kind barNone: nothing).
func (g *Game) barItemNow() barItem {
	if g.mode != ModePlay {
		return barItem{}
	}
	if g.bandOn() && len(g.msgs) > 0 && g.msgs[0].text == sayState.urgent { // urgent news go before everything
		return barItem{kind: barMsg, accent: rgb(0xff9a3c), lines: g.barFit([]barLine{{g.msgs[0].text, rgb(0xffffff)}})}
	}
	if g.levelHintActive() {
		it := barItem{kind: barHint, accent: rgb(0xf0e060)}
		obj := len(g.lh.lines) > 3 && g.lh.t >= lhDur/2 // the objective of the level: the goal in gold, the special line under it
		shown := g.levelHintShown()
		if g.centreOn() { // the box pages every line itself
			shown, obj = g.lh.lines, false
		}
		for i, l := range shown {
			col := rgb(0xf0e060)
			if i > 0 {
				col = rgb(0xe8e4f4)
			}
			if obj {
				it.accent, col = rgb(0xf0c030), rgb(0xf0c030)
				if i > 0 {
					col = rgb(0xe8b860)
				}
			}
			it.lines = append(it.lines, barLine{l, col})
		}
		it.lines = g.barFit(it.lines)
		return it
	}
	if len(g.toasts) > 0 && !g.toastHeld() {
		if trophyPill(g.toasts[0]) && !g.bandOn() { // a trophy drops from the top (drawToast); the bar keeps quiet for its seconds
			return barItem{}
		}
		a, b, c := g.barToastLines(g.toasts[0])
		return barItem{kind: barToast, accent: c, lines: g.barFit([]barLine{{a, c}, {b, rgb(0xf4f6ff)}})}
	}
	if g.bandOn() && len(g.rec.q) > 0 { // a record (records_toast.go): in the band like the rest
		t, gold := g.rec.q[0], rgb(0xffe070)
		lines := []barLine{{t.head, gold}, {t.sub, rgb(0xf4f6ff)}}
		if t.murrey != "" {
			lines = append(lines, barLine{tr("Murrey") + ": " + tr(t.murrey), rgb(0xd8d0f0)})
		}
		return barItem{kind: barRec, accent: gold, lines: g.barFit(lines)}
	}
	if it, ok := g.tipBarItem(); ok { // a one-time tip of the first parties (tips.go): after the cards, before the news
		return it
	}
	if len(g.msgs) > 0 {
		return barItem{kind: barMsg, accent: rgb(0x6a5a9a), lines: g.barFit([]barLine{{g.msgs[0].text, rgb(0xffffff)}})}
	}
	return barItem{}
}

// barFit: the lines wrapped to the room of the bar, at most barMaxLines (the last one cut with "..." if needed).
func (g *Game) barFit(in []barLine) []barLine {
	if g.centreOn() { // the box of the band wraps and pages them itself
		return in
	}
	inner := barRoom() - 2*barPadX
	var out []barLine
	for _, l := range in {
		if g.textW(l.s, 1) <= inner {
			out = append(out, l)
			continue
		}
		for _, s := range g.wrapText(l.s, 1, inner) {
			out = append(out, barLine{s, l.c})
		}
	}
	if len(out) > barMaxLines {
		last := out[barMaxLines-1]
		for _, l := range out[barMaxLines:] {
			last.s += " " + tr(l.s)
		}
		last.s = g.barCut(tr(last.s), inner)
		out = append(out[:barMaxLines-1], last)
	}
	return out
}

// barCut: s shortened with "..." to fit in w px.
func (g *Game) barCut(s string, w float64) string {
	if g.textW(s, 1) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && g.textW(string(r)+"...", 1) > w {
		r = r[:len(r)-1]
	}
	return string(r) + "..."
}

// barTextH: the height of a scale-1 line (the font box).
func (g *Game) barTextH() float64 { return g.hudInfoTextH() }

// barRect: where the bar of that item goes (centred, at barBottom).
func (g *Game) barRect(it barItem) (x, y, w, h float64) {
	tw := 0.0
	for _, l := range it.lines {
		tw = math.Max(tw, math.Ceil(g.textW(l.s, 1)))
	}
	w = math.Min(tw+2*barPadX, barRoom())
	h = float64(len(it.lines)-1)*barLineH + g.barTextH() + 2*barPadY
	x = math.Round(screenW/2 - w/2)
	y = math.Round(g.barBottom() - h)
	return
}

// barPlayerNear: a player (alive, on screen) is within m px of the rectangle.
func (g *Game) barPlayerNear(x, y, w, h, m float64) bool {
	bk := 1.0
	if g.charSc > 0 {
		bk = math.Max(0.6, g.charSc)
	}
	for _, pl := range g.players() {
		if pl == nil || pl.dead {
			continue
		}
		cx, fy := g.wx(pl.pos.X), g.wy(pl.pos.Y)
		// the box the bubbles keep clear of (bubbles.go), the body from the feet up, plus the tag over the head (J1/J2)
		if cx+barTagW/2 > x-m && cx-barTagW/2 < x+w+m && fy+2 > y-m && fy-40*bk-barTagH < y+h+m {
			return true
		}
	}
	return false
}

// barPaused: the clock of the shown item waits (hidden under a player, for barHideHold seconds at most).
func (g *Game) barPaused() bool {
	hold := barHideHold
	if g.bar.kind == barHint || g.bar.kind == barTip { // (a one-time tip waits as long as the hint: tips.go)
		hold = barHintHold
	}
	return g.bar.hidden && g.bar.hold < hold
}

// updateMsgBar: what the bar shows, whether a player hides it, and the rules of the news (call at the top of
// updatePlay, before the clocks of the news, the hint and the cards run).
func (g *Game) updateMsgBar(dt float64) {
	g.msgBarDemoStep()
	g.bandEvents()
	b := &g.bar
	it := g.barItemNow()
	b.kind = it.kind
	if it.kind == barNone {
		b.hidden, b.key, b.hold = false, "", 0
		return
	}
	key := fmt.Sprint(it.kind, it.lines[0].s)
	if it.kind == barHint {
		key = "hint" // its two halves are one item: the hold is not counted twice
	}
	if key != b.key {
		b.key, b.hold = key, 0
	}
	g.centreTick(it, dt)
	if g.centreOn() { // the box of the band is over nobody
		b.hidden = false
	} else {
		x, y, w, h := g.barRect(it)
		m := barHideIn
		if b.hidden {
			m = barHideOut
		}
		b.hidden = g.barPlayerNear(x, y, w, h, m)
	}
	if b.hidden {
		b.hold += dt
	}
	if it.kind != barMsg && len(g.msgs) > 0 && g.msgs[0].t <= sayLife-barMsgRead {
		g.msgs = g.msgs[1:] // read, then covered by a card: it does not come back
	}
}

// tickMsgBar: the clocks of the bar (updatePlay): what it shows, then the news line (its clock runs only while it is
// the one shown and not waiting under a player) and its queue.
func (g *Game) tickMsgBar(dt float64) {
	g.updateMsgBar(dt)
	g.tickNews(dt, g.bar.kind == barMsg && !g.barPaused())
}

// tickNews: the clock of the news line (only while it is shown: with two or more waiting it lasts barMsgBusy at most),
// then the next one of the queue (sayPromote).
func (g *Game) tickNews(dt float64, shown bool) {
	if shown && len(g.msgs) > 0 {
		if len(sayState.queue) >= 2 && g.msgs[0].t > barMsgBusy {
			g.msgs[0].t = barMsgBusy // more news waiting: this one is shorter
		}
		g.msgs[0].t -= dt
		if g.msgs[0].t <= 0 && !g.centreRead() { // every page of it gets its seconds
			g.msgs[0].t = 0.001
		}
	}
	for len(g.msgs) > 0 && g.msgs[0].t <= 0 {
		g.msgs = g.msgs[1:]
	}
	g.sayPromote()
}

// msgBarDemoStep: the -msgbar flag (captures). Every mode first walks the players to the middle of the screen
// (most parties start right over the road, under the bar, and a capture has nobody at the keys).
func (g *Game) msgBarDemoStep() {
	d := *msgBarDemo
	if d == 0 || g.mode != ModePlay || g.time < 0.3 {
		return
	}
	at := func(pl *Player, sx, sy float64) {
		p := Vec{(sx - g.camI.X) / wk, (sy - g.camI.Y) / wk}
		if g.lvl != nil {
			p = g.lvl.NearestFree(p)
		}
		pl.pos = p
	}
	switch d {
	case 1, 2, 3, 4, 5:
		*msgBarDemo = d + 10
		for i, pl := range g.players() {
			at(pl, screenW/2+float64(i)*30, screenH/2)
		}
		if d <= 2 {
			g.say("¡Alguien ha cogido un arma del suelo!")
			g.say("Suenan las sirenas: viene la policía")
			g.say("¡Alguien ha llamado a la policía!")
		}
		if d == 5 { // a trophy: it drops from the top (trophies.go)
			g.lh.closed = true
			g.toasts = append(g.toasts, trophyToast{name: "Séptima vida", reward: "Gorro de gato"})
		}
		if d == 3 {
			g.lh.closed = true
			g.toasts = append(g.toasts, trophyToast{medal: medalGold, lvl: g.lvl})
		}
	case 12:
		if g.bar.kind == barMsg && !g.bar.hidden { // walk player 1 under the bar: it is not drawn while he is there
			x, y, w, h := g.barRect(g.barItemNow())
			at(g.p, x+w/2, y+h-4)
		}
	}
}

// barCovered: a window of the party is open over it (pause, help, trophies): the bar waits under it, not drawn.
func (g *Game) barCovered() bool { return g.pause.open || g.helpOv || g.trophyOv }

// drawMsgBar: the bar (drawHUD, ModePlay): the hint plate, a card or a news line, one at a time.
func (g *Game) drawMsgBar(dst *ebiten.Image) {
	if g.centreOn() { // the message is in the box of the band (hudcentre.go)
		return
	}
	g.bar.drawn = false
	g.lh.drawn = false
	it := g.barItemNow()
	if it.kind == barNone || g.bar.hidden || g.barCovered() {
		return
	}
	x, y, w, h := g.barRect(it)
	if g.barPlayerNear(x, y, w, h, barHideIn) { // checked again with this frame's positions: never over a player
		return
	}
	g.panel(dst, x, y, w, h)
	fillRect(dst, x, y, w, 1, it.accent)
	for i, l := range it.lines {
		g.drawTextC(dst, l.s, screenW/2, y+barPadY+float64(i)*barLineH, l.c, 1)
	}
	g.bar.drawn, g.bar.rect = true, [4]float64{x, y, w, h}
	if it.kind == barHint {
		g.lh.drawn, g.lh.rect = true, g.bar.rect
	}
}
