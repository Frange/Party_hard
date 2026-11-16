package main

import (
	"fmt"
	"testing"
)

// v1.5.0: the stamina bar is over the head of each player, not in the HUD column. Hidden at the start, on while he
// runs or recovers, 1.5 s more once full, then gone; centred over the sprite, on screen, clear of the HUD block, and
// the J1/J2 tag and the alert go up over it.
func TestSprintBarOverThePlayer(t *testing.T) {
	for _, two := range []bool{false, true} {
		t.Run(fmt.Sprintf("2P=%v", two), func(t *testing.T) {
			g := hudPlay(t, two)
			ps := g.players()
			if len(ps) != map[bool]int{false: 1, true: 2}[two] {
				t.Fatalf("%d players", len(ps))
			}
			for i, p := range ps { // in the middle of the screen, apart
				p.pos = screenToWorld(g, 380+float64(i)*160, 330)
				p.dead, p.knockT, p.hidden = false, 0, false
				p.stamina, p.stamShowT = g.perkStamina, 0
				if _, _, _, ok := g.sprintBarRect(p); ok {
					t.Fatal("the bar shows at the start of a party")
				}
				if g.sprintLift(p) != 0 {
					t.Fatal("the tag goes up with no bar")
				}
			}
			for _, p := range ps { // he runs: the stamina goes down, the bar shows
				p.stamina = g.perkStamina * 0.4
				p.sprintTick(1.0/60, g.perkStamina)
			}
			hr, hok := g.hudBlockRect()
			var rects []Rect
			for _, p := range ps {
				x, y, over, ok := g.sprintBarRect(p)
				if !ok || !over {
					t.Fatalf("P%d running: bar ok=%v over=%v", p.idx+1, ok, over)
				}
				r := Rect{x, y, sprintBarW, sprintBarH}
				cx, foot := g.wx(p.pos.X), g.wy(p.pos.Y)
				if r.X+r.W/2 != cx {
					t.Errorf("P%d: bar centre %.0f, player %.0f", p.idx+1, r.X+r.W/2, cx)
				}
				head := foot - 34*g.charScOr1() // the top of the sprite
				if r.Y+r.H > head-1 || r.Y+r.H < head-6 {
					t.Errorf("P%d: bar at y %.0f..%.0f, head at %.0f: not just over it", p.idx+1, r.Y, r.Y+r.H, head)
				}
				if r.X < 0 || r.Y < 0 || r.X+r.W > screenW || r.Y+r.H > screenH {
					t.Errorf("P%d: bar %v off the screen", p.idx+1, r)
				}
				if hok && rectsHit(r.X, r.Y, r.W, r.H, hr.X, hr.Y, hr.W, hr.H) {
					t.Errorf("P%d: bar %v over the HUD %v", p.idx+1, r, hr)
				}
				if x != float64(int(x)) || y != float64(int(y)) {
					t.Errorf("P%d: bar not on whole pixels (%v,%v)", p.idx+1, x, y)
				}
				if two { // the J1/J2 tag (glyphs from y+2 to y+12 with the outline) sits over the bar, not on it
					tagY := foot - 40*g.charSc - 6 - g.sprintLift(p)
					if tagY+13 > r.Y {
						t.Errorf("P%d: the tag (y %.0f) touches the bar (y %.0f)", p.idx+1, tagY, r.Y)
					}
				}
				rects = append(rects, r)
			}
			if two && rectsHit(rects[0].X, rects[0].Y, rects[0].W, rects[0].H, rects[1].X, rects[1].Y, rects[1].W, rects[1].H) {
				t.Error("the two bars overlap")
			}
			// the colour steps
			if sprintBarColor(0.9) == sprintBarColor(0.45) || sprintBarColor(0.45) == sprintBarColor(0.1) {
				t.Error("the fill does not go green -> yellow -> red")
			}
			// full again: 1.5 s more, then gone; dead, knocked down or hidden: never
			p := ps[0]
			p.stamina = g.perkStamina
			for i := 0; i < 60; i++ {
				p.sprintTick(1.0/60, g.perkStamina)
			}
			if _, _, _, ok := g.sprintBarRect(p); !ok {
				t.Error("the bar went away less than 1.5 s after filling up")
			}
			for i := 0; i < 40; i++ {
				p.sprintTick(1.0/60, g.perkStamina)
			}
			if _, _, _, ok := g.sprintBarRect(p); ok {
				t.Error("the bar is still there 1.66 s after filling up")
			}
			p.stamina = 1
			p.sprintTick(1.0/60, g.perkStamina)
			p.dead = true
			if _, _, _, ok := g.sprintBarRect(p); ok {
				t.Error("a dead player has a bar")
			}
			p.dead = false
			// stuck to the top of the screen: under his feet, still on screen, nothing pushed up
			p.pos = screenToWorld(g, 480, 20)
			x, y, over, ok := g.sprintBarRect(p)
			if !ok || over || y < g.wy(p.pos.Y) || y+sprintBarH > screenH || x < 0 {
				t.Errorf("at the top: bar at %.0f,%.0f over=%v ok=%v (feet %.0f)", x, y, over, ok, g.wy(p.pos.Y))
			}
			if g.sprintLift(p) != 0 {
				t.Error("under the feet the tag must not move")
			}
			// the HUD draws no stamina bar any more: the side column is the same with or without stamina
			o1, r1, j1 := g.hudSide()
			for _, q := range ps {
				q.stamina = 0.5
			}
			if o2, r2, j2 := g.hudSide(); o1 != o2 || r1 != r2 || j1 != j2 {
				t.Error("the stamina still takes room in the HUD column")
			}
			for _, q := range ps {
				q.stamina, q.stamShowT = g.perkStamina, 0
			}
		})
	}
}

// the walking update keeps the timer: running empties the stamina and turns the bar on
func TestSprintBarFollowsTheUpdate(t *testing.T) {
	var p Player
	p.stamina = 6
	p.sprintTick(0.1, 6)
	if p.stamShowT != 0 {
		t.Fatal("full stamina at the start: no bar")
	}
	p.stamina = 5
	p.sprintTick(0.1, 6)
	if p.stamShowT != sprintBarShow {
		t.Fatalf("recovering: timer %v", p.stamShowT)
	}
}
