package game

import (
	"fmt"
	"math/rand"
	"testing"
)

// v1.4.1 (owner): with another look on (a famous skin from the wardrobe, a disguise, a themed costume, the gold
// outfit of the shop), picking up the gold suit did nothing: the skin's own artist ignored the gold colours. The
// suit must replace whatever he wears, take the cuffs off, and give his own look back when it ends.

// suitGoldPixels: gold pixels of the suit in a front idle frame of the set.
func suitGoldPixels(cs *CharSet) int {
	b := genChar(cs.Spec, vFront, poseFor(AnimIdle, 0))
	gold := hx(0xd8b040)
	n := 0
	for i := 0; i+3 < len(b.p); i += 4 {
		if b.p[i] == gold.R && b.p[i+1] == gold.G && b.p[i+2] == gold.B && b.p[i+3] != 0 {
			n++
		}
	}
	return n
}

type suitLook struct {
	name string
	make func(g *Game) *CharSet
}

func suitLooks() []suitLook {
	skin := func(slug string) func(g *Game) *CharSet {
		return func(g *Game) *CharSet {
			sp := presetByName(slug)(rand.New(rand.NewSource(5)))
			return newCharSet(&sp)
		}
	}
	return []suitLook{
		{"default", func(g *Game) *CharSet { sp := playerSpec(); return newCharSet(&sp) }},
		{"skin-plain", skin("ace_ventura")},
		{"skin-sponge", skin("bob_esponja")}, // own artist (spongebob.go)
		{"skin-hero", skin("superman")},      // own artist (hero_art.go)
		{"disguise", func(g *Game) *CharSet { sp := genericSpec(rand.New(rand.NewSource(3))); return newCharSet(&sp) }},
		{"themed", func(g *Game) *CharSet {
			sp := playerSpec()
			return dressedCharSet(newCharSet(&sp), dressKey{uint8(costumeLookIdx(costumeLooks[1].id)), 0})
		}},
		{"gold-outfit", func(g *Game) *CharSet {
			sp := playerSpec()
			wearFx["out:gold"](&sp)
			return newCharSet(&sp)
		}},
	}
}

func TestSuitReplacesAnyLookAndCuffs(t *testing.T) {
	for _, lk := range suitLooks() {
		for _, mode := range []string{"1P", "2P-J1", "2P-J2"} {
			for _, cuffed := range []bool{false, true} {
				name := fmt.Sprintf("%s/%s/cuffed=%v", lk.name, mode, cuffed)
				g, _ := mineGame(t, mode != "1P")
				me, idx := g.p, 0
				if mode == "2P-J2" {
					me, idx = g.p2, 1
				}
				other := g.otherPlayer(me)
				orig := lk.make(g)
				me.cs = orig
				if cuffed {
					g.wanted = 70
					g.markSuspect(me)
					if other != nil {
						g.markSuspect(other) // the partner stays cuffed: only the wearer loses them
					}
					if !g.isSuspectP(me) {
						t.Fatalf("%s: setup not cuffed", name)
					}
				}
				pr := &Prop{Name: "vipsuit", K: propKinds["vipsuit"], X: me.pos.X + 6, Y: me.pos.Y + 4, Foot: Rect{me.pos.X + 4, me.pos.Y + 2, 8, 4}}
				g.lvl.Props = append(g.lvl.Props, pr)
				g.asPlayer(idx, g.interact)
				if !pr.gone || me.suitT != suitDuration {
					t.Fatalf("%s: suit not picked up", name)
				}
				if me.cs == orig || me.cs.Spec.Top != TopSuit || me.cs.rig != nil || me.cs.dress.look != 0 {
					t.Errorf("%s: the suit did not replace the look", name)
				}
				if n := suitGoldPixels(me.cs); n < 40 {
					t.Errorf("%s: only %d gold pixels on screen", name, n)
				}
				if g.isSuspectP(me) {
					t.Errorf("%s: still cuffed", name)
				}
				if cuffed && other != nil && !g.isSuspectP(other) {
					t.Errorf("%s: the partner lost his cuffs", name)
				}
				if other != nil && other.cs.Spec != nil && other.cs.Spec.Top == TopSuit && other.suitT == 0 && lk.name != "gold-outfit" {
					t.Errorf("%s: the partner was dressed too", name)
				}
				for i := 0; i < int((suitDuration+0.5)*60); i++ {
					g.updateSuit(1.0 / 60)
				}
				if me.suitT != 0 || me.cs != orig {
					t.Errorf("%s: the own look did not come back after the suit", name)
				}
			}
		}
	}
}

// A witness on his way to report the player forgets him when he puts the suit on: the cuffs do not come back.
func TestSuitWitnessForgets(t *testing.T) {
	for _, two := range []bool{false, true} {
		g, pr := pickupSetup(t, two, "vipsuit")
		gu := addGuestAt(g, Vec{g.p.pos.X + 80, g.p.pos.Y})
		gu.sawKiller, gu.sawP, gu.state = true, g.p, gToPhone
		if !g.playerAlert(g.p) {
			t.Fatalf("two=%v: setup: no alert", two)
		}
		g.interact()
		if !pr.gone || g.playerAlert(g.p) || g.witnessPending(gu, g.p) {
			t.Errorf("two=%v: the witness still reports the suited player", two)
		}
	}
}

// A disguise put on during the suit wins: the end of the suit does not undo it.
func TestSuitEndKeepsLaterDisguise(t *testing.T) {
	g, _ := pickupSetup(t, false, "vipsuit")
	orig := g.p.cs
	g.interact()
	g.useDisguise()
	dis := g.p.cs
	for i := 0; i < int((suitDuration+0.5)*60); i++ {
		g.updateSuit(1.0 / 60)
	}
	if g.p.cs != dis || g.p.cs == orig {
		t.Error("the end of the suit undid the disguise")
	}
}
