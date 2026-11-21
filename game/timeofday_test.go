package game

import (
	"image/color"
	"math"
	"math/rand"
	"testing"
)

// todGame: a campaign party (by icon) loaded with the time of day forced by -timeofday (kind "" = the dice).
func todGame(t *testing.T, icon, kind string) *Game {
	pd, pr, ps := dbgTimeOfDay, todRng, todSeed
	t.Cleanup(func() { dbgTimeOfDay, todRng, todSeed = pd, pr, ps })
	dbgTimeOfDay = kind
	return weatherGame(t, false, icon)
}

// One die per party; about half the parties of the list keep their time, the rest split between the other two;
// never a change outside the list, in stealth, in the RETO DE HOY or out of the campaign.
func TestTimeOfDaySelection(t *testing.T) {
	for _, c := range []struct {
		icon      string
		nativeDay bool
	}{{"festival", false}, {"italy", true}} {
		r := rand.New(rand.NewSource(11))
		cnt := map[todKind]int{}
		const n = 6000
		for i := 0; i < n; i++ {
			cnt[todPlanFor(r, c.icon, c.nativeDay, true, false, false)]++
		}
		native := todNight
		if c.nativeDay {
			native = todDay
		}
		for _, k := range []todKind{todDay, todDusk, todNight} {
			want := (1 - todNativeP) / 2
			if k == native {
				want = todNativeP
			}
			if got := float64(cnt[k]) / n; math.Abs(got-want) > 0.03 {
				t.Errorf("%s: %s in %.2f of the parties, want %.2f", c.icon, todName(k), got, want)
			}
		}
	}
	r0 := rand.New(rand.NewSource(9))
	for i := 0; i < 2000; i++ {
		if todPlanFor(r0, "ranch", true, true, false, false) == todNight {
			t.Fatal("BARCELONA (sunny painted sky) played at night")
		}
	}
	// the same number of dice whatever the party: the sequence moves the same way
	a, b := rand.New(rand.NewSource(5)), rand.New(rand.NewSource(5))
	for i := 0; i < 50; i++ {
		todPlanFor(a, "festival", false, true, false, false)
		todPlanFor(b, "casino", false, false, true, true)
	}
	if a.Int63() != b.Int63() {
		t.Error("todPlanFor draws a different number of dice for different parties")
	}
	r := rand.New(rand.NewSource(3))
	for i := 0; i < 500; i++ {
		for _, x := range []struct {
			icon                      string
			day, camp, stealth, daily bool
		}{{"casino", false, true, false, false}, {"station", false, true, false, false}, {"jurassic", true, true, false, false},
			{"festival", false, true, true, false}, {"festival", false, true, false, true}, {"italy", true, false, false, false}} {
			k := todPlanFor(r, x.icon, x.day, x.camp, x.stealth, x.daily)
			if (k == todDay) != x.day || k == todDusk {
				t.Fatalf("%+v got %s: must keep its own time", x, todName(k))
			}
		}
	}
}

// The list is open air and in the campaign; interiors, nights painted in the art, the pirate ship, the station
// and the island are never in it, and -timeofday does not change them either.
func TestTimeOfDayExcludedLevels(t *testing.T) {
	layerGame(t, false)
	for icon := range todLevels {
		i := campaignIdx(icon)
		if i < 0 || campaignLevels[i].retired {
			t.Errorf("%q is not a playable campaign party", icon)
			continue
		}
		d := levelDefs[i]
		if d.Sky != "none" || indoorShare(d) > 0.35 || d.Shape != nil {
			t.Errorf("%q is not an open-air party with no painted sky (sky %q, indoor %.2f)", icon, d.Sky, indoorShare(d))
		}
	}
	for _, no := range []string{"house", "beach", "neon", "eiffel", "boat", "disco", "grave", "cinema", "casino", "train",
		"hockey", "disco70", "roof", "pirate", "station", "jurassic"} {
		if todLevels[no] {
			t.Errorf("%q must keep its own time of day", no)
		}
	}
	for _, icon := range []string{"casino", "beach", "grave", "pirate", "station"} {
		for _, k := range []string{"day", "dusk", "night"} {
			g := todGame(t, icon, k)
			if g.todChanged() {
				t.Errorf("%s: -timeofday %s changed an excluded party", icon, k)
			}
		}
	}
	// with the dice on (todInTests), loading the same party gives different times; an excluded one never changes
	pi := todInTests
	t.Cleanup(func() { todInTests = pi })
	todInTests = true
	g := todGame(t, "festival", "")
	todRng, todSeed = nil, 77
	seen := map[todKind]bool{}
	for i := 0; i < 16; i++ {
		g.loadLevel(campaignIdx("festival"))
		seen[g.todNow()] = true
		g.loadLevel(campaignIdx("casino"))
		if g.todChanged() {
			t.Fatal("the dice changed the CASINO")
		}
	}
	if len(seen) < 3 {
		t.Errorf("16 FESTIVAL parties only saw %d times of day", len(seen))
	}
	todInTests = pi
	for _, icon := range []string{"festival", "italy"} {
		for _, k := range []string{"day", "dusk", "night"} {
			if g := todGame(t, icon, k); todName(g.todNow()) != k {
				t.Errorf("%s: -timeofday %s gave %s", icon, k, todName(g.todNow()))
			}
		}
	}
}

// "Que se vea bien el nivel": the night of a day party has the same alpha limit as every night (nightWash: <= 112)
// and is no darker than the darkest night party of the list; the dusk is a soft warm wash, lighter than the night and
// warmer than the day. A party that keeps its time is painted exactly as before.
func TestTimeOfDayKeepsTheLevelVisible(t *testing.T) {
	layerGame(t, false)
	lumOf := func(d *LevelDef, k todKind) (float64, float64, float64) {
		rl, rw := rawLook(d)
		native := todNativeOf(d)
		switch {
		case k == todNight && native == todNight:
			base, a := nightWash(d, 0)
			l, w := washLum(rl, rw, base, a/255)
			return l, w, a
		case k == todNight:
			base, a := nightWash(&LevelDef{Tint: todNightTnt}, 0)
			l, w := washLum(rl, rw, base, a/255)
			return l, w, a
		case k == todDusk:
			l, w := washLum(rl, rw, todDuskCol, todDuskA)
			return l, w, 255 * todDuskA
		}
		tt := d.Tint
		if native != todDay {
			tt = todDayTint
		}
		a := float64(tt.A) * 0.75 / 255
		c := color.RGBA{tt.R, tt.G, tt.B, 255}
		l, w := washLum(rl, rw, c, a)
		return l, w, a * 255
	}
	darkest := 1e9
	for icon := range todLevels {
		if d := levelDefs[campaignIdx(icon)]; !d.Day {
			l, _, _ := lumOf(d, todNight)
			darkest = math.Min(darkest, l)
		}
	}
	for icon := range todLevels {
		d := levelDefs[campaignIdx(icon)]
		ln, _, an := lumOf(d, todNight)
		ld, wd, _ := lumOf(d, todDusk)
		ly, wy, _ := lumOf(d, todDay)
		t.Logf("%-12s day %.1f  dusk %.1f  night %.1f (alpha %.0f)", icon, ly, ld, ln, an)
		if an > 112 {
			t.Errorf("%s: the night layer goes past the night limit (%.0f > 112)", icon, an)
		}
		if ln < darkest*0.97 {
			t.Errorf("%s: its night (%.1f) is darker than the darkest night party (%.1f)", icon, ln, darkest)
		}
		if !(ld > ln && ld < ly) {
			t.Errorf("%s: the dusk is not between night and day (%.1f / %.1f / %.1f)", icon, ln, ld, ly)
		}
		if ld < ly*0.7 {
			t.Errorf("%s: the dusk darkens too much (%.0f %% of the day)", icon, 100*ld/ly)
		}
		if wd <= wy {
			t.Errorf("%s: the dusk is not warmer than the day (R-B %.1f vs %.1f)", icon, wd, wy)
		}
	}
	// unchanged parties: the very same wash as before the time of day existed
	for _, icon := range []string{"festival", "italy", "casino"} {
		g := todGame(t, icon, "")
		g.tod = todState{lvl: g.lvl, kind: todNativeOf(g.lvl.Def), native: todNativeOf(g.lvl.Def)}
		d := g.lvl.Def
		if d.Day {
			tt := d.Tint
			want := color.RGBA{uint8(float64(tt.R) * 0.75), uint8(float64(tt.G) * 0.75), uint8(float64(tt.B) * 0.75), uint8(float64(tt.A) * 0.75)}
			if !g.todDayLook() || g.todDayWash() != want {
				t.Errorf("%s: the day wash changed", icon)
			}
		} else {
			b0, a0 := nightWash(d, g.dawnE())
			b1, a1 := g.todNightWash()
			if g.todDayLook() || b0 != b1 || a0 != a1 || len(g.todExtraLights()) != 0 {
				t.Errorf("%s: the night layer changed", icon)
			}
		}
	}
	// a day party played at night lights its DJ booth and dance floor
	if g := todGame(t, "italy", "night"); len(g.todExtraLights()) == 0 || g.todDayLook() {
		t.Error("ITALIA at night has no local lights or no night layer")
	}
}

// The torch guard only comes to a party played at night; the dawn only to a night; the sight is the same.
func TestTimeOfDayTorchOnlyAtNight(t *testing.T) {
	var ev *partyEvent
	for _, e := range partyEvents() {
		if e.ID == "linterna" {
			ev = e
		}
	}
	if ev == nil {
		t.Fatal("no torch guard event")
	}
	dd := dbgDawn
	t.Cleanup(func() { dbgDawn = dd })
	for _, k := range []string{"day", "dusk", "night"} {
		g := todGame(t, "skate", k) // (v1.7.0: the funfair was retired)
		tr := partyTraitsOf(g.lvl.Def, g.levelIdx)
		el := ev.Eligible(g, tr)
		st := flashStart(g, &partyAct{})
		if night := k == "night"; el != night || (st && !night) {
			t.Errorf("skate %s: torch eligible %v start %v", k, el, st)
		}
		sight := g.blackoutSight()
		if sight != 1 {
			t.Errorf("skate %s: the sight changed (%.2f)", k, sight)
		}
		dbgDawn = 40
		g.weatherLevelReset()
		g.updateWeather(0.1)
		if e := g.dawnE(); (e > 0) != (k == "night") {
			t.Errorf("skate %s: dawn %.2f", k, e)
		}
		dbgDawn = -1
	}
	// a day party forced to night never gets a torch guard (not in flashIcons) nor a dawn
	g := todGame(t, "italy", "night")
	if ev.Eligible(g, partyTraitsOf(g.lvl.Def, g.levelIdx)) {
		t.Error("ITALIA at night got the torch guard")
	}
	dbgDawn = 40
	g.weatherLevelReset()
	g.updateWeather(0.1)
	if g.dawnE() > 0 {
		t.Error("a day party at night got a dawn")
	}
}
