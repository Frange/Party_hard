package game

import (
	"fmt"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// CARRERA: the three MOST KILLED VICTIMS (a block under the two columns of the page, as wide as both so that no line
// is ever cut; no new screen or tab), each with a
// line of Murrey that depends on the number ("Keny: 47 veces. Vergüenza.").
//
// The counter is the one the game already keeps per character: Progress.CharKills (goalchars.go charKill, called from
// killGuest for every guest of a famous character the player kills; key = the character's slug). It already holds the
// whole history of an old save, so no new "kills_<slug>" counter is needed and killGuest is not touched. Only characters
// of the PERSONAJES catalogue count (a plain guest has no name), and a character never killed is not listed.
// ---------------------------------------------------------------------------

// victimRow: one line of the block.
type victimRow struct {
	slug, name string
	n          int
}

// topVictims: the k characters the player killed most (ties: more recent slug order does not matter, the name decides).
func (g *Game) topVictims(k int) []victimRow {
	names := map[string]string{}
	for _, c := range charCards() {
		names[c.slug] = c.nameES
	}
	var all []victimRow
	for slug, n := range g.progress.CharKills {
		if n > 0 && names[slug] != "" {
			all = append(all, victimRow{slug, names[slug], n})
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].n != all[j].n {
			return all[i].n > all[j].n
		}
		return all[i].name < all[j].name
	})
	if len(all) > k {
		all = all[:k]
	}
	return all
}

// victimTier: the row of victimTails for n kills.
func victimTier(n int) int {
	switch {
	case n >= 60:
		return 4
	case n >= 30:
		return 3
	case n >= 15:
		return 2
	case n >= 5:
		return 1
	}
	return 0
}

// victimLine: "Keny: 47 veces. Vergüenza." (translated). The tail is picked from the two of its tier by the slug, so it never flickers.
func victimLine(v victimRow) string {
	tails := victimTails[victimTier(v.n)]
	h := 0
	for _, r := range v.slug {
		h = h*31 + int(r)
	}
	if h < 0 {
		h = -h
	}
	tail := tr(tails[h%len(tails)][0])
	f := tr("%s: %d veces. %s")
	if v.n == 1 {
		f = tr("%s: %d vez. %s")
	}
	return fmt.Sprintf(f, tr(v.name), v.n, tail)
}

const (
	victimsX0    = careerLX0 // across both columns of the page
	victimsX1    = careerRX1
	victimsHeadY = careerY0 + 9*careerPitch + 6 // under the 9th row of the left column (the "since" line shares this row)
	victimsRowY  = victimsHeadY + 22
	victimsPitch = 19.0
)

// victimsRects: the rectangles of the block (the heading and one per victim) for the tests of geometry; text height 16.
func (g *Game) victimsRects() (head [4]float64, rows [][4]float64) {
	head = [4]float64{victimsX0, victimsHeadY, math.Ceil(g.textW(victimsHead, 1)), 16}
	for i, v := range g.topVictims(3) {
		s := g.fitText(victimLine(v), 1, victimsX1-victimsX0)
		rows = append(rows, [4]float64{victimsX0, victimsRowY + float64(i)*victimsPitch, math.Ceil(g.textW(s, 1)), 16})
	}
	return
}

// drawCareerVictims: called at the end of drawCareer (goalstats.go).
func (g *Game) drawCareerVictims(dst *ebiten.Image) {
	vs := g.topVictims(3)
	if len(vs) == 0 {
		return
	}
	g.drawText(dst, victimsHead, victimsX0, victimsHeadY, rgb(0xb8b0d0), 1)
	fillRect(dst, victimsX0, victimsHeadY+19, victimsX1-victimsX0, 1, rgb(0x3a2a64))
	for i, v := range vs {
		col := rgb(0xf0e060)
		if i > 0 {
			col = rgb(0xe8dca0)
		}
		g.drawText(dst, g.fitText(victimLine(v), 1, victimsX1-victimsX0), victimsX0, victimsRowY+float64(i)*victimsPitch+2, col, 1)
	}
}
