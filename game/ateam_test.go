package game

import (
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ---- characters --------------------------------------------------------------------------------------------

func TestAteamSpritesNonEmptyAndDistinct(t *testing.T) {
	seen := map[string]string{}
	for _, f := range famousPresets {
		sp := f(newRand(5))
		front := renderChar(&sp, vFront, ownPose(AnimIdle, 0))
		seen[string(front.p)] = sp.Name
	}
	own := map[string]bool{}
	for _, slug := range ateamAll {
		sp := fbSpec(t, slug)
		front := renderChar(&sp, vFront, ownPose(AnimIdle, 0))
		side := renderChar(&sp, vSide, ownPose(AnimIdle, 0))
		back := renderChar(&sp, vBack, ownPose(AnimIdle, 0))
		for _, b := range []*pixBuf{front, side, back} {
			n := 0
			for i := 3; i < len(b.p); i += 4 {
				if b.p[i] != 0 {
					n++
				}
			}
			if n < 60 {
				t.Errorf("%s: sprite with only %d pixels", slug, n)
			}
		}
		if other := seen[string(front.p)]; other != slug {
			t.Errorf("%s draws the same as %s", slug, other)
		}
		if own[string(front.p)] {
			t.Errorf("%s repeats another new character", slug)
		}
		own[string(front.p)] = true
	}
}

func atHas(b *pixBuf, col [3]byte) int {
	n := 0
	for i := 0; i < len(b.p); i += 4 {
		if b.p[i+3] > 200 && b.p[i] == col[0] && b.p[i+1] == col[1] && b.p[i+2] == col[2] {
			n++
		}
	}
	return n
}

func atOrange(b *pixBuf) int {
	n := 0
	for i := 0; i < len(b.p); i += 4 {
		if b.p[i+3] > 200 && b.p[i] > 200 && b.p[i+1] > 100 && b.p[i+1] < 170 && b.p[i+2] < 80 {
			n++
		}
	}
	return n
}

// the recognisable traits: the colonel's cigar, the mohawk's gold chains, the driver's blue shirt under a dark jacket
func TestAteamTraits(t *testing.T) {
	sp := fbSpec(t, "equipo_coronel")
	if atOrange(renderChar(&sp, vFront, ownPose(AnimIdle, 0))) == 0 {
		t.Error("the colonel has no cigar tip")
	}
	sp = fbSpec(t, "equipo_mohicano")
	if atHas(renderChar(&sp, vFront, ownPose(AnimIdle, 0)), [3]byte{0xf0, 0xc8, 0x40}) < 12 {
		t.Error("the mohawk wears no gold chains")
	}
	if sp.Hair2 == 0 && sp.Top != TopBare {
		t.Error("the mohawk is not bare-chested")
	}
	for _, slug := range []string{ateamNight, "equipo_galan", "equipo_piloto"} {
		s := fbSpec(t, slug)
		f := renderChar(&s, vFront, ownPose(AnimIdle, 0))
		if atOrange(f) != 0 || atHas(f, [3]byte{0xf0, 0xc8, 0x40}) != 0 {
			t.Errorf("%s shows the cigar or the chains of another", slug)
		}
	}
	n := fbSpec(t, ateamNight)
	if n.Top != TopSuit || n.Shirt != hx(0x16161c) || n.Shirt2.B < 0xb0 {
		t.Errorf("Michael Night: jacket %v shirt %v", n.Shirt, n.Shirt2)
	}
}

// ---- names, texts, album -----------------------------------------------------------------------------------

func TestAteamNamesAndTexts(t *testing.T) {
	prev := uiLang
	t.Cleanup(func() { uiLang = prev })
	for _, slug := range ateamAll {
		sp := fbSpec(t, slug)
		if got := nameFromSpec(&sp); got != ateamNames[slug] {
			t.Errorf("%s: name %q, want %q", slug, got, ateamNames[slug])
		}
		for _, lg := range []string{"es", "en"} {
			uiLang = lg
			if got := tr(ateamNames[slug]); got != ateamNames[slug] {
				t.Errorf("%s %s: the proper name was translated to %q", slug, lg, got)
			}
		}
		for _, l := range catchphrases[slug] {
			if n := len([]rune(l)); n > 48 {
				t.Errorf("%s: phrase of %d characters: %q", slug, n, l)
			}
			if langDataEN[l] == "" {
				t.Errorf("%s: no English for %q", slug, l)
			}
		}
		if len(catchphrases[slug]) < 3 {
			t.Errorf("%s: only %d phrases", slug, len(catchphrases[slug]))
		}
		d := charDescs[slug]
		if d[0] == "" || d[1] == "" || langDataEN[d[0]] != d[1] {
			t.Errorf("%s: description %v", slug, d)
		}
		if f := funnyDesc["skin:"+slug]; f == "" || langDataEN[f] == "" {
			t.Errorf("%s: no funny description in both languages", slug)
		}
		if _, ok := displayNameOverrides[slug]; !ok {
			t.Errorf("%s: no display name", slug)
		}
	}
	for _, s := range []string{"Un coche negro se para en la puerta", "Una furgoneta negra llega a la fiesta", "Michael Night baja del coche negro",
		"Coche negro: Michael Night llega en él", "Furgoneta negra: llega el equipo", "Furgoneta negra: pasa por la calle"} {
		if langDataEN[s] == "" {
			t.Errorf("no English text for %q", s)
		}
	}
}

// the album gains exactly these five characters, the counters add up and each card fits its box in ES and EN
func TestAteamAlbumCards(t *testing.T) {
	g := goalDetailGame(t)
	prev := uiLang
	t.Cleanup(func() { uiLang = prev })
	want := map[string]bool{}
	for _, s := range ateamAll {
		want[s] = true
	}
	chars, found := 0, 0
	seen := map[string]bool{}
	for _, c := range albumCards() {
		if c.kind() != cardChar {
			continue
		}
		chars++
		if seen[c.key] {
			t.Errorf("card %s twice", c.key)
		}
		seen[c.key] = true
		if want[c.slug] {
			found++
			if c.nameES != ateamNames[c.slug] {
				t.Errorf("card %s: name %q", c.slug, c.nameES)
			}
		}
	}
	if found != 5 {
		t.Fatalf("%d of the 5 new characters have a card", found)
	}
	if _, all := g.careerGot(cardChar); all != chars {
		t.Errorf("careerGot counts %d characters, the album has %d", all, chars)
	}
	if c := len(charCards()); c < 5 {
		t.Errorf("charCards %d", c)
	}
	for _, lg := range []string{"es", "en"} {
		uiLang = lg
		for _, slug := range ateamAll {
			if w := g.textW(ateamNames[slug], 1); w > albumNameW-4 {
				t.Errorf("%s %s: %q is %.0f px on a %.0f px card", lg, slug, ateamNames[slug], w, albumNameW+8)
			}
		}
	}
	g.progress.Album, g.progress.CharKills = map[string]int{}, map[string]int{}
	for _, c := range albumCards() {
		g.progress.Album[c.key] = albumKilled
	}
	g.goTab(tabChars)
	n := 0
	for _, lg := range []string{"es", "en"} {
		uiLang = lg
		for i, c := range g.albumView() {
			if !want[c.slug] {
				continue
			}
			n++
			g.albumSel = i
			ct := g.goalDetailContent()
			if ct.name != ateamNames[c.slug] || len(ct.paras) == 0 || ct.paras[0].s != tr(charDesc(c.slug)) {
				t.Errorf("%s %s: window %q", lg, c.slug, ct.name)
			}
		}
	}
	if n != 10 {
		t.Errorf("found %d detail windows, want 10", n)
	}
}

// the new characters come in the lists that choose famous guests (so the missing ones are favoured like the others)
func TestAteamInFamousLists(t *testing.T) {
	prevK := famPrioKills // (a global left by other tests: a fresh album has no kills)
	famPrioKills = nil
	t.Cleanup(func() { famPrioKills = prevK })
	inPool := map[string]bool{}
	for _, s := range specialPool {
		inPool[s] = true
	}
	for _, slug := range ateamAll {
		if !inPool[slug] {
			t.Errorf("%s is not in specialPool", slug)
		}
		if presetByName(slug) == nil {
			t.Errorf("%s has no preset", slug)
		}
		if !famousMissing(map[string]int{}, slug) {
			t.Errorf("%s is not 'missing' for a fresh album (famousprio)", slug)
		}
		if w := famPrioWeight(map[string]int{}, slug); w != famPrioW {
			t.Errorf("%s weight %v", slug, w)
		}
	}
}

// nothing new is saved: Progress has no field for them
func TestAteamSaveUntouched(t *testing.T) {
	rt := reflect.TypeOf(Progress{})
	for i := 0; i < rt.NumField(); i++ {
		n := strings.ToLower(rt.Field(i).Name)
		if strings.Contains(n, "ateam") || strings.Contains(n, "night") || strings.Contains(n, "blackvan") {
			t.Errorf("Progress.%s: the black car / van save nothing", rt.Field(i).Name)
		}
	}
	// an old save loads to exactly what it was
	p := Progress{Unlocked: 5, Stats: map[string]int{"played": 3}}
	raw, _ := json.Marshal(p)
	var q Progress
	if err := json.Unmarshal(raw, &q); err != nil || !reflect.DeepEqual(p, q) {
		t.Errorf("round trip changed the save: %v", err)
	}
	if strings.Contains(string(raw), "ateam") {
		t.Errorf("the save mentions the new feature: %s", raw)
	}
}

// ---- vehicles ---------------------------------------------------------------------------------------------

func TestAteamVehicleSprites(t *testing.T) {
	for _, n := range []string{ateamVanProp, ateamCarProp} {
		k := propKinds[n]
		if k == nil || k.Draw == nil || k.Category != "vehicle" {
			t.Fatalf("%s: not a procedural vehicle prop", n)
		}
		b := vaSide(n, 0)
		cnt, red := 0, 0
		for i := 0; i < len(b.p); i += 4 {
			if b.p[i+3] > 200 {
				cnt++
				if b.p[i] > 170 && b.p[i+1] < 90 && b.p[i+2] < 90 {
					red++
				}
			}
		}
		if cnt < 800 || red < 5 {
			t.Errorf("%s: %d pixels, %d red", n, cnt, red)
		}
	}
	// the van is black with a red stripe and red wheels; the car shows a lit scanner
	b := vaSide(ateamVanProp, 0)
	if atHas(b, [3]byte{0xd8, 0x28, 0x2e}) < 60 {
		t.Error("the van has no red stripe / wheels")
	}
	if atHas(b, [3]byte{0xf4, 0xef, 0xc4}) < 12 {
		t.Error("the van has no roof spotlights")
	}
	c := vaSide(ateamCarProp, 0)
	if atHas(c, [3]byte{0x9a, 0x1c, 0x20}) < 8 {
		t.Error("the car has no scanner housing")
	}
	// the scanner sweeps all along its window and back
	seen := map[int]bool{}
	for i := 0; i < 400; i++ {
		seen[nightScanPos(float64(i)*0.02)] = true
	}
	for p := 0; p <= nightScanW-2; p++ {
		if !seen[p] {
			t.Errorf("the scanner never reaches the position %d", p)
		}
	}
	// no text, no logo: the drawing code of the vehicles never writes
	src, _ := readSrcOrDie("ateam.go")
	s := string(src)
	for _, bad := range []string{"drawText(", "bitmapfont", "text.Draw", "DrawString"} {
		if strings.Contains(s, bad) {
			t.Errorf("ateam.go uses %s: the vehicles carry no text or logo", bad)
		}
	}
}

// the van is a rare vehicle: it never enters the ordinary list of ambient traffic
func TestAteamVanIsRare(t *testing.T) {
	if !ateamRare(ateamVanProp) || ateamRare("van") || ateamRare(ateamCarProp) {
		t.Error("ateamRare")
	}
}

// ---- arrivals ---------------------------------------------------------------------------------------------

// ateamParty: a street party ready for an arrival (dice pinned, the shared game restored afterwards).
func ateamParty(t *testing.T, idx int) *Game {
	t.Helper()
	g := peLoad(t, idx, false)
	pinSession(t, g, 41)
	pinDice(t, 41)
	prevF, prevArr := ateamForce, ateamRng
	t.Cleanup(func() { ateamForce, ateamRng = prevF, prevArr })
	ateamForce.car, ateamForce.van, ateamForce.pass = false, false, false
	keep := g.guests[:0] // nobody of them is in the party at the start
	for _, gu := range g.guests {
		if gu.cs != nil && gu.cs.Spec != nil && inStrs(ateamAll, gu.cs.Spec.Name) {
			g.total--
			continue
		}
		keep = append(keep, gu)
	}
	g.guests = keep
	g.arrivals, g.arrivalT, g.time = 0, 0, 100
	g.veh = nil
	if g.guestRoom() < 2 {
		t.Skip("the party has no room for an arrival")
	}
	return g
}

func ateamCount(g *Game) int {
	n := 0
	for _, s := range ateamAll {
		if g.guestNamed(s) {
			n++
		}
	}
	return n
}

// runVeh runs the vehicles until none is left (or 60 s); it reports the states seen.
func runVeh(g *Game) (parked, left bool) {
	for i := 0; i < 60*60 && len(g.veh) > 0; i++ {
		g.time += 1.0 / 60
		g.updateVehicles(1.0 / 60)
		for _, v := range g.veh {
			if v.state == 1 {
				parked = true
			}
			if v.state == 2 {
				left = true
			}
		}
	}
	return
}

func TestAteamCarBringsNightAndLeaves(t *testing.T) {
	for _, idx := range []int{3, 0, 17} {
		g := ateamParty(t, idx)
		before, total := len(g.guests), g.total
		g.ate = ateamState{lvl: g.lvl, car: true}
		g.updateArrivals(1.0 / 60)
		if len(g.veh) != 1 || g.veh[0].kind != vkNightCar {
			t.Fatalf("level %d: vehicles %v after the arrival", idx, g.veh)
		}
		if g.arrivals != 1 {
			t.Errorf("level %d: arrivals %d", idx, g.arrivals)
		}
		if g.guestNamed(ateamNight) {
			t.Fatalf("level %d: Night is in the party before the car stops", idx)
		}
		v := g.veh[0]
		x0 := v.x
		parked, left := runVeh(g)
		if !parked || !left || len(g.veh) != 0 {
			t.Errorf("level %d: parked %v left %v vehicles left %d", idx, parked, left, len(g.veh))
		}
		if v.x <= x0-300 { // it must have driven off to the right, the way it came
			t.Errorf("level %d: the car did not drive away (x %v)", idx, v.x)
		}
		if !g.guestNamed(ateamNight) || len(g.guests) != before+1 || g.total != total+1 || ateamCount(g) != 1 {
			t.Errorf("level %d: guests %d->%d total %d->%d named %d", idx, before, len(g.guests), total, g.total, ateamCount(g))
		}
		if g.total > g.totalCap() {
			t.Errorf("level %d: total %d over the cap %d", idx, g.total, g.totalCap())
		}
		var night *Guest
		for _, gu := range g.guests {
			if gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Name == ateamNight {
				night = gu
			}
		}
		if night == nil || night.out() || !night.keep {
			t.Fatalf("level %d: Night is not a live guest", idx)
		}
		// a live guest of the count (what has to be killed), and it is a famous guest that counts for the album
		if g.aliveCount() < 1 || g.guestLive() < 1 {
			t.Errorf("level %d: no live guests?", idx)
		}
		// the car never comes twice
		g.arrivalT, g.arrivals = 0, 1
		g.updateArrivals(1.0 / 60)
		if len(g.veh) != 0 && g.veh[0].kind == vkNightCar {
			t.Errorf("level %d: the car came twice", idx)
		}
	}
}

func TestAteamVanBringsTheTeam(t *testing.T) {
	g := ateamParty(t, 3)
	before, total := len(g.guests), g.total
	g.ate = ateamState{lvl: g.lvl, van: true}
	g.updateArrivals(1.0 / 60)
	if len(g.veh) != 1 || g.veh[0].kind != vkBlackVan {
		t.Fatalf("vehicles %v", g.veh)
	}
	parked, left := runVeh(g)
	if !parked || !left {
		t.Errorf("parked %v left %v", parked, left)
	}
	n := 0
	for _, s := range ateamTeam {
		if g.guestNamed(s) {
			n++
		}
	}
	if n < 2 || len(g.guests) != before+n || g.total != total+n || g.guestNamed(ateamNight) {
		t.Errorf("team %d, guests %d->%d, total %d->%d, night %v", n, before, len(g.guests), total, g.total, g.guestNamed(ateamNight))
	}
	if g.total > g.totalCap() {
		t.Errorf("total %d over the cap %d", g.total, g.totalCap())
	}
}

// with the party full nobody gets out: the cap (65-70) and the limousine rules are respected
func TestAteamRespectsTheGuestCap(t *testing.T) {
	g := ateamParty(t, 3)
	for g.guestRoom() > 0 {
		g.addGuestAt(Vec{300, 300})
	}
	total := g.total
	if gu := g.ateamExit(ateamNight, Vec{300, 300}); gu != nil {
		t.Error("Night got out of a full party")
	}
	g.ate = ateamState{lvl: g.lvl, car: true, van: true}
	g.arrivalT = 0
	g.updateArrivals(1.0 / 60)
	if len(g.veh) != 0 || g.total != total {
		t.Errorf("an arrival came to a full party: %d vehicles, total %d->%d", len(g.veh), total, g.total)
	}
	if g.total > g.totalCap() {
		t.Errorf("total %d over the cap %d", g.total, g.totalCap())
	}
	// 3 arrivals per party at the most
	g2 := ateamParty(t, 3)
	g2.arrivals = 3
	g2.ate = ateamState{lvl: g2.lvl, car: true}
	g2.updateArrivals(1.0 / 60)
	if len(g2.veh) != 0 {
		t.Error("a 4th arrival came")
	}
}

// 2 players: the cap is 95 and still respected
func TestAteamTwoPlayersCap(t *testing.T) {
	g := peLoad(t, 3, true)
	pinSession(t, g, 43)
	g.arrivals, g.arrivalT, g.time, g.veh = 0, 0, 100, nil
	for g.guestRoom() > 0 {
		g.addGuestAt(Vec{300, 300})
	}
	if g.total > g.totalCap() || g.totalCap() != totalCapTwo {
		t.Errorf("2P: total %d cap %d (want %d)", g.total, g.totalCap(), totalCapTwo)
	}
	if g.ateamExit(ateamNight, Vec{300, 300}) != nil {
		t.Error("2P: Night got out of a full party")
	}
}

// no stealth, no editor, no secret parties, no sea / space transit
func TestAteamNotEverywhere(t *testing.T) {
	g := ateamParty(t, 3)
	if !g.ateamOK() {
		t.Fatal("a street party must allow it")
	}
	g.stealth = true
	if g.ateamOK() {
		t.Error("stealth allows it")
	}
	g.stealth = false
	g.fromEditor = true
	if g.ateamOK() {
		t.Error("the editor allows it")
	}
	g.fromEditor = false
	prev := g.levelIdx
	t.Cleanup(func() { g.levelIdx = prev })
	for _, i := range []int{specialJurassic, hellLevelIndex} {
		g.levelIdx = i
		if g.ateamOK() {
			t.Errorf("secret party %d allows it", i)
		}
	}
	g.levelIdx = prev
	for _, idx := range []int{7, 26, 27} { // cruise, pirate ship, space station: boats and ships, never the car
		g2 := ateamParty(t, idx)
		if g2.ateamOK() {
			t.Errorf("level %d (transit %q) allows it", idx, g2.lvl.Def.Transit)
		}
	}
	g3 := ateamParty(t, 18) // rooftop (helicopter, no road)
	if g3.ateamOK() {
		t.Error("the rooftop allows it")
	}
}

// the chances: about 1 party in 8 (car), 1 in 6 (van arrival) and 1 in 6 (van driving by)
func TestAteamFrequency(t *testing.T) {
	g := ateamParty(t, 3)
	ateamRng = rand.New(rand.NewSource(99))
	const n = 6000
	car, van, pass := 0, 0, 0
	for i := 0; i < n; i++ {
		g.ate = ateamState{}
		s := g.ateamSync()
		if s.car {
			car++
		}
		if s.van {
			van++
		}
		if s.pass {
			pass++
		}
	}
	chk := func(what string, got int, p float64) {
		if f := float64(got) / n; f < p*0.85 || f > p*1.15 {
			t.Errorf("%s: %.3f of the parties, want about %.3f", what, f, p)
		}
	}
	chk("car", car, ateamCarChance)
	chk("van", van, ateamVanChance)
	chk("pass", pass, ateamPassChance)
}

// the van drives by once at the most, as an ordinary ambient vehicle with its own sprite
func TestAteamVanDrivesByOnce(t *testing.T) {
	g := ateamParty(t, 3)
	g.ate = ateamState{lvl: g.lvl, pass: true, passT: 10}
	a := &Ambient{kind: ambCar}
	g.time = 5
	g.ateamPassPick(a)
	if a.name != "" {
		t.Error("the van came before its time")
	}
	g.time = 50
	g.ateamPassPick(a)
	if a.kind != ambObj || a.name != ateamVanProp {
		t.Fatalf("ambient %+v", a)
	}
	b := &Ambient{kind: ambCar}
	g.ateamPassPick(b)
	if b.name != "" {
		t.Error("a second van drove by")
	}
	if propKinds[ateamVanProp].Ambient <= 0 || ambLength(a) != float64(propKinds[ateamVanProp].W) {
		t.Error("the van is not an ambient vehicle")
	}
	tk := &Ambient{kind: ambTank}
	g.ate = ateamState{lvl: g.lvl, pass: true, passT: 0}
	g.ateamPassPick(tk)
	if tk.kind != ambTank {
		t.Error("the van replaced the tank")
	}
}

// the full arrival, step by step, never touches the save
func TestAteamArrivalDoesNotTouchTheSave(t *testing.T) {
	g := ateamParty(t, 3)
	before, _ := json.Marshal(g.progress)
	g.ate = ateamState{lvl: g.lvl, car: true, van: true}
	g.updateArrivals(1.0 / 60)
	runVeh(g)
	g.arrivalT = 0
	g.updateArrivals(1.0 / 60)
	runVeh(g)
	after, _ := json.Marshal(g.progress)
	if string(before) != string(after) {
		t.Error("the arrivals changed the progress")
	}
	if ateamCount(g) < 2 {
		t.Errorf("only %d of the new characters arrived", ateamCount(g))
	}
}

// each of them can be drawn as a guest in the party (character set from the preset)
func TestAteamExportedPictures(t *testing.T) {
	for _, b := range builtinChars() {
		if !inStrs(ateamAll, b.name) {
			continue
		}
		dir := filepath.Join(spritesDir("assets", b.cat), b.name)
		ca, err := loadCharAsset(dir)
		if err != nil {
			t.Fatalf("%s: %v (run ATEAM_EXPORT=assets go test -run TestAteamExport ./game/)", b.name, err)
		}
		if !charimpSame(ca, charimpFresh(b)) {
			t.Errorf("%s: the exported pictures are not the ones the code draws", b.name)
		}
	}
}

func inStrs(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// ATEAM_EXPORT=assets go test -run TestAteamExport writes the pictures of the five (same method as TestFootballersExport).
func TestAteamExport(t *testing.T) {
	root := os.Getenv("ATEAM_EXPORT")
	if root == "" {
		t.Skip("set ATEAM_EXPORT to an assets folder")
	}
	n := 0
	for _, b := range builtinChars() {
		if !inStrs(ateamAll, b.name) {
			continue
		}
		ca := charimpFresh(b)
		if old, err := loadCharAsset(filepath.Join(spritesDir(root, b.cat), b.name)); err == nil {
			carry := ca.Meta.Carry
			ca.Meta = old.Meta
			ca.Meta.Carry = carry
		} else {
			spec := b.spec
			ca.Meta.ShopOnly = true
			ca.Meta.DisplayName = nameFromSpec(&spec)
			ca.Meta.Gender = "m"
		}
		if err := saveCharAsset(root, ca); err != nil {
			t.Fatal(err)
		}
		n++
	}
	if n != len(ateamAll) {
		t.Errorf("exported %d of %d", n, len(ateamAll))
	}
}

// the DEBUG rows exist and flip the switches
func TestAteamDebugRows(t *testing.T) {
	g := prizeGame(t)
	prev := ateamForce
	t.Cleanup(func() { ateamForce = prev })
	ateamForce.car, ateamForce.van, ateamForce.pass = false, false, false
	for label, p := range map[string]*bool{"Coche negro: Michael Night llega en él": &ateamForce.car, "Furgoneta negra: llega el equipo": &ateamForce.van, "Furgoneta negra: pasa por la calle": &ateamForce.pass} {
		r := debugRowNamed(t, g, label)
		if r.page != dbgPgParty {
			t.Errorf("%q is on page %d", label, r.page)
		}
		if r.val() != "NO" {
			t.Errorf("%q starts at %q", label, r.val())
		}
		r.act()
		if !*p || r.val() != "SÍ" {
			t.Errorf("%q does not switch on", label)
		}
		r.act()
	}
}
