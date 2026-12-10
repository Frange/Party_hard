package game

import (
	"fmt"
	"math"
	"sort"
)

// The words that float over the heads (v1.9.211, Q210 H1): the "[E] ..." prompts, the "E: coger" of a board and the signs
// of the skateboards are all placed here, in one pass, so that none of them sits on another one, on the J1/J2 tags (with
// their cry and their "!") or on the stamina bars. Every draw site asks overPos for the place of its own.

type ovKind int

// in order of priority: the first ones keep their place, the later ones move.
const (
	ovUse ovKind = iota
	ovPoison
	ovVendor
	ovFlash
	ovBall
	ovVIPHelp
	ovVIPDance
	ovBoard
	ovSkate
)

type ovKey struct {
	kind ovKind
	pl   *Player
	ref  any
}

// ovLabel: one label of this frame. box is what it covers on screen; (x, y) is what its draw site uses: the centre and
// the top of a text, or the top left corner of a skate sign.
type ovLabel struct {
	key  ovKey
	txt  string
	x, y float64
	box  Rect
	bob  float64 // the float of a sign: added after it has found its place, so that it never changes it
}

// ovBobAmp: how far the sign of a board floats up and down.
const ovBobAmp = 2.0

const (
	ovMargin    = 16.0 // to the edges of the screen
	ovGap       = 2.0  // between two labels
	ovFixedGap  = 1.0  // to a tag or a bar
	ovTextTop   = 1.0  // a text drawn at y covers y+1 .. y+13
	ovTextH     = 12.0
	ovSquare2P  = 7.0 // the square in the player's colour, left of a text (two players)
	ovAlertH    = 16.0
	ovDeadTagUp = 20.0
)

// playerTagY: the y of the J1/J2 tag of p.
func (g *Game) playerTagY(p *Player) float64 {
	if p.dead || p.knockT > 0 {
		return math.Round(g.wy(p.pos.Y)) - ovDeadTagUp
	}
	return math.Round(g.wy(p.pos.Y)) - 40*g.charScOr1() - 6 - g.tagLift(p)
}

// tagStack: what stands over the head of p when his marks are lifted by lift: the tag, its cry and the alert.
func (g *Game) tagStack(p *Player, lift float64) []Rect {
	cx := math.Round(g.wx(p.pos.X))
	y := math.Round(g.wy(p.pos.Y)) - 40*g.charScOr1() - 6 - lift
	if p.dead || p.knockT > 0 {
		y = math.Round(g.wy(p.pos.Y)) - ovDeadTagUp
	}
	var out []Rect
	text := func(s string, ty float64) {
		w := g.textW(s, 1)
		out = append(out, Rect{math.Round(cx - w/2), ty + ovTextTop, w, ovTextH})
	}
	top := y
	if g.is2P() {
		text(g.playerName(p), y)
		top -= 12
		if p.msgT > 0 && p.msg != "" {
			text(p.msg, y-11)
			top -= 11
		}
	}
	if g.playerAlert(p) {
		out = append(out, Rect{cx - 8, top - ovAlertH + 1, 20, ovAlertH})
	}
	return out
}

func (g *Game) sprintBarBox(p *Player) (Rect, bool) {
	x, y, _, ok := g.sprintBarRect(p)
	return Rect{x, y, sprintBarW, sprintBarH}, ok
}

// tagLift: how much the marks over the head of p go up: over his stamina bar and, with two players, so that the marks of
// J2 never sit on those of J1 (nor on his bar), nor those of J1 on the bar of J2.
func (g *Game) tagLift(p *Player) float64 {
	lift := g.sprintLift(p)
	if !g.is2P() || p.dead || p.knockT > 0 || p.hidden {
		return lift
	}
	o := g.first()
	if p == o {
		o = g.p2
	}
	if o == nil || o.hidden {
		return lift
	}
	var avoid []Rect
	if r, ok := g.sprintBarBox(o); ok {
		avoid = append(avoid, r)
	}
	if p == g.p2 {
		avoid = append(avoid, g.tagStack(o, g.tagLift(o))...)
	}
	for k := 0; k < 8; k++ {
		moved := false
		for _, a := range g.tagStack(p, lift) {
			for _, b := range avoid {
				if a.Hits(b) {
					lift += math.Ceil(a.Y+a.H-b.Y) + ovFixedGap
					moved = true
					break
				}
			}
			if moved {
				break
			}
		}
		if !moved {
			break
		}
	}
	return lift
}

// ovFixed: what the labels must keep off and never moves.
func (g *Game) ovFixed() []Rect {
	var out []Rect
	if g.bandOn() {
		out = append(out, Rect{0, 0, screenW, bandH}) // topband.go
	}
	for _, p := range g.players() {
		if p == nil || p.hidden {
			continue
		}
		if r, ok := g.sprintBarBox(p); ok {
			out = append(out, r)
		}
		out = append(out, g.tagStack(p, g.tagLift(p))...)
	}
	return out
}

func (g *Game) ovText(key ovKey, txt string, x, y float64) ovLabel {
	w := g.textW(txt, 1)
	l := x - w/2
	r := x + w/2
	if g.is2P() {
		l -= ovSquare2P
	}
	return ovLabel{key: key, txt: txt, x: x, y: y, box: Rect{l, y + ovTextTop, r - l, ovTextH}}
}

// ovSign: a skate sign standing on (cx, y); its box includes the 1 px frame.
func (g *Game) ovSign(key ovKey, txt string, cx, y float64) ovLabel {
	x, y, w, h := g.skateBubbleRect(screenW, txt, cx, y)
	return ovLabel{key: key, txt: txt, x: x, y: y, box: Rect{x - 1, y - 1, w + 2, h + 2}}
}

// ovWanted: every label of this frame where it would like to be, by priority.
func (g *Game) ovWanted() []ovLabel {
	if g.mode != ModePlay || g.lvl == nil {
		return nil
	}
	var out []ovLabel
	text := func(k ovKind, pl *Player, ref any, txt string, x, y float64) {
		out = append(out, g.ovText(ovKey{k, pl, ref}, txt, x, y))
	}
	var vs *vendorState
	if a := g.partyRunning("vendor"); a != nil {
		if s, ok := a.D.(*vendorState); ok && s.mem.gu != nil {
			vs = s
		}
	}
	var fl *flashGuard
	if a := g.partyRunning("flashlight"); a != nil {
		fl, _ = a.D.(*flashGuard)
	}
	run := g.vaActive()
	vendorRow, flashRow, ballRow := 0, 0, 0.0
	for _, pl := range g.players() {
		if pl == nil || g.pause.open {
			continue
		}
		pl := pl
		hint := actionHintFor(actInteract, pl.idx)
		if !pl.dead && !pl.hidden {
			g.withPlayer(pl, func() {
				if pr := g.useTextProp(); pr != nil {
					lab, _ := g.useLabel(pr)
					if !(distRect(pl.pos, pr.Foot) < revPromptNear && lab == "Llamar a la ambulancia") {
						txt := "[" + hint + "] " + lab
						mx, my := g.useMarkXY(pr)
						x, y := g.usePromptXY(txt, mx, my)
						text(ovUse, pl, nil, txt, x, y)
					}
				}
				if gu := g.poisonTarget(); gu != nil {
					mx, my := g.poisonMarkXY(gu)
					txt := "[" + hint + "] Ofrecer copa envenenada"
					text(ovPoison, pl, nil, txt, clampUseTextX(mx, g.textW(txt, 1)+map2P(g.is2P())), my-16)
				}
			})
		}
		if vs != nil && vs.canSell(g, pl) {
			txt, x, y, _ := g.vendorPromptAt(vs, pl, vendorRow)
			text(ovVendor, pl, nil, txt, x, y)
			vendorRow++
		}
		if fl != nil && g.flashBehind(fl, pl) {
			txt := "[" + hint + "] " + flashPrompt
			w := g.textW(txt, 1)
			x := clampUseTextX(math.Round(g.wx(fl.gd.pos.X)), w+map2P(g.is2P()))
			y := math.Round(g.wy(fl.gd.pos.Y)) - math.Round(58*g.lifeScale()) - float64(flashRow*14)
			if g.is2P() {
				y = g.clearOfTags(x, y, w+10)
			}
			text(ovFlash, pl, nil, txt, x, y)
			flashRow++
		}
		if run != nil && run.ball.wait && g.objBallCanPush(run, pl) {
			txt := "[" + actionHintFor(actInteract, g.playerIndex(pl)) + "] " + tr("Empujar la bola")
			text(ovBall, pl, nil, txt, clampUseTextX(g.wx(run.ball.x), g.textW(txt, 1)+map2P(g.is2P())), math.Round(g.wy(run.ball.y)+run.ball.r+8)+ballRow)
			ballRow += 14
		}
		if g.lvl.vip != nil && !pl.dead && !pl.hidden {
			for _, gd := range g.guards {
				if gd.vip == vipBoss && !gd.dead && !gd.vipUsed && dist(pl.pos, gd.pos) < 30 {
					if d := vipByID(gd.vipID); d != nil && d.behaviour == vbTip {
						txt := "[" + actionHintFor(actInteract, pl.idx) + "] Ayudar al VIP"
						text(ovVIPHelp, pl, gd, txt, clampUseTextX(math.Round(g.wx(gd.pos.X)), g.textW(txt, 1)+map2P(g.is2P())), math.Round(g.wy(gd.pos.Y))-58)
					}
				}
			}
			g.vipDanceHints(pl, func(gd *Guard, s string, x, y float64) {
				text(ovVIPDance, pl, gd, s, clampUseTextX(x, g.textW(s, 1)+map2P(g.is2P())), y)
			})
		}
	}
	out = g.smgSigns(out) // a dropped machine gun (machinegun.go)
	for _, it := range g.skate.items {
		for _, pl := range g.players() {
			if !g.skateOn(pl) && !pl.dead && dist(pl.pos, it.pos) < 46 && g.skateNearest(pl) == it {
				cx, cy := g.wx(it.pos.X), g.wy(it.pos.Y)
				l := g.ovSign(ovKey{ovBoard, nil, it}, fmt.Sprintf(tr("%s: coger"), actionHintFor(actInteract, g.playerIndex(pl))), cx, cy-36)
				l.bob = math.Round(math.Sin(g.time*4) * ovBobAmp)
				out = append(out, l)
				break
			}
		}
	}
	for _, pl := range g.players() {
		if pl == nil || pl.dead || pl.knockT > 0 || pl.hidden || g.coopHidden(pl) {
			continue
		}
		r := g.skateRider(pl)
		if r == nil {
			continue
		}
		if txt, _, cx, y, ok := g.skateMsg(pl, pl.pos, g.skateYoff(r)); ok {
			out = append(out, g.ovSign(ovKey{ovSkate, pl, nil}, txt, cx, y))
		}
	}
	return out
}

// ovAmbulanceBoxes: the box of "call the ambulance" over a phone has its own place (revive.go): the labels keep off it.
func (g *Game) ovAmbulanceBoxes() []Rect {
	var out []Rect
	if g.mode != ModePlay || g.lvl == nil || g.pause.open {
		return nil
	}
	for _, pl := range g.players() {
		if pl == nil || pl.dead || pl.hidden {
			continue
		}
		pl := pl
		g.withPlayer(pl, func() {
			for _, pr := range g.lvl.Props {
				if lab, _ := g.useLabel(pr); lab == "Llamar a la ambulancia" && distRect(pl.pos, pr.Foot) < revPromptNear {
					x, y, w, h, _, _ := g.revPhoneBox(pr, "["+actionHintFor(actInteract, pl.idx)+"] "+lab, 8, pl)
					out = append(out, Rect{x, y, w, h})
				}
			}
		})
	}
	return out
}

// overLabels: every label of this frame in its final place.
func (g *Game) overLabels() []ovLabel {
	want := g.ovWanted()
	if len(want) == 0 {
		return nil
	}
	sort.SliceStable(want, func(i, j int) bool { return want[i].key.kind < want[j].key.kind })
	fixed := append(g.ovFixed(), g.ovAmbulanceBoxes()...)
	var placed []Rect
	for i := range want {
		l := &want[i]
		gap := ovGap
		if l.key.kind == ovSkate {
			gap = skateBubbleGap - 2 // the frames are in the boxes
		}
		room := l.box
		if l.key.kind == ovBoard { // the whole travel of the float is its room
			room.Y, room.H = room.Y-ovBobAmp, room.H+2*ovBobAmp
		}
		nx, ny := ovPlace(room, fixed, placed, gap)
		placed = append(placed, Rect{nx, ny, room.W, room.H})
		ny += l.box.Y - room.Y + l.bob
		l.x, l.y = l.x+nx-l.box.X, l.y+ny-l.box.Y
		l.box.X, l.box.Y = nx, ny
	}
	return want
}

// ovPlace: the free place (top left) nearest to r, inside the screen: against the edges of what is in the way.
func ovPlace(r Rect, fixed, placed []Rect, gap float64) (float64, float64) {
	cx := func(x float64) float64 { return math.Max(ovMargin, math.Min(screenW-ovMargin-r.W, x)) }
	cy := func(y float64) float64 { return math.Max(ovMargin, math.Min(screenH-ovMargin-r.H, y)) }
	free := func(x, y float64) bool {
		for k, set := range [2][]Rect{fixed, placed} {
			m := ovFixedGap
			if k == 1 {
				m = gap
			}
			for _, o := range set {
				if x < o.X+o.W+m && o.X < x+r.W+m && y < o.Y+o.H+m && o.Y < y+r.H+m {
					return false
				}
			}
		}
		return true
	}
	x0, y0 := cx(r.X), cy(r.Y)
	if free(x0, y0) {
		return x0, y0
	}
	xs, ys := []float64{x0}, []float64{y0}
	for k, set := range [2][]Rect{fixed, placed} {
		m := ovFixedGap
		if k == 1 {
			m = gap
		}
		for _, o := range set {
			xs = append(xs, cx(math.Floor(o.X-m-r.W)), cx(math.Ceil(o.X+o.W+m)))
			ys = append(ys, cy(math.Floor(o.Y-m-r.H)), cy(math.Ceil(o.Y+o.H+m)))
		}
	}
	bx, by, best := x0, y0, math.Inf(1)
	for _, y := range ys {
		dy := y0 - y // up is a little cheaper than down: a label belongs over a head
		if dy < 0 {
			dy *= -1.2
		}
		for _, x := range xs {
			if c := dy + 1.5*math.Abs(x-x0); c < best && free(x, y) {
				bx, by, best = x, y, c
			}
		}
	}
	return bx, by
}

// overPos: where the label of this key goes this frame.
func (g *Game) overPos(kind ovKind, pl *Player, ref any) (ovLabel, bool) {
	k := ovKey{kind, pl, ref}
	for _, l := range g.overLabels() {
		if l.key == k {
			return l, true
		}
	}
	return ovLabel{}, false
}
