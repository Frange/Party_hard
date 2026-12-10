package game

import (
	"fmt"
	"math"
	"testing"
)

// ovCheck: no label of the frame touches another one, a tag, a cry, an alert, a bar, nor leaves the margin of the screen;
// and with two players the tags of J1 and J2 do not sit on each other.
func ovCheck(t *testing.T, g *Game, ctx string) []ovLabel {
	t.Helper()
	ls := g.overLabels()
	fixed := append(g.ovFixed(), g.ovAmbulanceBoxes()...)
	for i, l := range ls {
		b := l.box
		if b.X < ovMargin-0.5 || b.Y < ovMargin-0.5 || b.X+b.W > screenW-ovMargin+0.5 || b.Y+b.H > screenH-ovMargin+0.5 {
			t.Fatalf("%s: %q leaves the screen: %+v", ctx, l.txt, b)
		}
		for _, f := range fixed {
			if b.Hits(f) {
				t.Fatalf("%s: %q %+v on a tag or bar %+v", ctx, l.txt, b, f)
			}
		}
		for _, o := range ls[:i] {
			if b.Hits(o.box) {
				t.Fatalf("%s: %q %+v on %q %+v", ctx, l.txt, b, o.txt, o.box)
			}
		}
	}
	if g.is2P() && !g.p.dead && !g.p2.dead {
		for _, a := range g.tagStack(g.p, g.tagLift(g.p)) {
			for _, b := range g.tagStack(g.p2, g.tagLift(g.p2)) {
				if a.Hits(b) {
					t.Fatalf("%s: the marks of J1 %+v and J2 %+v overlap", ctx, a, b)
				}
			}
		}
	}
	return ls
}

// every combination: two players riding (sign), with a use prompt, a poison offer, a board on the floor, the stamina
// bars, a cry and an alert, near each other and against every edge.
func TestFix211OverheadNeverOverlaps(t *testing.T) {
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		g := skLoad(t, two)
		g.face = auditGame(t).face
		var use *Prop
		for _, pr := range g.lvl.Props {
			if pr.K.Item == "poison" || pr.K.Hide {
				use = pr
				break
			}
		}
		if use == nil {
			t.Fatal("no prop to use")
		}
		cam := g.camI
		t.Cleanup(func() { // the game of the tests is shared: leave the camera and the players as they were
			g.camI = cam
			for _, p := range g.players() {
				p.stamShowT, p.msgT, p.msg = 0, 0, ""
			}
		})
		seen := map[ovKind]bool{}
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			for _, riding := range []int{0, 1, 2, 3} { // who is on a board
				for mask := 0; mask < 8; mask++ { // bars, cry, a second board
					for _, d := range [][2]float64{{0, 0}, {14, 0}, {0, 14}, {-40, 8}, {120, -20}} {
						for ei, edge := range [][2]float64{{480, 300}, {4, 300}, {956, 300}, {480, 6}, {480, 536}, {10, 20}} {
							g.skate = skStolenState{}
							g.skateUpdate(1.0 / 60)
							g.camI = cam
							at := Vec{use.Foot.X + use.Foot.W/2, use.Foot.Y + use.Foot.H + 6}
							ps := g.players()
							for i, p := range ps {
								p.pos = Vec{at.X + float64(i)*d[0], at.Y + float64(i)*d[1]}
								p.dead, p.knockT, p.hidden, p.carrying = false, 0, false, nil
								p.stamShowT, p.msgT, p.msg = 0, 0, ""
								if mask&1 != 0 {
									p.stamShowT = sprintBarShow
								}
								if mask&2 != 0 {
									p.msgT, p.msg = 1, "¡AUCH!"
								}
								if riding&(1<<i) != 0 {
									g.skateMount(p, 1, hx(0x3a8ae0))
									g.skateRider(p).hintT = skateHintT
								}
							}
							if mask&4 != 0 {
								g.skate.items = append(g.skate.items, &skItem{kind: 1, pos: Vec{at.X + 8, at.Y + 2}, ttl: 30, col: hx(0x3a8ae0)})
							}
							// the camera brings the first player to the point of the screen asked for
							g.camI.X += edge[0] - g.wx(g.p.pos.X)
							g.camI.Y += edge[1] - g.wy(g.p.pos.Y)
							for _, l := range ovCheck(t, g, fmt.Sprintf("%s 2p=%v riding=%d mask=%d d=%v edge=%d", lang, two, riding, mask, d, ei)) {
								seen[l.key.kind] = true
							}
						}
					}
				}
			}
		}
		for _, k := range []ovKind{ovUse, ovBoard, ovSkate} {
			if !seen[k] {
				t.Errorf("2p=%v: kind %d never showed", two, k)
			}
		}
	}
}

// ovPlace keeps a free box where it is and moves a taken one off everything.
func TestFix211OverPlace(t *testing.T) {
	r := Rect{400, 200, 100, 12}
	if x, y := ovPlace(r, nil, nil, ovGap); x != 400 || y != 200 {
		t.Fatalf("a free box moved to %v,%v", x, y)
	}
	taken := []Rect{r, {400, 186, 100, 12}, {400, 214, 100, 12}}
	x, y := ovPlace(r, nil, taken, ovGap)
	for _, o := range taken {
		if (Rect{x, y, r.W, r.H}).Hits(o) {
			t.Fatalf("%v,%v still on %+v", x, y, o)
		}
	}
}

// H2: with the keys on COMPRAR TODO no row of the shop has the cursor.
func TestFix211ShopNoRowCursorOnBuyAll(t *testing.T) {
	g := &Game{shopBuyFocus: true}
	for i := 0; i < shopRows; i++ {
		if g.shopRowCursor(i) {
			t.Errorf("row %d has the cursor with the focus on COMPRAR TODO", i)
		}
	}
	g.shopBuyFocus, g.shopSel = false, 2
	if !g.shopRowCursor(2) || g.shopRowCursor(0) {
		t.Error("the selected row lost its cursor")
	}
}

// H3: the switch of the notices keeps 16 px from the panel of the credits and from the screen.
func TestFix211CreditsSwitchMargins(t *testing.T) {
	if gap := updTogY - (credBoxY + credBoxH); gap < 16 {
		t.Errorf("panel to switch: %v px", gap)
	}
	if gap := screenH - (updTogY + updTogH); gap < 16 {
		t.Errorf("switch to the bottom: %v px", gap)
	}
	if updTogX < 16 || updTogX+updTogW > screenW-16 {
		t.Error("the switch leaves the side margins")
	}
}

// Q211: with the player still, the sign of a board only floats: it does not jump from one place to another.
func TestUI212BoardSignDoesNotJump(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := skLoad(t, two)
		g.face = auditGame(t).face
		p := g.p
		p.stamShowT, p.msgT, p.msg = 0, 0, ""
		g.skate.items = []*skItem{{kind: 1, pos: Vec{p.pos.X + 6, p.pos.Y + 2}, ttl: 30, col: hx(0x3a8ae0)}}
		t0 := g.time
		t.Cleanup(func() { g.time = t0 })
		var first ovLabel
		n := 0
		for k := 0; k < 200; k++ {
			g.time = t0 + float64(k)/60
			l, ok := g.overPos(ovBoard, nil, g.skate.items[0])
			if !ok {
				t.Fatal("no sign")
			}
			if n == 0 {
				first = l
			}
			n++
			if l.x != first.x || math.Abs(l.y-first.y) > 2*ovBobAmp {
				t.Fatalf("2p=%v: the sign jumps: %v,%v -> %v,%v", two, first.x, first.y, l.x, l.y)
			}
		}
	}
}

// Q211: -skatedemo 11 (the grind) puts a whole bench in the level.
func TestUI212SkateDemoBenchHasKind(t *testing.T) {
	g := skLoad(t, false)
	n := len(g.lvl.Props)
	t.Cleanup(func() { g.lvl.Props = g.lvl.Props[:n] })
	skateDemo = 11
	g.skateMount(g.p, 1, hx(0x3a8ae0))
	t0 := g.time
	t.Cleanup(func() { g.time = t0 })
	g.skateDemoStep(1.0 / 60)
	g.time += 0.3
	g.skateDemoStep(1.0 / 60)
	if len(g.lvl.Props) != n+1 || g.lvl.Props[n].K == nil {
		t.Fatalf("bench: %d props", len(g.lvl.Props)-n)
	}
}
