package game

import (
	"fmt"
	"testing"
)

// TestEveryListedPartyHasAPictureIcon: every party of the list (the 26 rows), the secret island and the ALEATORIO row
// have a tiny pixel-art icon of their own next to the name, not the old flat colour swatch.
func TestEveryListedPartyHasAPictureIcon(t *testing.T) {
	icons := []string{"jurassic", randomIcon}
	for _, e := range campaignLevels { // the table itself: every party of the list, whatever was built
		if !e.retired {
			icons = append(icons, e.icon)
		}
	}
	if len(icons) != 31 { // v1.7.0: the funfair was retired (25 parties); v1.9.3: + the LABERINTONTO (26)
		t.Fatalf("%d icons in the list (29 parties + island + random expected)", len(icons))
	}
	seen := map[string]bool{}
	for _, ic := range icons {
		if seen[ic] {
			t.Errorf("icon %q used by two rows", ic)
		}
		seen[ic] = true
		if levelIconArt[ic] == nil {
			t.Errorf("the row with icon %q has no picture (levelIconArt)", ic)
		}
	}
	// the new pictures: 12 rows of 12 pixels, every letter with a colour, none a copy of another
	pics := map[string]string{}
	for id, ic := range pixIcons {
		all := ""
		for r, row := range ic.rows {
			if len(row) != 12 {
				t.Errorf("icon %q row %d is %d px wide", id, r, len(row))
			}
			for k := 0; k < len(row); k++ {
				if _, ok := ic.cols[row[k]]; !ok {
					t.Errorf("icon %q row %d: letter %q has no colour", id, r, row[k])
				}
			}
			all += row + "|"
		}
		colours := map[uint32]bool{}
		for _, c := range ic.cols {
			colours[c] = true
		}
		if len(colours) < 3 {
			t.Errorf("icon %q has only %d colours: not a picture", id, len(colours))
		}
		if other, dup := pics[all]; dup {
			t.Errorf("icons %q and %q are the same drawing", id, other)
		}
		pics[all] = id
	}
}

// TestPartyListIconsKeepTheirMargins: in both languages, selected or not, the icon of a row stays inside the panel
// (>= 6 px from its edge), 4 px from its own name, and never touches the name or the icon of another row or column
// (>= 12 px across columns, the rows below never overlap).
func TestPartyListIconsKeepTheirMargins(t *testing.T) {
	snapshotLang(t)
	g := auditGame(t)
	type box struct {
		what           string
		x0, y0, x1, y1 float64
	}
	const panelX0, panelX1 = 230.0, 930.0
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang = lang, lang
		labels := []string{}
		for s, i := range campaignSlots() {
			labels = append(labels, fmt.Sprintf("%d ", s+1)+tr(levelDefs[i].Title))
		}
		labels = append(labels, "ALEATORIO", "ISLA NUBLADA")
		for _, pre := range []string{"  ", "> "} {
			var boxes []box
			for row, l := range labels {
				label := pre + l
				cx := levelColX[row/levelRowsPerCol]
				y := levelRowY0 + float64(row%levelRowsPerCol)*levelRowDY
				w := g.textW(label, 1.3)
				ix := cx - w/2 - 18 // as drawLevelSelect places it
				icon := box{"icon " + label, ix, y - 1, ix + 14, y + 13}
				text := box{label, cx - w/2, y, cx + w/2, y + 10}
				if gap := text.x0 - icon.x1; gap < 4 {
					t.Errorf("[%s] the icon of %q is %.0f px from its name", lang, label, gap)
				}
				if icon.x0 < panelX0+6 || text.x1 > panelX1-6 {
					t.Errorf("[%s] %q (icon at x %.0f, name to x %.0f) is too near the edge of the panel", lang, label, icon.x0, text.x1)
				}
				boxes = append(boxes, icon, text)
			}
			for a := 0; a < len(boxes); a++ {
				for b := a + 1; b < len(boxes); b++ {
					p, q := boxes[a], boxes[b]
					if a/2 == b/2 {
						continue // the icon and the name of the same row
					}
					sameRow := p.y0 == q.y0 || p.y0+1 == q.y0 || p.y0 == q.y0+1
					gapX := q.x0 - p.x1
					if p.x0 > q.x0 {
						gapX = p.x0 - q.x1
					}
					if sameRow && gapX < 12 {
						t.Errorf("[%s/%q] %q and %q are %.0f px apart across the columns", lang, pre, p.what, q.what, gapX)
					}
					if !sameRow && gapX < 0 && p.y1 > q.y0 && q.y1 > p.y0 {
						t.Errorf("[%s/%q] %q overlaps %q", lang, pre, p.what, q.what)
					}
				}
			}
		}
	}
}

// TestGoalCardsUseTheTrophyGrid: PERSONAJES, VIPS, ASESINOS (and POLICÍAS) lay their cards on the grid of the
// TROFEOS tab, 7 per row, and the stamp printed in a cell fits it in both languages for every state of every card.
func TestGoalCardsUseTheTrophyGrid(t *testing.T) {
	snapshotLang(t)
	if cols := albumCols; cols != 7 {
		t.Fatalf("the card grid has %d columns, the trophies have 7", cols)
	}
	for i := 0; i < albumCols*albumRows; i++ {
		ax, ay := albumCardXY(i)
		tx, ty := trophyCellXY(i)
		if ax != tx || ay != ty {
			t.Fatalf("card slot %d at %v,%v, trophy cell at %v,%v", i, ax, ay, tx, ty)
		}
	}
	g := auditGame(t)
	prevAlbum, prevKills := g.progress.Album, g.progress.CharKills
	t.Cleanup(func() { g.progress.Album, g.progress.CharKills = prevAlbum, prevKills })
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, bits := range []int{0, albumSeen, albumSeen | albumElim, albumKilled, albumKilled | albumHelped} {
			g.progress.Album, g.progress.CharKills = map[string]int{}, map[string]int{}
			for _, c := range albumCards() {
				g.progress.Album[c.key] = bits
				g.progress.CharKills[c.key] = charKillsNeed - 1
			}
			for _, c := range albumCards() {
				s, _ := g.albumCellSeal(c)
				if w := g.textW(s, 1); w > albumCardW-8 {
					t.Errorf("[%s] card %s (bits %d): stamp %q is %.0f px in a %.0f px cell", lang, c.key, bits, s, w, albumCardW)
				}
			}
		}
	}
}
