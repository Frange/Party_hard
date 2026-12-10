package game

import (
	"fmt"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// COMPLETADO: the percentage of the game finished, top right of the main menu (under the trophy counter); what is still
// missing is a line of the header of the OBJETIVOS window (album.go, drawTabs). It only READS counters that already exist (careerLevelsDone, careerGot, trophyCount, shopOwned);
// nothing new is saved.
// ---------------------------------------------------------------------------

// complPart: one thing to complete. one / many are the Spanish nouns for "n left" (tr() gives the English ones).
type complPart struct {
	one, many string
	got, all  int
}

// complParts: the parts of the game that count, read from the real data.
func (g *Game) complParts() []complPart {
	ch, chAll := g.careerGot(cardChar)
	vp, vpAll := g.careerGot(cardVIP)
	ks, ksAll := g.careerGot(cardKiller)
	cp, cpAll := g.careerGot(cardCop)
	shop, shopAll := 0, 0
	for _, list := range shopCatalog {
		for _, it := range list {
			if !shopBuyable(it) { // the same items as the trophy "toda la tienda" (trophies3.go)
				continue
			}
			shopAll++
			if ownedID(it.id) {
				shop++
			}
		}
	}
	return []complPart{
		{"1 fiesta", "%d fiestas", g.careerLevelsDone(), campaignShown()},
		{"1 personaje", "%d personajes", ch, chAll},
		{"1 VIP", "%d VIPs", vp, vpAll},
		{"1 asesino", "%d asesinos", ks, ksAll},
		{"1 policía", "%d policías", cp, cpAll},
		{"1 trofeo", "%d trofeos", g.trophyCount(), trophyMainTotal()},
		{"1 de tienda", "%d de tienda", shop, shopAll},
	}
}

// complPercent: the mean of the fractions of every part (each one weighs the same), rounded DOWN so that 100 only
// shows when every part is complete.
func complPercent(parts []complPart) int {
	sum, n := 0, 0
	done := true
	for _, p := range parts {
		if p.all <= 0 {
			continue
		}
		n++
		got := clampI(p.got, 0, p.all)
		sum += got * 10000 / p.all
		if got < p.all {
			done = false
		}
	}
	if n == 0 {
		return 0
	}
	if done {
		return 100
	}
	return minI(99, sum/n/100)
}

// complMissing: the things left, the biggest gap first, at most max of them ("14 personajes").
func complMissing(parts []complPart, max int) []string {
	var miss []complPart
	for _, p := range parts {
		if p.all > p.got {
			miss = append(miss, complPart{p.one, p.many, p.got, p.all})
		}
	}
	sort.SliceStable(miss, func(i, j int) bool { return miss[i].all-miss[i].got > miss[j].all-miss[j].got })
	var out []string
	for _, p := range miss {
		if len(out) == max {
			break
		}
		if n := p.all - p.got; n == 1 {
			out = append(out, tr(p.one))
		} else {
			out = append(out, tr(fmt.Sprintf(p.many, n)))
		}
	}
	return out
}

const (
	complRight = 944.0 // right edge of the dark box: 16 px from the screen edge
	complPad   = 8.0   // air between the text and the box (left and right)
	complY     = 59.0  // the text line; the box starts 3 px higher, 16 px under the trophy counter (it ends at y=40)
	complPitch = 14.0  // the height of the line
)

// complTitle: the only line of the block of the main menu (v1.9.207: what is missing moved to the OBJETIVOS window, complBreakdown):
// "COMPLETADO NN%", or "100 %" when everything is done or was done once (the gold stays, medals.go).
func (g *Game) complTitle(parts []complPart) string {
	if pc := complPercent(parts); pc < 100 && g.progress.MenuTier < tierGold {
		return tr(fmt.Sprintf("COMPLETADO %d%%", pc))
	}
	return "100 %"
}

// complBreakdown: what is still missing, in one line for the header of the OBJETIVOS window: the biggest gaps first, as many (up to 4) as
// fit in maxW px at scale 1 ("Faltan: 319 personajes · 158 de tienda"); "" when nothing is missing. Once the 100 % was reached what
// came later is "new" (medals.go).
func (g *Game) complBreakdown(parts []complPart, maxW float64) string {
	miss := complMissing(parts, 4)
	if len(miss) == 0 {
		return ""
	}
	head := tr("Faltan:")
	if g.progress.MenuTier >= tierGold {
		head = tr("Nuevo:")
	}
	out := head + " " + miss[0]
	for _, m := range miss[1:] {
		next := out + " · " + m
		if g.textW(next, 1) > maxW {
			break // the smallest gaps stay out rather than run into the counter of the tab
		}
		out = next
	}
	return out
}

var complCache struct {
	frame int
	parts []complPart
}

// complPartsCached: the parts of the game, counted again every half second (the main menu and the OBJETIVOS window draw them every frame).
func (g *Game) complPartsCached() []complPart {
	complCache.frame++
	if complCache.parts == nil || complCache.frame%30 == 0 {
		complCache.parts = g.complParts()
	}
	return complCache.parts
}

func (g *Game) drawCompletion(dst *ebiten.Image) {
	l := g.complTitle(g.complPartsCached())
	w := g.textW(l, 1)
	fillRect(dst, complRight-w-2*complPad, complY-3, w+2*complPad, complPitch+4, rgba(0x05070e, 170)) // complPad of air on each side of the text
	col := rgb(0xf0e060)
	if _, th := menuTierColors(g.menuTier()); g.menuTier() > tierNormal { // the letters follow the mode (menutier.go)
		col = th
	}
	g.drawText(dst, l, complRight-complPad-w, complY, col, 1)
}
