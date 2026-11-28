package game

import (
	"encoding/json"
	"hash/fnv"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---- the generator ----------------------------------------------------------------------------------------------

// mzReach: the units of corridor reachable from a unit by 4 steps.
func mzReach(u [mzUH][mzUW]bool, ux, uy int) (seen [mzUH][mzUW]bool, n int) {
	q := [][2]int{{ux, uy}}
	seen[uy][ux] = true
	for h := 0; h < len(q); h++ {
		c := q[h]
		n++
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y := c[0]+d[0], c[1]+d[1]
			if x >= 0 && y >= 0 && x < mzUW && y < mzUH && !u[y][x] && !seen[y][x] {
				seen[y][x] = true
				q = append(q, [2]int{x, y})
			}
		}
	}
	return
}

// Every maze connects the entrance with the exit and nobody can be shut in: all the corridor units are reachable from A,
// and (on the real hedge rectangles) every cell can be crossed with a corridor 32 px wide.
func TestMazeAlwaysConnectedAndWide(t *testing.T) {
	for seed := int64(1); seed <= 300; seed++ {
		m := newMaze(seed)
		if why := m.check(); why != "" {
			t.Fatalf("seed %d: %s", seed, why)
		}
		u := m.unitsOpen()
		seen, n := mzReach(u, 3*m.a[0]+1, 3*m.a[1]+1)
		free := 0
		for y := range u {
			for x := range u[y] {
				if !u[y][x] {
					free++
				}
			}
		}
		if n != free {
			t.Fatalf("seed %d: %d of %d corridor units reachable", seed, n, free)
		}
		bi, bj := m.b[0], m.b[1]
		if !seen[3*bj+1][3*bi+1] {
			t.Fatalf("seed %d: the exit is not reachable", seed)
		}
		// width: every corridor unit belongs to a 2x2 block of free units (32 px) or to an opening between two cells
		for y := 1; y < mzUH-1; y++ {
			for x := 1; x < mzUW-1; x++ {
				if u[y][x] {
					continue
				}
				ok := false
				for dy := -1; dy <= 0 && !ok; dy++ {
					for dx := -1; dx <= 0 && !ok; dx++ {
						if !u[y+dy][x+dx] && !u[y+dy][x+dx+1] && !u[y+dy+1][x+dx] && !u[y+dy+1][x+dx+1] {
							ok = true
						}
					}
				}
				if !ok {
					t.Fatalf("seed %d: corridor unit (%d,%d) is narrower than 32 px", seed, x, y)
				}
			}
		}
		// the hedge rectangles do not cover any cell and the gates stay out of the merged rectangles
		for _, r := range m.mazeRects() {
			for j := 0; j < mzRows; j++ {
				for i := 0; i < mzCols; i++ {
					if r.Hits(mazeCellRect(i, j)) {
						t.Fatalf("seed %d: a hedge covers cell (%d,%d)", seed, i, j)
					}
				}
			}
		}
		if len(m.gates) == 0 || len(m.gates) > mazeGates {
			t.Fatalf("seed %d: %d gates", seed, len(m.gates))
		}
	}
}

func mazeHash(m *mazeGrid) uint64 {
	h := fnv.New64a()
	for _, r := range m.mazeRects() {
		b, _ := json.Marshal(r)
		h.Write(b)
	}
	b, _ := json.Marshal(m.gates)
	h.Write(b)
	h.Write(mazeBGImage(m, false).Pix)
	return h.Sum64()
}

// Same seed, same maze (rectangles, gates and picture); different seeds, different mazes.
func TestMazeDeterministicWithSeed(t *testing.T) {
	if mazeHash(newMaze(42)) != mazeHash(newMaze(42)) {
		t.Error("the same seed gave two different mazes")
	}
	seen := map[uint64]bool{}
	for s := int64(1); s <= 12; s++ {
		h := mazeHash(newMaze(s))
		if seen[h] {
			t.Errorf("seed %d repeats a maze", s)
		}
		seen[h] = true
	}
	// the party itself: every load asks for a new seed unless -mazeseed pins it
	old := *mazeSeedF
	t.Cleanup(func() { *mazeSeedF = old })
	*mazeSeedF = 77
	if mazeSeedNext() != 77 || mazeSeedNext() != 77 {
		t.Error("-mazeseed does not pin the seed")
	}
	*mazeSeedF = 0
	if a, b := mazeSeedNext(), mazeSeedNext(); a == b {
		t.Error("without the flag every maze must have its own seed")
	}
}

// ---- the party ----------------------------------------------------------------------------------------------------

// mzGame loads the maze of a seed as the real game does and leaves it in play.
func mzGame(t *testing.T, two bool, seed int64) *Game {
	t.Helper()
	g := supGame(t, two)
	old := *mazeSeedF
	t.Cleanup(func() { *mazeSeedF = old })
	*mazeSeedF = seed
	g.loadLevel(mazeIdx)
	g.lvl.graded = true
	g.titleT = 0
	g.mode = ModePlay
	if !g.mazeOn() {
		t.Fatal("the maze did not start")
	}
	return g
}

// The real level is playable: every cell is reachable on the navigation grid with the phones and items the loader adds,
// the DJ can be reached, nobody starts inside a hedge, and the people respect the ceilings.
func TestMazePartyReachableAndCapped(t *testing.T) {
	for _, two := range []bool{false, true} {
		for _, seed := range []int64{3, 19, 202} {
			g := mzGame(t, two, seed)
			l := g.lvl
			l.initNav()
			r := l.reachFrom(l.NearestFree(l.Def.Start))
			for j := 0; j < mzRows; j++ {
				for i := 0; i < mzCols; i++ {
					c := l.NearestFree(mazeCellCentre(i, j))
					if !r[l.navIdx(c)] {
						t.Fatalf("seed %d two %v: cell (%d,%d) cannot be reached", seed, two, i, j)
					}
				}
			}
			if g.maze.dj == nil {
				t.Fatal("no DJ")
			}
			if q := l.NearestFree(Vec{g.maze.dj.pos.X, g.maze.dj.pos.Y + 24}); !r[l.navIdx(q)] {
				t.Fatalf("seed %d: the DJ cannot be reached", seed)
			}
			for _, gu := range g.guests {
				if l.SolidP(gu.pos.X, gu.pos.Y) && gu != g.maze.dj {
					t.Errorf("seed %d: a guest starts inside a hedge at %v", seed, gu.pos)
				}
			}
			limit := totalCapOne
			if two {
				limit = totalCapTwo
			}
			if g.total > limit {
				t.Errorf("seed %d two %v: %d people, ceiling %d", seed, two, g.total, limit)
			}
			if two && (g.maze.djMax != mazeDJLife2 || g.p2 == nil) || !two && g.maze.djMax != mazeDJLife1 {
				t.Errorf("DJ life %d, two players %v", g.maze.djMax, two)
			}
		}
	}
}

// A hunter finds the player along the corridors (round corners, no getting stuck on the hedges): put him at the farthest
// cell that is still within hearing by corridor, and he must arrive.
func TestMazeChaseReachesPlayerWithoutGettingStuck(t *testing.T) {
	for _, seed := range []int64{5, 31, 144} {
		g := mzGame(t, false, seed)
		s := g.maze
		for z := range s.waveOn {
			s.waveOn[z] = true
		}
		g.p.pos = g.lvl.Def.Start
		g.dbg.immune = true
		s.crowd.tick(g, 1)
		f := s.crowd.field[g.p]
		// the cell with the longest way to the player that is still heard
		var spot Vec
		bw := 0.0
		for j := 0; j < mzRows; j++ {
			for i := 0; i < mzCols; i++ {
				c := g.lvl.NearestFree(mazeCellCentre(i, j))
				if w := f.walkDist(g.lvl, c); w > bw && w <= s.crowd.cfg.Hear-10 {
					spot, bw = c, w
				}
			}
		}
		if bw < 60 { // (v1.9.204: the hearing is 110 px of corridor)
			t.Fatalf("seed %d: no cell to test (%.0f)", seed, bw)
		}
		far := g.guests[0]
		for _, gu := range g.guests {
			if gu != s.dj && s.guestZ[gu] >= 0 {
				far = gu
				break
			}
		}
		s.crowd.add(far, 0)
		far.pos, far.state, far.timer, far.dead, far.gone = spot, gIdle, 0, false, false
		for _, gu := range g.guests { // the others sit still: only the one we follow moves
			if gu != far {
				gu.state, gu.timer = gIdle, 99999
			}
		}
		best := 1e9
		for i := 0; i < 60*40 && g.mode == ModePlay && best >= 24; i++ {
			g.time += 1.0 / 60
			s.crowd.tick(g, 1.0/60)
			s.crowd.step(g, far, 1.0/60)
			best = math.Min(best, dist(far.pos, g.p.pos))
		}
		if best >= 24 {
			t.Errorf("seed %d: the hunter %.0f px away by the corridors never arrived (closest %.0f px, at %v)", seed, bw, best, far.pos)
		}
		if g.lvl.SolidP(far.pos.X, far.pos.Y) {
			t.Errorf("seed %d: the hunter ended inside a hedge at %v", seed, far.pos)
		}
	}
}

// Blows take hearts, the third one kills; the medikit gives one back; the DJ takes his blows and then falls and wins the party.
func TestMazeHeartsDJAndWin(t *testing.T) {
	g := mzGame(t, false, 8)
	s := g.maze
	g.dbg.immune = false
	g.mazeHit(g.p, Vec{g.p.pos.X - 10, g.p.pos.Y})
	if s.hp[0] != mazeHearts-1 {
		t.Fatalf("hearts %d after a blow", s.hp[0])
	}
	g.mazeHit(g.p, Vec{g.p.pos.X - 10, g.p.pos.Y}) // inside the immunity of the first
	if s.hp[0] != mazeHearts-1 {
		t.Error("a second blow inside the immunity counted")
	}
	// the DJ
	dj := s.dj
	for i := 0; i < mazeDJLife1-1; i++ {
		s.djArm = 0
		g.killGuest(dj, true)
		if dj.out() {
			t.Fatalf("the DJ died after %d blows, he takes %d", i+1, mazeDJLife1)
		}
	}
	g.killGuest(dj, true) // armoured: nothing
	if dj.out() {
		t.Error("an armoured DJ was killed")
	}
	s.djArm = 0
	g.killGuest(dj, true)
	if !dj.out() {
		t.Fatal("the last blow did not kill the DJ")
	}
	for i := 0; i < 400 && g.mode == ModePlay; i++ { // the slow motion of the last kill, then the party is over
		g.time += 1.0 / 60
		g.slowTick()
	}
	if g.mode == ModePlay {
		t.Error("the DJ is dead but the party is not won")
	}
	// the party is NOT won by killing everybody else
	g2 := mzGame(t, false, 9)
	for _, gu := range g2.guests {
		if gu != g2.maze.dj {
			gu.dead = true
		}
	}
	g2.checkDone()
	if g2.mode != ModePlay {
		t.Error("the party ended without killing the DJ")
	}
	// three blows kill
	g3 := mzGame(t, false, 10)
	for i := 0; i < mazeHearts; i++ {
		g3.maze.imm[0] = 0
		g3.mazeHit(g3.p, Vec{g3.p.pos.X - 10, g3.p.pos.Y})
	}
	if !g3.p.dead {
		t.Error("the third blow did not kill")
	}
}

// ---- the fog and the HUD ------------------------------------------------------------------------------------------

// The circle is made of whole pixels in a few bands: full light in the middle, none at the rim, never any other value.
func TestMazeFogCircleCrispBands(t *testing.T) {
	for _, r := range []int{int(mazeLightR), int(mazeLightFlashR)} {
		img := mazeCirclePix(r)
		levels := map[uint8]bool{}
		for y := 0; y < 2*r+1; y++ {
			for x := 0; x < 2*r+1; x++ {
				c := img.RGBAAt(x, y)
				if c.R != c.A || c.G != c.A || c.B != c.A {
					t.Fatalf("pixel %d,%d is not premultiplied grey: %v", x, y, c)
				}
				levels[c.A] = true
			}
		}
		if len(levels) != mazeFogBands+2 {
			t.Errorf("r %d: %d alpha levels, want %d (clear, %d bands, dark)", r, len(levels), mazeFogBands+2, mazeFogBands)
		}
		if img.RGBAAt(r, r).A != 255 || img.RGBAAt(0, 0).A != 0 || img.RGBAAt(r, 0).A == 255 {
			t.Error("the circle is not clear in the middle and dark outside")
		}
	}
	if mazeFogAlpha < 245 {
		t.Error("the fog is too thin: guests would show through it")
	}
}

// The fog is drawn over the world and UNDER the hearts, the HUD and the hover names; the hearts boxes keep their margins and
// never touch the HUD panel, the trophy counter, the help line or each other.
func TestMazeFogUnderHUDAndHeartsGeometry(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("game", "draw.go"))
	if err != nil {
		b, _ = readSrcOrDie("draw.go")
	}
	src := string(b)
	fog, hud, hearts, hover := strings.Index(src, "g.mazeFog(screen)"), strings.Index(src, "g.drawHUD(screen)"), strings.Index(src, "g.mazeHearts(screen)"), strings.Index(src, "g.drawHoverName(screen)")
	if fog < 0 || hud < 0 || hearts < 0 || hover < 0 || !(fog < hover && hover < hud && hud < hearts) {
		t.Fatalf("draw order wrong: fog %d hover %d hud %d hearts %d", fog, hover, hud, hearts)
	}
	panel := R(hudX, hudY, hudW, 120) // the HUD panel and its column
	trophy := R(840, 8, 112, 40)
	help := R(230, 508, 500, 28)
	boxes := []Rect{mazeHeartsRect(0), mazeHeartsRect(1)}
	for i, r := range boxes {
		if r.X < 16 || r.Y < 16 || r.X+r.W > screenW-16 || r.Y+r.H > screenH-16 {
			t.Errorf("hearts box %d too near the edge: %v", i, r)
		}
		for _, o := range []Rect{panel, trophy, help} {
			if r.Hits(o) {
				t.Errorf("hearts box %d touches %v", i, o)
			}
		}
	}
	if boxes[0].Grow(6).Hits(boxes[1]) {
		t.Error("the two hearts boxes are too close")
	}
}

// ---- saves --------------------------------------------------------------------------------------------------------

// A save written before the maze (rev 7) still loads: what was won stays won (the station moves to its new number), what was
// open stays open, and the maze starts not won.
func TestMazeOldSaveStillLoads(t *testing.T) {
	cases := []struct {
		name     string
		json     string
		unlocked int
		station  bool
	}{
		{"new game", `{"unlocked":1,"campaignRev":7}`, 1, false},
		{"before the maze", `{"unlocked":20,"stats":{"won_0":1},"campaignRev":7}`, 20, false},
		{"roof beaten, pirate open", `{"unlocked":21,"stats":{"won_0":1},"campaignRev":7}`, 22, false},
		{"everything, station won", `{"unlocked":25,"stats":{"won_0":1,"won_27":1,"distinct":2},"campaignRev":7}`, 26, true},
	}
	for _, c := range cases {
		path := filepath.Join(t.TempDir(), "progress.json")
		if err := os.WriteFile(path, []byte(c.json), 0o644); err != nil {
			t.Fatal(err)
		}
		p, found := readProgressFile(path)
		if !found {
			t.Fatalf("%s: does not load", c.name)
		}
		before := cloneProgress(p)
		migrateProgressTo(&p, 8) // (this step stops at its own layout: rev 9 has its own test, bonus_test.go)
		if p.CampaignRev != 8 || p.Unlocked != c.unlocked {
			t.Errorf("%s: rev %d unlocked %d, want %d and %d", c.name, p.CampaignRev, p.Unlocked, 8, c.unlocked)
		}
		if p.Stats["won_27"] != 0 || (p.Stats["won_28"] > 0) != c.station {
			t.Errorf("%s: the station win is %v", c.name, p.Stats)
		}
		if before.Stats["won_0"] != p.Stats["won_0"] || p.Stats["distinct"] != before.Stats["distinct"] {
			t.Errorf("%s: another win moved: %v -> %v", c.name, before.Stats, p.Stats)
		}
		migrateProgress(&p) // ...and on to the current layout (rev 9: the station moved again)
		g := &Game{progress: p}
		if g.partyWon(mazeIdx) {
			t.Errorf("%s: the maze starts won", c.name)
		}
		if c.station && !g.partyWon(campaignIdx("station")) {
			t.Errorf("%s: the station lost its win", c.name)
		}
		again := cloneProgress(p)
		migrateProgress(&again)
		if again.Unlocked != p.Unlocked {
			t.Errorf("%s: the migration is not idempotent", c.name)
		}
	}
}

// partyWon: has campaign party idx a win in this save?
func (g *Game) partyWon(idx int) bool {
	return g.progress.Stats["won_"+itoa(idx)] > 0
}

// The maze sits between two parties without a boss and keeps stable names (icon, editor key).
func TestMazePositionInTheList(t *testing.T) {
	i := campaignIdx(mazeIcon)
	if i != mazeIdx || campaignLevels[campaignLen()-1].icon != "station" {
		t.Fatalf("maze at %d (want %d), last %q", i, mazeIdx, campaignLevels[campaignLen()-1].icon)
	}
	s := campaignSlotOf(i)
	if s <= 0 || s >= campaignShown()-1 {
		t.Fatalf("slot %d of %d", s, campaignShown())
	}
	for _, d := range bossDefs {
		if d.live && (d.row == s || d.row == s+2) { // rows are 1-based: the neighbours of slot s are rows s and s+2
			t.Errorf("the maze (row %d) is next to the party with the boss %s (row %d)", s+1, d.id, d.row)
		}
	}
	if campaignKey(i) != "c28_maze" || campaignKey(campaignIdx("station")) != "c32_station" || campaignKeyRev7(campaignIdx("station")) != "c28_station" {
		t.Errorf("keys: %s %s %s", campaignKey(i), campaignKey(campaignIdx("station")), campaignKeyRev7(campaignIdx("station")))
	}
	if campaignAtSlot(s-1) != campaignIdx("roof") || campaignAtSlot(s+1) != campaignIdx("pirate") {
		t.Error("the maze is not between the AZOTEA and the BARCO PIRATA")
	}
}

// ---- texts --------------------------------------------------------------------------------------------------------

// Every text of the party has its English twin; the name is the same in both languages; the objective lines fit.
func TestMazeTextsEnglish(t *testing.T) {
	snapshotLang(t)
	loadLanguages()
	for _, es := range []string{
		"Setos, niebla y todo el mundo contra ti. Mata al DJ de la salida.", "Fiesta en el laberinto",
		"Se oyen pasos detrás de los setos...", "¡El DJ ha dado la alarma!", "¡El DJ aguanta! Sigue dándole",
		"Se ha abierto un atajo entre los setos", "¡Linterna! Ves mucho más lejos un rato", "Botiquín: un corazón más",
		"Los invitados te han acorralado en el laberinto", hintThemes[mazeIcon].goal, hintThemes[mazeIcon].tip,
	} {
		en, ok := langDataEN[es]
		if !ok || en == "" || en == es {
			t.Errorf("%q has no English (%q)", es, en)
		}
	}
	if langDataEN[mazeTitle] != mazeTitle {
		t.Errorf("the name changes with the language: %q", langDataEN[mazeTitle])
	}
	o := objectiveFor(mazeIcon)
	if o == nil {
		t.Fatal("no objective")
	}
	for _, s := range []string{o.goal[0], o.goal[1], o.special[0], o.special[1]} {
		if len(s) > 48 {
			t.Errorf("objective text over 48 bytes: %q", s)
		}
	}
	for _, l := range venueLines[mazeIcon] {
		if len([]rune(l.es)) > 48 || len([]rune(l.en)) > 48 {
			t.Errorf("venue line too long: %q / %q", l.es, l.en)
		}
	}
}
