package game

import (
	"fmt"
	"math/rand"
	"os"
	"testing"
)

// The props that only the ESTACIÓN ESPACIAL uses (space_props2.go, space_props3.go): their size, footprint, use and
// flags, and the pixel hash of every variant (a drawing change must be deliberate: update the hash).
type stationPropSpec struct {
	w, h, vars  int
	fw, fh      float64
	useKind     string
	hide, lit   bool
	phone, tech bool
}

var stationPropSpecs = map[string]stationPropSpec{
	"slocker":    {28, 46, 2, 26, 10, "", true, false, false, false},
	"sconsole":   {40, 34, 2, 38, 10, "", false, false, false, false},
	"sbeacon":    {12, 52, 1, 6, 4, "", false, true, false, false},
	"shydro":     {16, 30, 1, 10, 6, "", false, false, false, false},
	"sbench":     {48, 26, 3, 46, 12, "lounge", false, false, false, false},
	"scrate":     {22, 40, 2, 22, 8, "", false, false, false, false},
	"sphone":     {24, 46, 1, 16, 8, "", false, false, true, false},
	"smonitor":   {30, 32, 1, 24, 8, "lounge", false, false, false, false},
	"stable":     {34, 26, 1, 26, 9, "", false, false, false, false},
	"schair":     {18, 26, 2, 14, 6, "lounge", false, false, false, false},
	"stechphone": {24, 46, 1, 16, 8, "", false, false, false, true},
}

var stationPropHashes = map[string][]string{
	"sbeacon":    {"04c6cff977b3da12"},
	"sbench":     {"ff18279a6be45c39", "a0f9b7f15f116bad", "ada6934f4e01d6ae"},
	"schair":     {"a297e701f14f68c6", "df668303c7e73bf4"},
	"sconsole":   {"8d17ea2675ce3be3", "ce0d12194fa2aade"},
	"scrate":     {"f69ed4302ef1a1e9", "63b6ecc9ef1decd3"},
	"shydro":     {"7798eb8cb704fe2d"},
	"slocker":    {"d16d7a2fe441620c", "7839a2f389bc66d2"},
	"smonitor":   {"531cdf6b74b86939"},
	"sphone":     {"26feb676b5e66da3"},
	"stable":     {"4eefef510a0abc15"},
	"stechphone": {"81b4c3c8474078f0"},
}

func TestStationPropsKeepSpec(t *testing.T) {
	for n, s := range stationPropSpecs {
		k := propKinds[n]
		if k == nil {
			t.Fatalf("%s: missing", n)
		}
		vars := k.Vars
		if vars == 0 {
			vars = 1
		}
		if k.W != s.w || k.H != s.h || vars != s.vars || k.FW != s.fw || k.FH != s.fh || k.UseKind != s.useKind ||
			k.Hide != s.hide || k.Light != s.lit || k.Phone != s.phone || k.TechPhone != s.tech || k.NoSolid {
			t.Errorf("%s: %dx%d foot %vx%v vars %d use %q hide %v light %v phone %v tech %v changed", n, k.W, k.H, k.FW, k.FH, vars, k.UseKind, k.Hide, k.Light, k.Phone, k.TechPhone)
		}
		seen := map[string]bool{}
		for v := 0; v < s.vars; v++ {
			b := stylizeSprite(renderPropSprite(n, k, v))
			if b.w != s.w+2 || b.h != s.h+2 {
				t.Errorf("%s %d: sprite %dx%d", n, v, b.w, b.h)
			}
			op, steel, yel := 0, 0, 0
			for i := 0; i+3 < len(b.p); i += 4 {
				if b.p[i+3] <= 40 {
					continue
				}
				op++
				r, g, bl := int(b.p[i]), int(b.p[i+1]), int(b.p[i+2])
				if bl >= r && bl >= g-8 { // blue-grey metal
					steel++
				}
				if r > 150 && g > 120 && bl < 90 { // yellow paint
					yel++
				}
			}
			if op*100 < s.w*s.h*25 {
				t.Errorf("%s %d: only %d opaque pixels", n, v, op)
			}
			if n == "stechphone" && yel < 40 {
				t.Errorf("stechphone must stay YELLOW like the handset of phone_art.go (yellow pixels %d)", yel)
			}
			if n != "stechphone" && n != "sphone" && steel*100 < op*30 {
				t.Errorf("%s %d: not metal-looking (%d blue-grey of %d)", n, v, steel, op)
			}
			h := furnPixHash(b)
			if os.Getenv("STATION_HASH") != "" {
				fmt.Printf("HASH %s %d %s\n", n, v, h)
			} else if want := stationPropHashes[n]; len(want) > v && want[v] != h {
				t.Errorf("%s %d: drawing changed (hash %s, pinned %s)", n, v, h, want[v])
			}
			if seen[h] {
				t.Errorf("%s %d: same picture as another variant", n, v)
			}
			seen[h] = true
		}
	}
	// the yellow rule of the phone art: the handset of the technicians' booth is the yellow tint
	if phoneTintOf[phoneYellow].B != 0xf0c820 {
		t.Error("phone art yellow changed")
	}
}

// the steel twins are used only in the station
func TestStationVariantsOnlyInStation(t *testing.T) {
	st := buildLevel(genStation(rand.New(rand.NewSource(3))))
	for _, n := range []string{"chair", "techphone", "table"} {
		if got := st.spaceVariant(n); got == n {
			t.Errorf("station keeps %s", n)
		}
	}
	for i, def := range builtinLevels() {
		if def.Sky == "space" {
			continue
		}
		l := &Level{Def: def}
		for _, n := range []string{"chair", "techphone", "table"} {
			if got := l.spaceVariant(n); got != n {
				t.Errorf("level %d (%s) uses %s for %s", i, def.Title, got, n)
			}
		}
		for _, f := range def.Floors {
			if f.Kind == "spanel" || f.Kind == "sgrate" {
				t.Errorf("level %d (%s) shares the station floor", i, def.Title)
			}
		}
	}
}

// no household thing in the station (counting what the game adds on load), everything reachable, nothing overlapping
func TestStationOnlySpaceThings(t *testing.T) {
	domestic := map[string]bool{"closet": true, "bookshelf": true, "shelf": true, "sofa": true, "couch": true, "armchair": true,
		"fridge": true, "tv": true, "bed": true, "lamp": true, "plant": true, "table": true, "chair": true, "stool": true,
		"counter": true, "phone": true, "techphone": true, "fireplace": true, "cafetable": true, "clothtable": true, "longtable": true}
	for seed := int64(1); seed <= 6; seed++ {
		def := genStation(rand.New(rand.NewSource(seed)))
		l := buildLevel(def)
		have := map[string]int{}
		for _, p := range l.Props {
			have[p.Name]++
			if domestic[p.Name] {
				t.Errorf("seed %d: household prop %q in the station", seed, p.Name)
			}
		}
		for _, n := range []string{"slocker", "sconsole", "sbeacon", "shydro", "sbench", "scrate", "stable", "stechphone"} {
			if have[n] == 0 {
				t.Errorf("seed %d: the station lacks %s", seed, n)
			}
		}
		if have["schair"] < 2 {
			t.Errorf("seed %d: %d steel chairs", seed, have["schair"])
		}
		if have["stechphone"] != 1 {
			t.Errorf("seed %d: %d technicians' booths", seed, have["stechphone"])
		}
		for _, o := range levelOverlaps(l) {
			t.Errorf("seed %d: overlap %s", seed, o)
		}
		for _, p := range l.Props {
			k := p.K
			if k.NoSolid || (!k.Phone && !k.TechPhone && !k.Hide && k.UseKind == "" && !k.Light && p.Name != "stable" && p.Name != "scrate" && p.Name != "sconsole") {
				continue
			}
			if l.Path(def.Start, Vec{p.X, p.Y + 14}) == nil {
				t.Errorf("seed %d: %s at (%.0f,%.0f) unreachable", seed, p.Name, p.X, p.Y)
			}
		}
	}
}

// the station floors exist and are dark enough for the characters to stand out
func TestStationFloors(t *testing.T) {
	for _, k := range []string{"spanel", "sgrate"} {
		for v := 0; v < 3; v++ {
			b := stylizeFloor(k, genFloor(k, v))
			sum, n := 0, 0
			for i := 0; i+3 < len(b.p); i += 4 {
				sum += int(b.p[i]) + int(b.p[i+1]) + int(b.p[i+2])
				n++
			}
			if avg := sum / (3 * n); avg > 110 || avg < 20 {
				t.Errorf("%s %d: mean brightness %d", k, v, avg)
			}
		}
	}
	def := genStation(rand.New(rand.NewSource(3)))
	for _, f := range def.Floors {
		switch f.Kind {
		case "white", "concrete", "tile", "carpet":
			t.Errorf("station floor %s", f.Kind)
		}
	}
}

// v1.9.1: the station must always have its two places to poison (the punch of the generator, near the DJ, plus
// one more far from it), and the punch is the one the generator placed (a punch just outside poisonNearDJ was
// thrown away and left the station with a single place).
func TestStationHasTwoPoisonSpots(t *testing.T) {
	for _, seed := range []int64{239, 1, 7, 29} {
		d := genNamed("station", seed, "")
		if d == nil {
			t.Fatalf("station seed %d: the generator was discarded by genValidate", seed)
		}
		l := buildLevel(d)
		ps := l.poisonProps()
		if len(ps) < poisonSpotsN {
			t.Fatalf("station seed %d: %d places to poison, want %d", seed, len(ps), poisonSpotsN)
		}
		if dd := dist(Vec{ps[0].X, ps[0].Y}, Vec{ps[1].X, ps[1].Y}); dd < poisonApart {
			t.Errorf("station seed %d: the two places are only %.0f px apart (want >= %.0f)", seed, dd, poisonApart)
		}
		punch := false
		for _, p := range ps {
			if p.Name == "punch" && dist(Vec{p.X, p.Y}, l.djSpot()) <= poisonNearDJ {
				punch = true
			}
		}
		if !punch {
			t.Errorf("station seed %d: the generator's punch is not one of the places, near the DJ", seed)
		}
	}
}
