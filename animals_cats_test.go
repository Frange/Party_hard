package main

import (
	"math/rand"
	"os"
	"strconv"
	"testing"
)

// TestCatsPerParty: the cats of the party (animals_cats.go). The trophy "Séptima vida" (20 cats) was out of reach with
// 0.2 cats per party; now every party where a pet fits has about one. CATS_N=20 for the long measurement (t.Log).
func TestCatsPerParty(t *testing.T) {
	n := 4
	if v, err := strconv.Atoi(os.Getenv("CATS_N")); err == nil && v > 0 {
		n = v
	}
	g := partyGame(t)
	total, parties, levels, withCat := 0, 0, 0, 0
	for idx := range campaignLevels {
		if campaignLevels[idx].retired {
			continue
		}
		cats := 0
		for s := 0; s < n; s++ {
			g.rng = rand.New(rand.NewSource(int64(s*977 + idx*31 + 7)))
			pinDice(t, int64(s*131+idx))
			g.loadLevel(idx)
			c := 0
			for _, a := range g.animals {
				if a.kind == animCat {
					c++
				}
			}
			if c > 3 {
				t.Errorf("level %d: %d cats in one party", idx, c)
			}
			if len(g.animals) > animalMax {
				t.Errorf("level %d: %d animals (max %d)", idx, len(g.animals), animalMax)
			}
			cats += c
		}
		icon := campaignLevels[idx].icon
		t.Logf("level %2d %-12s cats/party %.2f", idx, icon, float64(cats)/float64(n))
		if !catNoParty(icon) {
			levels++
			total += cats
			parties += n
			if cats > 0 {
				withCat++
			}
		}
	}
	mean := float64(total) / float64(parties)
	t.Logf("cats per party (parties where a cat fits): %.2f; levels with a cat: %d of %d", mean, withCat, levels)
	if mean < 0.7 {
		t.Errorf("only %.2f cats per party", mean)
	}
	if withCat < levels*2/3 {
		t.Errorf("only %d of %d levels had a cat", withCat, levels)
	}
}

// TestCatKillCountsForTheTrophy: killing a cat adds to an_cat, and 20 of them win "Séptima vida".
func TestCatKillCountsForTheTrophy(t *testing.T) {
	g := partyGame(t)
	prevProg := g.progress
	g.progress.Stats = map[string]int{}
	g.progress.Trophies = map[string]bool{}
	t.Cleanup(func() { g.progress = prevProg })
	g.loadLevel(0)
	a := &Animal{kind: animCat, pos: g.p.pos}
	g.animals = append(g.animals, a)
	before := g.progress.Stats["an_cat"]
	g.killAnimal(a)
	if g.progress.Stats["an_cat"] != before+1 {
		t.Fatalf("an_cat %d -> %d", before, g.progress.Stats["an_cat"])
	}
	for i := 0; i < 19; i++ {
		b := &Animal{kind: animCat, pos: g.p.pos}
		g.killAnimal(b)
	}
	g.checkTrophies()
	if !g.progress.Trophies["t_cat"] {
		t.Fatalf("t_cat not won with an_cat=%d", g.progress.Stats["an_cat"])
	}
}
