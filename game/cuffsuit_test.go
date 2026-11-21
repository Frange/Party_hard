package game

import (
	"fmt"
	"testing"
)

// v1.7.0 point 12 (owner): "con el traje puesto, estando esposado, no se quitan las esposas ni cambia la skin".
// Picking up clothes while cuffed must take the cuffs off and change the sprite, whatever the player already
// carries (the disguise used to wait in the second slot when he held poison or a smoke grenade, so nothing happened),
// with one and two players.
func TestPickedClothesUncuffAndChangeLook(t *testing.T) {
	for _, held := range []string{"", "poison", "smoke"} {
		for _, mode := range []string{"1P", "2P-J1", "2P-J2"} {
			name := fmt.Sprintf("held=%q/%s", held, mode)
			g, pr := pickupSetup(t, mode != "1P", "disguisebag")
			me, idx := g.p, 0
			if mode == "2P-J2" {
				me, idx = g.p2, 1
				pr.X, pr.Y = me.pos.X+6, me.pos.Y+4
				pr.Foot = Rect{me.pos.X + 4, me.pos.Y + 2, 8, 4}
			}
			other := g.otherPlayer(me)
			me.item = held
			if held == "poison" {
				me.doses = poisonDoses
			}
			g.wanted = 70
			g.markSuspect(me)
			if other != nil {
				g.markSuspect(other)
			}
			if !g.isSuspectP(me) {
				t.Fatalf("%s: setup not cuffed", name)
			}
			before := me.cs
			g.asPlayer(idx, g.interact)
			if !pr.gone {
				t.Fatalf("%s: not picked up", name)
			}
			g.autoDisguise() // the step of Update that puts it on
			if g.isSuspectP(me) {
				t.Errorf("%s: still cuffed after picking up the disguise", name)
			}
			if me.cs == before {
				t.Errorf("%s: the sprite did not change", name)
			}
			if me.item == "disguise" || me.spare == "disguise" {
				t.Errorf("%s: the disguise was not spent", name)
			}
			if held != "" && me.item != held {
				t.Errorf("%s: what he held was lost (%q)", name, me.item)
			}
			if other != nil && !g.isSuspectP(other) {
				t.Errorf("%s: the partner lost his cuffs", name)
			}
		}
	}
}

// A disguise kept in the second slot comes out by itself the moment he is cuffed.
func TestSpareDisguiseUsedWhenCuffed(t *testing.T) {
	for _, two := range []bool{false, true} {
		g, _ := mineGame(t, two)
		g.p.item, g.p.doses, g.p.spare = "poison", poisonDoses, "disguise"
		before := g.p.cs
		g.autoDisguise()
		if g.p.spare != "disguise" || g.p.cs != before {
			t.Fatalf("two=%v: not wanted: the disguise waits", two)
		}
		g.wanted = 70
		g.markSuspect(g.p)
		g.autoDisguise()
		if g.isSuspectP(g.p) || g.p.cs == before || g.p.spare != "" || g.p.item != "poison" {
			t.Fatalf("two=%v: spare disguise not used (sus %v spare %q item %q)", two, g.isSuspectP(g.p), g.p.spare, g.p.item)
		}
	}
}

// Changing clothes in a wardrobe/closet while cuffed: cuffs off AND a new look on screen.
func TestClosetChangeUncuffsAndChangesLook(t *testing.T) {
	for _, two := range []bool{false, true} {
		g, _ := mineGame(t, two)
		g.lvl.Props = []*Prop{{Name: "wardrobe", K: &PropKind{H: 20}, X: g.p.pos.X + 4, Y: g.p.pos.Y + 4, Foot: Rect{g.p.pos.X + 2, g.p.pos.Y + 2, 8, 4}}}
		g.wanted = 70
		g.markSuspect(g.p)
		before := g.p.cs
		g.interact()
		if g.isSuspectP(g.p) || g.p.cs == before {
			t.Fatalf("two=%v: closet: cuffed %v, same look %v", two, g.isSuspectP(g.p), g.p.cs == before)
		}
	}
}
