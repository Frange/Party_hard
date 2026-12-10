package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// haloDraw: one drawPlayerHalos and what it marked.
func haloDraw(g *Game) []haloMark {
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	g.drawPlayerHalos(img)
	return append([]haloMark(nil), haloMarks...)
}

// v1.9.207: in a night party and in a blackout every living, visible player has his halo (J1 blue, J2 red) at his
// feet on screen; a day or dusk party has none, nor a hidden, dead or arrested player, nor the menus. It is fixed: the
// same at any moment of the party. One and two players.
func TestPlayerHaloOnlyInTheDark(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := hudPlay(t, two)
		prevTod, prevBlk, prevMode, prevTime := g.tod, g.blk, g.mode, g.time
		t.Cleanup(func() {
			g.tod, g.blk, g.mode, g.time = prevTod, prevBlk, prevMode, prevTime
			for _, p := range g.players() {
				p.hidden, p.dead, p.jail.held = false, false, false
			}
		})
		g.blk = blackoutState{}
		n := len(g.players())
		for _, c := range []struct {
			name string
			kind todKind
			blk  bool
			want int
		}{
			{"day", todDay, false, 0},
			{"dusk", todDusk, false, 0},
			{"night", todNight, false, n},
			{"day with a blackout", todDay, true, n},
			{"dusk with a blackout", todDusk, true, n},
		} {
			g.tod = todState{lvl: g.lvl, kind: c.kind, native: c.kind}
			g.blk = blackoutState{}
			if c.blk {
				g.blk = blackoutState{dur: 20, t: 10, started: true}
			}
			marks := haloDraw(g)
			if len(marks) != c.want {
				t.Errorf("two=%v %s: %d halos, want %d (k=%.2f)", two, c.name, len(marks), c.want, g.playerHaloK())
				continue
			}
			for i, m := range marks {
				p := g.players()[i]
				if m.player != i || m.col != playerColor(i) {
					t.Errorf("two=%v %s: halo %d is of player %d with colour %v, want %v", two, c.name, i, m.player, m.col, playerColor(i))
				}
				if m.x != float64(int(m.x)) || m.y != float64(int(m.y)) || abs64(m.x-g.wx(p.pos.X)) > 1 || abs64(m.y-g.wy(p.pos.Y)) > 1 {
					t.Errorf("two=%v %s: halo %d at %.1f,%.1f, the feet of the player are at %.1f,%.1f", two, c.name, i, m.x, m.y, g.wx(p.pos.X), g.wy(p.pos.Y))
				}
				if m.k <= 0 || m.k > 1 {
					t.Errorf("two=%v %s: strength %.2f", two, c.name, m.k)
				}
			}
			if two && c.want == 2 && marks[0].col == marks[1].col {
				t.Errorf("%s: both players have the same halo colour", c.name)
			}
		}
		// fixed: the same marks at another moment (no pulse)
		g.tod = todState{lvl: g.lvl, kind: todNight, native: todNight}
		g.blk = blackoutState{}
		a := haloDraw(g)
		g.time += 0.37
		b := haloDraw(g)
		if len(a) != len(b) || len(a) == 0 || a[0] != b[0] {
			t.Errorf("two=%v: the halo changes with the clock: %+v then %+v", two, a, b)
		}
		// a blackout fades it in
		g.tod = todState{lvl: g.lvl, kind: todDay, native: todDay}
		g.blk = blackoutState{dur: 20, t: 20 - blackoutFadeIn/4, started: true}
		if m := haloDraw(g); len(m) != n || m[0].k <= 0 || m[0].k >= 1 {
			t.Errorf("two=%v: a blackout just starting: halos %+v, want a strength between 0 and 1", two, m)
		}
		// who has none
		g.tod = todState{lvl: g.lvl, kind: todNight, native: todNight}
		g.blk = blackoutState{}
		p := g.players()[0]
		for _, c := range []struct {
			name string
			set  func(on bool)
		}{
			{"hidden", func(on bool) { p.hidden = on }},
			{"dead", func(on bool) { p.dead = on }},
			{"arrested", func(on bool) { p.jail.held = on }},
		} {
			c.set(true)
			if m := haloDraw(g); len(m) != n-1 {
				t.Errorf("two=%v player %s: %d halos, want %d", two, c.name, len(m), n-1)
			}
			c.set(false)
		}
		g.mode = ModeMenu
		if m := haloDraw(g); len(m) != 0 {
			t.Errorf("two=%v: %d halos in the menu", two, len(m))
		}
		g.mode = ModePlay
	}
}

// The halo is small: about the size of the player, so it lights him and not the people around.
func TestPlayerHaloIsSmallAndSoft(t *testing.T) {
	if haloHalfW > 26 || haloHalfH > 36 {
		t.Errorf("the glow is %vx%v px: bigger than a player (about 20x40)", 2*haloHalfW, 2*haloHalfH)
	}
	if haloGlow > 0.4 || haloGlow < 0.15 {
		t.Errorf("glow strength %.2f: it must be seen but never be a spotlight", haloGlow)
	}
	if haloRingW > 16 || haloRingH > 7 {
		t.Errorf("the ring %vx%v is wider than the feet of a player need", 2*haloRingW, 2*haloRingH)
	}
}
