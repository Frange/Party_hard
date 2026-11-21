package game

import (
	"math"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// FAMOUS GUESTS THE PLAYER DOES NOT HAVE YET COME MORE OFTEN (v1.8.2).
//
// A famous character is "missing" when his PERSONAJES card of the album is not won (charUnlocked over the real
// progress.Album: with the DEBUG temporary progress it reads that one). The routes that choose famous faces at random
// (the groups and the lone famous faces of spawnStars, the special guests of newGuestCS) weight the missing ones
// famPrioW times more (famPrioW 3 = a missing one is 3 times as likely as a got one; never a guarantee, so the
// variety stays). The 4 locked visitors of every party (spawnGoalVisitors) were already missing-only.
// Exceptions with their own logic that this never touches: KaiserJabali, PixelKing and MuppetNotFound (the kids, kids.go / events4.go).
// With every famous got nothing is weighted: the routes behave (and consume dice) exactly as before.
// The killers (ASESINOS) are NOT touched here: pickKiller / pickAssetKiller already choose among the missing ones
// ONLY while any is missing (goalkillers.go), a stronger rule than this weight; the chance that a killer comes at
// all (killerChance) is unchanged.
// Own dice (famPrioRng): g.rng keeps the same stream. Tests pin it with pinDice.
// ---------------------------------------------------------------------------

// v1.8.2 (second pass): famPrioW 3 -> 12, plus famPrioK per kill already counted. The save of the owner had 97 cards left and
// 85 of them were "ELIMINADO n/3" (charKillsNeed = 3 kills now, 5 then of the SAME character win him): with weight 3 a new face came
// 6 times per party out of 97 missing, so the same one came back every ~16 parties and the kills never added up. A face
// with kills already is now far likelier than a fresh one, so the ones one kill away come back at once.
var famPrioW = 12.0 // how many times likelier a missing famous guest is than a got one (with no kill yet)
var famPrioK = 6.0  // extra weight per kill already done to him (0..2)

// famPrioKills: the kill counts of the save (Progress.CharKills); the callers set it before they weight (spawnStars,
// newGuestCS). nil = no kills known (every missing one weighs famPrioW).
var famPrioKills map[string]int

// famPrioWeight: the weight of a famous character in the random routes (1 = got or exception).
func famPrioWeight(album map[string]int, slug string) float64 {
	if !famousMissing(album, slug) {
		return 1
	}
	return famPrioW + famPrioK*float64(minI(famPrioKills[albumKeyOf(slug)], charKillsNeed-1))
}

var famPrioRng *rand.Rand

func famPrioDice() *rand.Rand {
	if famPrioRng == nil {
		famPrioRng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return famPrioRng
}

// famPrioException: the characters whose logic is their own (never weighted).
func famPrioException(slug string) bool {
	return slug == "sam_sam" || slug == "cesar" || slug == "diego" || isKidSlug(slug)
}

// famousMissing: this famous character has a card the player has not won yet.
func famousMissing(album map[string]int, slug string) bool {
	if slug == "" || famPrioException(slug) {
		return false
	}
	key := albumKeyOf(slug)
	return key != "" && !charUnlocked(album, slug)
}

// famPrioOrder: a weighted random order of 0..n-1 (without repeats); w(i) is the weight of item i. When every
// weight is 1 it returns nil and moves no dice, so the caller keeps its own order.
func famPrioOrder(r *rand.Rand, n int, w func(i int) float64) []int {
	ws := make([]float64, n)
	boosted := false
	for i := range ws {
		ws[i] = w(i)
		if ws[i] != 1 {
			boosted = true
		}
	}
	if !boosted {
		return nil
	}
	left := make([]int, n)
	for i := range left {
		left[i] = i
	}
	out := make([]int, 0, n)
	for len(left) > 0 {
		tot := 0.0
		for _, i := range left {
			tot += ws[i]
		}
		x, k := r.Float64()*tot, len(left)-1
		for j, i := range left {
			if x < ws[i] {
				k = j
				break
			}
			x -= ws[i]
		}
		out = append(out, left[k])
		left = append(left[:k], left[k+1:]...)
	}
	return out
}

// famPrioSlugs: the slugs in a weighted order (missing ones first more often). Same list when none is missing.
func famPrioSlugs(album map[string]int, slugs []string) []string {
	ord := famPrioOrder(famPrioDice(), len(slugs), func(i int) float64 {
		return famPrioWeight(album, slugs[i])
	})
	if ord == nil {
		return slugs
	}
	out := make([]string, len(slugs))
	for k, i := range ord {
		out[k] = slugs[i]
	}
	return out
}

// famPrioGroups: the weighted order of the groups (a group with a missing member weighs famPrioW).
func famPrioGroups(album map[string]int, order []int) []int {
	ord := famPrioOrder(famPrioDice(), len(order), func(i int) float64 {
		w := 1.0
		for _, s := range starGroups[order[i]] {
			w = math.Max(w, famPrioWeight(album, s))
		}
		return w
	})
	if ord == nil {
		return order
	}
	out := make([]int, len(order))
	for k, i := range ord {
		out[k] = order[i]
	}
	return out
}

// famPrioAsset: newGuestCS drew ca among the special guests; with the weight, a got one is swapped (with the right
// probability) for a random missing one that is still usable. Returns ca itself when nothing changes.
func famPrioAsset(album map[string]int, special []*CharAsset, ca *CharAsset, picked map[string]bool) *CharAsset {
	if ca == nil || famPrioException(ca.Meta.Name) {
		return ca // the exceptions keep their own logic
	}
	var miss []*CharAsset
	usable := 0
	for _, s := range special {
		if s.Meta.ShopOnly || picked[s.Meta.Name] || famPrioException(s.Meta.Name) {
			continue
		}
		usable++
		if famousMissing(album, s.Meta.Name) {
			miss = append(miss, s)
		}
	}
	m := len(miss)
	if m == 0 || m == usable || famousMissing(album, ca.Meta.Name) {
		return ca
	}
	wm := 0.0
	for _, s := range miss {
		wm += famPrioWeight(album, s.Meta.Name)
	}
	target := wm / (wm + float64(usable-m))
	f := float64(m) / float64(usable)
	d := famPrioDice()
	if d.Float64() < (target-f)/(1-f) {
		x := d.Float64() * wm
		for _, s := range miss {
			if x < famPrioWeight(album, s.Meta.Name) {
				return s
			}
			x -= famPrioWeight(album, s.Meta.Name)
		}
		return miss[m-1]
	}
	return ca
}
