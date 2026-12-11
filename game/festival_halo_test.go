package game

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// 1.9.213: each of the five festival characters has his halo (gold aureole, rainbow beads, twinkles at the sides),
// again over the darkness at night, and dim when no player can get another gift.
func TestFestivalNPCHalo(t *testing.T) {
	for _, two := range []bool{false, true} {
		for _, d := range festDefs {
			g := festLoad(t, 0, two, d.id)
			f := g.festNow()
			if f == nil || f.npc == nil {
				t.Fatalf("%s: no NPC", d.id)
			}
			img := ebiten.NewImage(screenW, screenH)
			prevTod, prevBlk := g.tod, g.blk
			draw := func(over bool) festHaloMark {
				festHaloLast = festHaloMark{}
				if over {
					g.drawFestHaloDark(img)
				} else {
					g.festDrawNPC(img, f)
				}
				return festHaloLast
			}
			m := draw(false)
			if m.dim || m.beads == 0 || len(m.sparks) != festHaloSparks || math.Abs(m.x-g.wx(f.npc.pos.X)) > 1 || math.Abs(m.y-g.wy(f.npc.pos.Y)) > 1 {
				t.Errorf("%s two=%v: halo %+v", d.id, two, m)
			}
			sc := math.Max(1, g.charSc)
			for step := 0; step < 200; step++ { // never over the body, never up to the name tag
				f.t = float64(step) * 0.07
				for _, s := range draw(false).sparks {
					if math.Abs(s.X)-4 < 9*sc || -s.Y+4 > charBase*sc+4 {
						t.Fatalf("%s: twinkle at %v covers the body or the tag", d.id, s)
					}
				}
			}
			g.blk = blackoutState{}
			g.tod = todState{lvl: g.lvl, kind: todDay, native: todDay}
			if m := draw(true); m.over {
				t.Errorf("%s: a dark pass in daylight", d.id)
			}
			g.tod = todState{lvl: g.lvl, kind: todNight, native: todNight}
			if m := draw(true); !m.over || m.dim {
				t.Errorf("%s: no halo over the night: %+v", d.id, m)
			}
			g.tod, g.blk = prevTod, prevBlk
			f.gifts[0] = festGiftMax
			if two {
				if draw(false).dim {
					t.Errorf("%s: dim although player 2 still has gifts", d.id)
				}
				f.gifts[1] = festGiftMax
			}
			if m := draw(false); !m.dim || m.beads != 0 || len(m.sparks) != 0 {
				t.Errorf("%s two=%v: spent halo not dimmed: %+v", d.id, two, m)
			}
			img.Deallocate()
		}
	}
}
