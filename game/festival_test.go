package game

import (
	"encoding/json"
	"flag"
	"math"
	"math/rand"
	"strings"
	"testing"
)

// festSet: DEBUG row / flag state for a test, put back afterwards (dbgFest is 1 = "never" in the tests, TestMain).
func festSet(t *testing.T, row int, force string) {
	t.Helper()
	pr, pf, ps, pd := dbgFest, festForce, festSeed, festRng
	t.Cleanup(func() { dbgFest, festForce, festSeed, festRng = pr, pf, ps, pd; festCur = festRun{} })
	dbgFest, festForce, festSeed, festRng = row, force, 4242, nil
}

// festLoad: party idx loaded (1 or 2 players) with the festival id forced (id "" = none).
func festLoad(t *testing.T, idx int, two bool, id string) *Game {
	t.Helper()
	row := 1
	for i, d := range festDefs {
		if d.id == id {
			row = i + 2
		}
	}
	festSet(t, row, "")
	return peLoad(t, idx, two)
}

// festLevels: the indices of the parties that may carry a festival.
func festLevels(t *testing.T, g *Game) []int {
	var out []int
	for i := range levelDefs {
		if g.festEligible(i, levelDefs[i]) {
			out = append(out, i)
		}
	}
	if len(out) < 12 {
		t.Fatalf("only %d parties can carry a festival", len(out))
	}
	return out
}

func TestFestPickChanceAndExclusions(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	n, hit := 40000, 0
	seen := map[string]int{}
	for i := 0; i < n; i++ {
		if d := festPick(r, festChance, true); d != nil {
			hit++
			seen[d.id]++
		}
		if festPick(r, 1, false) != nil { // not eligible: never, whatever the chance
			t.Fatal("an excluded party got a festival")
		}
	}
	if share := float64(hit) / float64(n); math.Abs(share-festChance) > 0.01 {
		t.Errorf("share of festival parties %.3f, want %.2f", share, festChance)
	}
	if len(seen) != len(festDefs) || len(festDefs) < 5 {
		t.Errorf("festivals drawn: %v of %d", seen, len(festDefs))
	}
	for id, c := range seen {
		if f := float64(c) / float64(hit); f < 0.15 || f > 0.25 {
			t.Errorf("%s comes %.2f of the time (uniform is 0.20)", id, f)
		}
	}
	if festChance < 0.15 || festChance > 0.3 {
		t.Errorf("festChance %.2f out of the 20-25%% asked", festChance)
	}
	if festPick(r, 0, true) != nil {
		t.Error("chance 0 must never pick")
	}
}

func TestFestEligibility(t *testing.T) {
	festSet(t, 0, "")
	g := partyGame(t)
	ok := festLevels(t, g)
	in := map[int]bool{}
	for _, i := range ok {
		in[i] = true
		d := levelDefs[i]
		if festExcludedIcons[d.Icon] || bossDefForLevel(i) != nil {
			t.Errorf("level %d (%s) is excluded and eligible", i, d.Title)
		}
	}
	for _, i := range []int{specialJurassic, hellLevelIndex, -1, len(levelDefs)} {
		if g.festEligible(i, levelDefs[0]) {
			t.Errorf("index %d must never carry a festival", i)
		}
	}
	for i, d := range levelDefs { // the final station and every boss party are out
		if d.Icon == "station" && in[i] {
			t.Error("the station carries a festival")
		}
	}
	for _, d := range bossDefs {
		if in[d.levelIdx()] {
			t.Errorf("boss party %d carries a festival", d.levelIdx())
		}
	}
	g.stealth = true
	if g.festEligible(ok[0], levelDefs[ok[0]]) {
		t.Error("the STEALTH mode carries a festival")
	}
	g.stealth = false
	g.fromEditor = true
	if g.festEligible(ok[0], levelDefs[ok[0]]) {
		t.Error("an editor test party carries a festival")
	}
	g.fromEditor = false
	for _, icon := range []string{"maze", "laberinto", "scooter"} { // the parties of the other teams
		d := *levelDefs[ok[0]]
		d.Icon = icon
		if g.festEligible(ok[0], &d) {
			t.Errorf("icon %q carries a festival", icon)
		}
	}
}

func TestFestDoesNotChangeLevelOrProgress(t *testing.T) {
	festSet(t, 1, "")
	g0 := partyGame(t)
	idx := festLevels(t, g0)[0]
	title, n := levelDefs[idx].Title, len(levelDefs)
	g := festLoad(t, idx, false, "")
	base := mustJSON(t, g.progress)
	if g.festID() != "" {
		t.Fatal("festival in the plain party")
	}
	for _, d := range festDefs {
		g = festLoad(t, idx, false, d.id)
		if g.festID() != d.id {
			t.Fatalf("%s did not start (got %q)", d.id, g.festID())
		}
		if g.levelIdx != idx || g.lvl.Def.Title != title || len(levelDefs) != n {
			t.Errorf("%s changed the level: idx %d title %q levels %d", d.id, g.levelIdx, g.lvl.Def.Title, len(levelDefs))
		}
		if got := mustJSON(t, g.progress); got != base {
			t.Errorf("%s changed the progress", d.id)
		}
	}
	// no field of the save knows about festivals: an old save loads the same
	if strings.Contains(strings.ToLower(base), "fest") {
		t.Error("the save has a festival field")
	}
	var p Progress
	if err := json.Unmarshal([]byte(base), &p); err != nil {
		t.Fatal(err)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFestGuestCapAndPeopleUntouched(t *testing.T) {
	festSet(t, 1, "")
	g0 := partyGame(t)
	for _, two := range []bool{false, true} {
		for _, idx := range festLevels(t, g0)[:4] {
			plain := festLoad(t, idx, two, "")
			np, tp := len(plain.guests), plain.total
			for _, d := range festDefs {
				g := festLoad(t, idx, two, d.id)
				if len(g.guests) != np || g.total != tp {
					t.Errorf("%s on level %d (2P=%v): guests %d/%d total %d/%d", d.id, idx, two, len(g.guests), np, g.total, tp)
				}
				if g.total > g.totalCap() {
					t.Errorf("total %d over the cap %d", g.total, g.totalCap())
				}
				for _, gu := range g.guests {
					if f := g.festNow(); f != nil && f.npc != nil && f.npc.cs == gu.cs {
						t.Error("the NPC is a guest")
					}
				}
			}
		}
	}
}

func TestFestCostumesStayInsideTheSprite(t *testing.T) {
	festSet(t, 1, "")
	r := rand.New(rand.NewSource(5))
	var specs []*CharSpec
	for i := 0; i < 50; i++ {
		s := genericSpec(r)
		s.noOverride = true
		specs = append(specs, &s)
	}
	for _, name := range []string{"santa", "dracula", "elvis", "mexican", "cowboy"} {
		if f := presetByName(name); f != nil {
			s := f(rand.New(rand.NewSource(3)))
			s.noOverride = true
			specs = append(specs, &s)
		}
	}
	run := festRun{heads: map[festHeadKey]festHeadBox{}}
	found, total := 0, 0
	for _, d := range festDefs {
		for _, s := range specs {
			cs := &CharSet{Spec: s, cache: nil}
			for _, anim := range []int{AnimIdle, AnimWalk, AnimDance0, AnimWave} {
				for _, dir := range []Dir{DirDown, DirUp, DirLeft, DirRight} {
					hb := run.festHeadOf(cs, anim, dir, 1)
					total++
					if !hb.ok {
						continue
					}
					found++
					if hb.hx < 3 || hb.hx > charW-4 || hb.ht < 1 || hb.ht > 26 {
						t.Fatalf("%s: head out of the sprite %+v (spec %+v anim %d dir %d)", d.id, hb, *s, anim, dir)
					}
					view := vFront
					switch dir {
					case DirUp:
						view = vBack
					case DirLeft, DirRight:
						view = vSide
					}
					area, kept := 0, 0
					for _, rc := range festCostume(d.id, cs, view, 0.3) {
						area += rc.w * rc.h
						if _, _, w, h, ok := festClip(hb.hx+rc.dx, hb.ht+rc.dy, rc.w, rc.h); ok {
							kept += w * h
						}
					}
					if area == 0 {
						t.Fatalf("%s: empty costume", d.id)
					}
					if float64(kept) < 0.75*float64(area) {
						t.Errorf("%s: %.0f%% of the costume leaves the sprite (head %+v)", d.id, 100-100*float64(kept)/float64(area), hb)
					}
				}
			}
		}
	}
	if float64(found) < 0.97*float64(total) {
		t.Errorf("head found in %d of %d frames", found, total)
	}
}

func TestFestWearersAreGuestsAndPlayersOnly(t *testing.T) {
	g := festLoad(t, festLevels(t, partyGame(t))[0], true, "carnaval")
	if !g.festWearer(g.p.cs) || !g.festWearer(g.p2.cs) {
		t.Error("the players must wear the costume")
	}
	if len(g.guests) > 0 && !g.festWearer(g.guests[0].cs) {
		t.Error("the guests must wear the costume")
	}
	if f := g.festNow(); f == nil || g.festWearer(f.npc.cs) {
		t.Error("the NPC wears no costume")
	}
	for _, c := range g.cops {
		if g.festWearer(g.copCSFor(c)) {
			t.Error("a cop wears a costume")
		}
	}
}

// festStand: the player beside the NPC and the festival ticked.
func festStand(g *Game, f *festRun, p *Player, secs float64) {
	for t := 0.0; t < secs; t += 1.0 / 60 {
		p.pos = Vec{f.npc.pos.X + 10, f.npc.pos.Y}
		g.festTick(1.0 / 60)
	}
}

func TestFestGiftsAreCappedAndEnd(t *testing.T) {
	for _, two := range []bool{false, true} {
		for _, d := range festDefs {
			g := festLoad(t, festLevels(t, partyGame(t))[0], two, d.id)
			f := g.festNow()
			pts := g.points
			pl := g.players()
			for sec := 0; sec < 400; sec++ {
				festStand(g, f, pl[0], 1)
				for i := range f.imp {
					if f.imp[i] > festImpMax+1e-9 {
						t.Fatalf("%s: impunity %.1f over the cap %.1f", d.id, f.imp[i], festImpMax)
					}
				}
			}
			if f.gifts[0] != festGiftMax {
				t.Errorf("%s: %d gifts in 400 s, want exactly the cap %d", d.id, f.gifts[0], festGiftMax)
			}
			if two && f.gifts[1] != 0 {
				t.Errorf("%s: player 2 got a gift without being there", d.id)
			}
			if gain := g.points - pts; gain > festGiftMax*60+festGiftMax*30 {
				t.Errorf("%s: %d points of gifts", d.id, gain)
			}
			// the impunity ends by itself
			f.imp[0] = festImpMax
			g.p.pos = Vec{5, 5}
			for i := 0; i < int((festImpMax+1)*60); i++ {
				g.festTick(1.0 / 60)
			}
			if f.imp[0] != 0 || g.festHides(g.p.pos) {
				t.Errorf("%s: the impunity did not end", d.id)
			}
		}
	}
}

func TestFestImpunityHidesOnlyTheOneWithIt(t *testing.T) {
	g := festLoad(t, festLevels(t, partyGame(t))[0], true, "navidad")
	f := g.festNow()
	g.p.pos, g.p2.pos = Vec{100, 100}, Vec{300, 300}
	if g.festHides(g.p.pos) || g.festHides(g.p2.pos) {
		t.Fatal("hidden without a gift")
	}
	f.imp[g.playerIndex(g.p2)] = 3
	if g.festHides(g.p.pos) || !g.festHides(g.p2.pos) {
		t.Error("only the player with impunity is hidden")
	}
	if g.sees(Vec{g.p2.pos.X - 20, g.p2.pos.Y}, DirRight, g.p2.pos, 200, 0) {
		t.Error("a guest saw the player under impunity")
	}
	f.imp[g.playerIndex(g.p2)] = 0
	if g.festHides(g.p2.pos) {
		t.Error("still hidden after the end")
	}
}

func TestFestNPCWalksOnFreeGround(t *testing.T) {
	for _, idx := range festLevels(t, partyGame(t))[:6] {
		g := festLoad(t, idx, false, "halloween")
		f := g.festNow()
		start := f.npc.pos
		g.p.pos = Vec{-500, -500} // far: nobody near the NPC
		moved := 0.0
		for i := 0; i < 120*60; i++ {
			g.festTick(1.0 / 60)
			if !twistFree(g.lvl, f.npc.pos) {
				t.Fatalf("level %d: the NPC stands in a solid at %v", idx, f.npc.pos)
			}
			if p := f.npc.pos; p.X < 260 && p.Y < 175 || p.X > 780 && p.Y < 115 {
				t.Fatalf("level %d: the NPC (and its tag) goes under the HUD at %v", idx, p)
			}
			moved = math.Max(moved, dist(start, f.npc.pos))
		}
		if moved < 20 {
			t.Errorf("level %d: the NPC never walked (%.0f px)", idx, moved)
		}
	}
}

func TestFestDecorPlacement(t *testing.T) {
	for _, d := range festDefs {
		for _, idx := range festLevels(t, partyGame(t))[:8] {
			g := festLoad(t, idx, false, d.id)
			f := g.festNow()
			if len(f.decor) < 3 {
				t.Errorf("%s level %d: only %d pieces", d.id, idx, len(f.decor))
			}
			for i, a := range f.decor {
				if !twistFree(g.lvl, a.pos) || festBlocked(g.lvl.Def, a.pos) || dist(a.pos, g.lvl.Def.Start) < festDecorStart {
					t.Errorf("%s level %d: piece %d badly placed at %v", d.id, idx, i, a.pos)
				}
				for _, b := range f.decor[i+1:] {
					if dist(a.pos, b.pos) < festDecorGap {
						t.Errorf("%s level %d: two pieces %.0f px apart", d.id, idx, dist(a.pos, b.pos))
					}
				}
			}
		}
	}
}

func TestFestTextsSpanishAndEnglish(t *testing.T) {
	snapshotLang(t)
	names := map[string]bool{}
	for _, d := range festDefs {
		names[d.npc] = true
	}
	var es []string
	for _, d := range festDefs {
		es = append(es, d.msg, d.hello, festBye[d.id], festTitle(d.id))
	}
	es = append(es, "+20 caramelos", "+40 caramelos", "+60 caramelos", "¡Impunidad!", "¡Disfraz! +30", "Festividad (próxima partida)", "al azar", "ninguna")
	for _, s := range es {
		uiLang, gameLang = "en", "en"
		en := tr(s)
		if en == s && s != "Halloween" {
			t.Errorf("no English for %q", s)
		}
		if strings.ContainsAny(en, "¡¿ñáéíóú") && !names[s] {
			t.Errorf("Spanish left in %q -> %q", s, en)
		}
		uiLang, gameLang = "es", "es"
		if tr(s) != s {
			t.Errorf("Spanish changed: %q -> %q", s, tr(s))
		}
	}
	uiLang, gameLang = "en", "en"
	for n := range names { // proper names are never translated
		if tr(n) != n {
			t.Errorf("name %q translated to %q", n, tr(n))
		}
	}
	for _, d := range festDefs { // a trademark or real name would be one letter off: none of these is one
		for _, bad := range []string{"Papá Noel", "Santa Claus", "Cupido"} {
			if d.npc == bad {
				t.Errorf("name %q must change a letter", bad)
			}
		}
	}
}

// the banner and the bubbles: whole scales, centred by the ink, inside the 16 px margin, in both languages
func TestFestTextCentredAndCrisp(t *testing.T) {
	snapshotLang(t)
	g := auditGame(t)
	for _, lang := range []string{"es", "en"} {
		uiLang, gameLang = lang, lang
		for _, d := range festDefs {
			for _, s := range []string{d.msg, d.hello, festBye[d.id], d.npc} {
				w, h := g.bubbleFor(s, 2, 12, 6, true)
				if w != math.Round(w) || h != math.Round(h) {
					t.Errorf("%s %q: box %vx%v is not whole", lang, s, w, h)
				}
				if w > screenW-32 {
					t.Errorf("%s %q: banner %v px wide leaves no 16 px margin", lang, s, w)
				}
				for _, cx := range []float64{0, 30, screenW / 2, screenW - 5, screenW + 50} { // wherever the NPC stands
					x, y, bw, bh := g.festBox(s, cx, 40)
					if x < 16 || y < 16 || x+bw > screenW-16 || x != math.Round(x) || y != math.Round(y) || bh <= 0 {
						t.Errorf("%s %q at %v: box (%v,%v,%v,%v) breaks the margin", lang, s, cx, x, y, bw, bh)
					}
				}
			}
		}
	}
}

func TestFestFlagAndDebugRow(t *testing.T) {
	if flag.Lookup("festival") == nil {
		t.Error("no -festival flag")
	}
	festSet(t, 0, "")
	seen := map[string]bool{}
	for v := 0; v <= len(festDefs)+1; v++ {
		dbgFest = v
		seen[festDbgName()] = true
	}
	if len(seen) != len(festDefs)+2 {
		t.Errorf("DEBUG row values: %v", seen)
	}
	// forcing never reaches an excluded party
	g := partyGame(t)
	dbgFest = 2
	g.levelIdx = specialJurassic
	if g.festEligible(specialJurassic, levelDefs[0]) {
		t.Error("the island took a festival")
	}
}

func TestFestRandomRollIsOwnDice(t *testing.T) {
	festSet(t, 0, "")
	g := partyGame(t)
	idx := festLevels(t, g)[0]
	g.rng = rand.New(rand.NewSource(9))
	a := g.rng.Int63()
	g.rng = rand.New(rand.NewSource(9))
	festSeed, festRng = 77, nil
	g.levelIdx = idx
	g.lvl = buildLevel(levelDefs[idx])
	for i := 0; i < 50; i++ {
		g.festReset()
	}
	if b := g.rng.Int63(); a != b {
		t.Error("the festival roll consumed g.rng")
	}
}
