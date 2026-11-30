package game

import (
	"sort"
	"testing"
)

// shopWalk: the ids reached by walking the list with the cursor (Down, as the keys do) while the scroll follows it,
// plus the rows that were visible at some moment.
func shopWalk(g *Game) (reached, shown map[string]bool) {
	reached, shown = map[string]bool{}, map[string]bool{}
	items := g.shopItems()
	g.shopSel, g.shopScroll = 0, 0
	for i := range items {
		g.shopSel = i
		if g.shopSel < g.shopScroll { // the same clamp as updateShop
			g.shopScroll = g.shopSel
		}
		if g.shopSel >= g.shopScroll+shopRows {
			g.shopScroll = g.shopSel - shopRows + 1
		}
		reached[items[i].id] = true
		for r := 0; r < shopRows && g.shopScroll+r < len(items); r++ {
			shown[items[g.shopScroll+r].id] = true
		}
	}
	return
}

// Every item of every list can be reached and is drawn in a row at some point (the "Calvo con melena" that nobody found).
func TestShopEveryItemReachable(t *testing.T) {
	g := shopBuyGame(t)
	for _, tab := range shopFlat {
		if tab == shopWardrobe {
			continue
		}
		g.shopTab = tab
		reached, shown := shopWalk(g)
		for _, it := range shopCatalog[tab] {
			if !reached[it.id] || !shown[it.id] {
				t.Fatalf("tab %s: %s (%s) is not reachable/visible", shopTabNames[tab], it.id, it.name)
			}
		}
	}
	g.shopTab = shopAccess
	found := false
	for _, it := range g.shopItems() {
		found = found || it.id == "hair:baldmane"
	}
	if !found {
		t.Fatal("Calvo con melena is not in the accessories list")
	}
}

// Alphabetical in Spanish and in English; ñ after n, accents ignored.
func TestShopAlphabeticalBothLanguages(t *testing.T) {
	snapshotLang(t)
	g := shopBuyGame(t)
	for _, lang := range []string{"es", "en"} {
		uiLang, gameLang, editorLang = lang, lang, lang
		for _, tab := range shopFlat {
			if tab == shopWardrobe {
				continue
			}
			g.shopTab = tab
			items := g.shopItems()
			fo := g.shopFirstOwned(items)
			for _, part := range [][]shopItem{items[:fo], items[fo:]} { // each section on its own
				names := []string{}
				for _, it := range part {
					names = append(names, tr(it.name))
				}
				sorted := sort.SliceIsSorted(names, func(i, j int) bool { return collateLess(collateKey(names[i]), collateKey(names[j])) })
				if !sorted {
					t.Fatalf("%s %s: not alphabetical: %v", lang, shopTabNames[tab], names)
				}
			}
		}
	}
	if !collateLess(collateKey("Nube"), collateKey("Ñu")) || !collateLess(collateKey("Ñu"), collateKey("Ojo")) {
		t.Fatal("ñ must go right after n")
	}
	if collateLess(collateKey("Ángel"), collateKey("Abeja")) || !collateLess(collateKey("Ángel"), collateKey("Barco")) {
		t.Fatal("accents must be ignored")
	}
	uiLang, gameLang, editorLang = "es", "es", "es"
	g.shopTab = shopAccess
	items := g.shopItems()
	i0, i1 := indexOfItem(items, "hair:bald"), indexOfItem(items, "hair:baldmane")
	if i0 < 0 || i1 != i0+1 {
		t.Fatalf("Calvo (%d) and Calvo con melena (%d) must be next to each other", i0, i1)
	}
}

// Owned items sit below the not owned ones, also alphabetical; buying moves the item down; ids and Owned untouched.
func TestShopOwnedBelowSortedAndBuyMoves(t *testing.T) {
	snapshotLang(t)
	uiLang, gameLang, editorLang = "es", "es", "es"
	g := shopBuyGame(t)
	g.shopTab = shopAccess
	g.progress.Wallet = 1 << 30
	for _, id := range []string{"mask:skull", "hat:fez", "hair:baldmane", "cape:roja"} {
		g.progress.Owned = append(g.progress.Owned, id)
	}
	g.syncShop()
	items := g.shopItems()
	fo := g.shopFirstOwned(items)
	for i, it := range items {
		if g.shopOwns(it) != (i >= fo) {
			t.Fatalf("%s is in the wrong section", it.id)
		}
	}
	var owned []string
	for _, it := range items[fo:] {
		owned = append(owned, it.name)
	}
	if len(owned) < 4 {
		t.Fatalf("owned section too short: %v", owned)
	}
	// buy one from the not owned part
	g.shopSel = 3
	target := g.shopItems()[3]
	n0 := len(g.progress.Owned)
	g.shopActivate()
	if !g.shopOwns(target) || len(g.progress.Owned) != n0+1 || g.progress.Owned[n0] != target.id {
		t.Fatalf("buying %s did not add exactly its id", target.id)
	}
	items = g.shopItems()
	if indexOfItem(items, target.id) < g.shopFirstOwned(items) {
		t.Fatal("the bought item must move to the owned section")
	}
	if g.shopSel < 0 || g.shopSel >= len(items) || items[g.shopSel].id != target.id {
		t.Fatalf("the cursor must follow the bought item %s (sel %d)", target.id, g.shopSel)
	}
	if g.shopSel < g.shopScroll || g.shopSel >= g.shopScroll+shopRows {
		t.Fatalf("the followed item is off view (sel %d scroll %d)", g.shopSel, g.shopScroll)
	}
}
