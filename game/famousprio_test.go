package game

import (
	"math/rand"
	"testing"
)

// partial album: every second famous of the pool is got (killed); returns the album and the slugs of the pool.
func famPrioAlbum() (map[string]int, []string) {
	album := map[string]int{}
	var pool []string
	for _, s := range specialPoolShuffled() {
		if presetByName(s) == nil || famPrioException(s) || albumKeyOf(s) == "" {
			continue
		}
		pool = append(pool, s)
	}
	for i, s := range pool {
		if i%2 == 0 {
			album[albumKeyOf(s)] = albumKilled | albumSeen
		}
	}
	return album, pool
}

func TestFamPrioSlugsFavoursMissing(t *testing.T) {
	album, pool := famPrioAlbum()
	var miss, got []string
	for _, s := range pool {
		if famousMissing(album, s) {
			miss = append(miss, s)
		} else {
			got = append(got, s)
		}
	}
	if len(miss) < 5 || len(got) < 5 {
		t.Fatalf("test needs both kinds: %d missing, %d got", len(miss), len(got))
	}
	famPrioRng = rand.New(rand.NewSource(42))
	t.Cleanup(func() { famPrioRng = nil })
	const runs, top = 4000, 6
	cm, cg := 0, 0
	for k := 0; k < runs; k++ {
		for _, s := range famPrioSlugs(album, pool)[:top] {
			if famousMissing(album, s) {
				cm++
			} else {
				cg++
			}
		}
	}
	// per-item chance of being in the first 6, missing vs got
	pm, pg := float64(cm)/float64(runs*len(miss)), float64(cg)/float64(runs*len(got))
	t.Logf("missing %d / got %d in the pool; chance of one being in the first %d: missing %.3f, got %.3f (x%.2f)", len(miss), len(got), top, pm, pg, pm/pg)
	if pm < pg*1.5 {
		t.Fatalf("missing ones not favoured enough: %.3f vs %.3f", pm, pg)
	}
	if pm > pg*30 {
		t.Fatalf("missing ones are almost guaranteed (variety lost): %.3f vs %.3f", pm, pg)
	}
	if cg == 0 {
		t.Fatal("got ones never come")
	}
}

func TestFamPrioExceptionsUntouched(t *testing.T) {
	album := map[string]int{}
	for _, s := range []string{"sam_sam", "cesar", "diego"} {
		if famousMissing(album, s) {
			t.Fatalf("%s must never count as missing", s)
		}
	}
	// the exceptions weigh 1 whatever the album says: with only them missing, the order is untouched and no dice move
	album, pool := famPrioAlbum()
	for _, s := range pool {
		album[albumKeyOf(s)] = albumKilled
	}
	famPrioRng = rand.New(rand.NewSource(7))
	t.Cleanup(func() { famPrioRng = nil })
	in := append([]string{"sam_sam", "cesar", "diego"}, pool...)
	out := famPrioSlugs(album, in)
	for i := range in {
		if in[i] != out[i] {
			t.Fatal("exceptions or a full album changed the order")
		}
	}
	ref := rand.New(rand.NewSource(7))
	if famPrioRng.Int63() != ref.Int63() {
		t.Fatal("a full album moved the dice")
	}
}

func TestFamPrioFullAlbumSameAsBefore(t *testing.T) {
	album, pool := famPrioAlbum()
	for _, s := range pool {
		album[albumKeyOf(s)] = albumKilled
	}
	famPrioRng = rand.New(rand.NewSource(9))
	t.Cleanup(func() { famPrioRng = nil })
	for _, grp := range starGroups {
		for _, s := range grp {
			if k := albumKeyOf(s); k != "" {
				album[k] = albumKilled
			}
		}
	}
	order := rand.New(rand.NewSource(3)).Perm(len(starGroups))
	got := famPrioGroups(album, order)
	for i := range order {
		if got[i] != order[i] {
			t.Fatal("full album: group order changed")
		}
	}
}

func TestFamPrioGroupsFavourMissing(t *testing.T) {
	album := map[string]int{}
	// all groups got except group 0 (homer, marge, bart, lisa)
	for gi, grp := range starGroups {
		if gi == 0 {
			continue
		}
		for _, s := range grp {
			if k := albumKeyOf(s); k != "" {
				album[k] = albumKilled
			}
		}
	}
	famPrioRng = rand.New(rand.NewSource(5))
	t.Cleanup(func() { famPrioRng = nil })
	base := make([]int, len(starGroups))
	for i := range base {
		base[i] = i
	}
	const runs = 4000
	in0 := 0
	for k := 0; k < runs; k++ {
		for _, gi := range famPrioGroups(album, append([]int(nil), base...))[:4] {
			if gi == 0 {
				in0++
			}
		}
	}
	p := float64(in0) / runs
	t.Logf("group with missing members in the first 4 of %d groups: %.3f (uniform: %.3f)", len(base), p, 4.0/float64(len(base)))
	if p < 4.0/float64(len(base))*1.3 || p > 0.95 {
		t.Fatalf("group chance %.3f", p)
	}
}

func TestFamPrioAssetPick(t *testing.T) {
	album, pool := famPrioAlbum()
	var special []*CharAsset
	for _, s := range pool {
		special = append(special, &CharAsset{Meta: CharMeta{Name: s}})
	}
	for _, s := range []string{"sam_sam", "cesar", "diego"} {
		special = append(special, &CharAsset{Meta: CharMeta{Name: s}})
	}
	famPrioRng = rand.New(rand.NewSource(11))
	t.Cleanup(func() { famPrioRng = nil })
	r := rand.New(rand.NewSource(13))
	const n = 20000
	mBase, mNew, kids := 0, 0, 0
	for i := 0; i < n; i++ {
		ca := special[r.Intn(len(special))]
		if famousMissing(album, ca.Meta.Name) {
			mBase++
		}
		out := famPrioAsset(album, special, ca, map[string]bool{})
		if famousMissing(album, out.Meta.Name) {
			mNew++
		}
		if famPrioException(ca.Meta.Name) && out != ca {
			kids++
		}
	}
	t.Logf("share of missing famous guests: before %.3f, after %.3f", float64(mBase)/n, float64(mNew)/n)
	if float64(mNew) < float64(mBase)*1.3 {
		t.Fatal("missing ones not favoured")
	}
	if mNew >= n*95/100 {
		t.Fatal("no variety left")
	}
	if kids != 0 {
		t.Fatalf("an exception was swapped %d times", kids)
	}
	// full album: never swapped
	for _, s := range pool {
		album[albumKeyOf(s)] = albumKilled
	}
	for i := 0; i < 500; i++ {
		ca := special[r.Intn(len(special))]
		if famPrioAsset(album, special, ca, nil) != ca {
			t.Fatal("full album: swapped")
		}
	}
}

// spawnStars over a real party: before (weight 1 = the old behaviour) and after, with a partial album.
func TestFamPrioSpawnStarsStatistics(t *testing.T) {
	g := peLoad(t, 0, false)
	album, _ := famPrioAlbum()
	saved, savedW := g.progress.Album, famPrioW
	t.Cleanup(func() { g.progress.Album, famPrioW = saved, savedW })
	g.progress.Album = album
	share := func(w float64) float64 {
		famPrioW = w
		famPrioRng = rand.New(rand.NewSource(21))
		g.rng = rand.New(rand.NewSource(99)) // the same parties in both runs
		m, o := 0, 0
		for k := 0; k < 200; k++ {
			g.guests = nil
			g.spawnStars()
			for _, gu := range g.guests {
				if gu.cs == nil || gu.cs.Spec == nil {
					continue
				}
				n := gu.cs.Spec.Name
				if famPrioException(n) || albumKeyOf(n) == "" {
					continue
				}
				if famousMissing(album, n) {
					m++
				} else {
					o++
				}
			}
		}
		t.Logf("weight %.0f: missing %d, got %d, share of missing %.3f", w, m, o, float64(m)/float64(m+o))
		return float64(m) / float64(m+o)
	}
	before, after := share(1), share(savedW)
	t.Cleanup(func() { famPrioRng = nil })
	if after < before+0.04 {
		t.Fatalf("spawnStars does not favour the missing ones: %.3f -> %.3f", before, after)
	}
}

// ASESINOS: the priority for the missing killers already exists (pickKiller / pickAssetKiller choose among the missing
// ones only while any is missing); this locks it, and the old behaviour when every killer is got.
func TestKillerPriorityMissingFirst(t *testing.T) {
	prevHunt := killerTrophyHuntOn // these pin the base rule; the trophy-killer help has its own test (prio_help_test.go)
	killerTrophyHuntOn = false
	t.Cleanup(func() { killerTrophyHuntOn = prevHunt })
	g := peLoad(t, 0, false)
	saved := g.progress.Album
	t.Cleanup(func() { g.progress.Album = saved })
	killerRng = rand.New(rand.NewSource(5))
	t.Cleanup(func() { killerRng = nil })
	album := map[string]int{}
	for i, k := range killerCatalog {
		if i%2 == 0 {
			album["killer:"+k.slug] = albumKilled
		}
	}
	g.progress.Album = album
	if g.killerMissing() == 0 {
		t.Skip("shop purchases cover every killer")
	}
	notGot, n := 0, 400
	for i := 0; i < n; i++ {
		_, _, name := g.pickKiller()
		if !g.killerGot(name) {
			notGot++
		}
	}
	t.Logf("partial album: %d of %d killers drawn were still missing", notGot, n)
	if notGot != n {
		t.Fatalf("a got killer came while others were missing: %d/%d", notGot, n)
	}
	for _, k := range killerCatalog {
		album["killer:"+k.slug] = albumKilled
	}
	seen := map[string]bool{}
	for i := 0; i < n; i++ {
		_, _, name := g.pickKiller()
		seen[name] = true
	}
	t.Logf("full album: %d different killers in %d draws", len(seen), n)
	if len(seen) < 5 {
		t.Fatal("with every killer got the choice must stay varied")
	}
}
