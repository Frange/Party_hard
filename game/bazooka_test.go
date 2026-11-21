package game

import (
	"math/rand"
	"testing"
)

// bazSeedFor: a seed whose first roll of the bazooka die is a hit (or a miss).
func bazSeedFor(hit bool) int64 {
	for s := int64(1); ; s++ {
		if (rand.New(rand.NewSource(s)).Intn(bazChance) == 0) == hit {
			return s
		}
	}
}

// bazScene: a party in play, the player near the start, nChase officers on his heels and a closet to hide in.
func bazScene(t *testing.T, nChase int, hit bool) (*Game, *Prop) {
	t.Helper()
	pinDice(t, 5)
	g := playGame(t, 0, 5)
	baz = bazState{}
	bazRng = rand.New(rand.NewSource(bazSeedFor(hit)))
	g.cops, g.guards, g.amb, g.ambT = nil, nil, nil, 1e9
	st := g.lvl.Def.Start
	g.p.pos = st
	pr := &Prop{Name: "closet", K: propKinds["closet"], X: st.X + 6, Y: st.Y}
	pr.Foot = Rect{pr.X - 13, pr.Y, 26, 4}
	g.lvl.Props = append(g.lvl.Props, pr)
	for i := 0; i < nChase; i++ {
		c := &Cop{pos: Vec{st.X - 30 - float64(i)*8, st.Y}, dir: DirRight, state: cChase, maxChase: 99, onSceneT: 1}
		c.lastSeen = st
		g.cops = append(g.cops, c)
	}
	g.policeCalled = true
	g.wanted = 20
	return g, pr
}

func TestBazookaTwoCopsHitsHidingPlace(t *testing.T) {
	g, pr := bazScene(t, 2, true)
	stars := g.stars
	g.hideEnter(g.p, pr)
	if baz.shooter == nil {
		t.Fatalf("2 chasers + a winning die: nobody took out the bazooka (chasers %d)", len(g.bazChasers(g.p)))
	}
	if g.bazGraced(g.p) || pr.gone {
		t.Fatal("the shot cannot land before the aim")
	}
	sh := baz.shooter
	pos := sh.pos
	for i := 0; i < int(bazAim*60)-10; i++ {
		g.updatePlay(1.0 / 60)
		if sh.pos != pos {
			t.Fatal("the officer must stand still while he aims")
		}
	}
	if !runPlay(g, 1, func() bool { return pr.gone }) {
		t.Fatal("the refuge never disappeared")
	}
	if g.p.hidden {
		t.Fatal("the player must be thrown out")
	}
	if !g.bazGraced(g.p) {
		t.Fatal("no escape time after the blast")
	}
	g.copCatch(g.cops[0], g.p) // god is on: but the grace must stop it before anything
	if g.p.dead {
		t.Fatal("caught during the escape")
	}
	// 2 s later the chase goes on as usual
	runPlay(g, bazGrace+0.2, func() bool { return false })
	if g.bazGraced(g.p) {
		t.Fatal("the escape time must end")
	}
	if g.stars != stars && g.stars < stars {
		t.Fatalf("stars went down: %d -> %d", stars, g.stars)
	}
	for _, c := range g.cops {
		if c.state == cLeave {
			t.Fatal("the blast must not send officers home")
		}
	}
	// not again in the same case, even with a winning die
	bazRng = rand.New(rand.NewSource(bazSeedFor(true)))
	pr2 := &Prop{Name: "closet", K: propKinds["closet"], X: g.p.pos.X + 4, Y: g.p.pos.Y}
	pr2.Foot = Rect{pr2.X - 13, pr2.Y, 26, 4}
	g.lvl.Props = append(g.lvl.Props, pr2)
	for _, c := range g.cops {
		c.state, c.pos = cChase, Vec{g.p.pos.X - 30, g.p.pos.Y}
	}
	g.hideEnter(g.p, pr2)
	if baz.shooter != nil {
		t.Fatal("a second bazooka in the same case")
	}
}

func TestBazookaCatchBlockedOnlyDuringGrace(t *testing.T) {
	g, _ := bazScene(t, 2, true)
	g.god = false
	g.mode = ModePlay
	g.bazSync()
	baz.graceT, baz.graceP = bazGrace, g.p
	g.copCatch(g.cops[0], g.p)
	if g.mode != ModePlay || g.p.dead {
		t.Fatal("caught during the escape")
	}
	baz.graceT = 0
	g.copCatch(g.cops[0], g.p)
	if g.mode == ModePlay && !g.p.dead {
		t.Fatal("after the escape the catch must work as always")
	}
}

func TestBazookaNeverWithOneCop(t *testing.T) {
	g, pr := bazScene(t, 1, true)
	g.hideEnter(g.p, pr)
	if baz.shooter != nil {
		t.Fatal("one officer must never take out the bazooka")
	}
}

func TestBazookaNeedsTheDie(t *testing.T) {
	g, pr := bazScene(t, 3, false)
	g.hideEnter(g.p, pr)
	if baz.shooter != nil {
		t.Fatal("a losing die must not fire")
	}
	runPlay(g, 3, func() bool { return false })
	if pr.gone {
		t.Fatal("the hiding place must stay")
	}
}

func TestBazookaNoCopsNoBazooka(t *testing.T) {
	g, pr := bazScene(t, 0, true)
	g.cops = nil
	g.hideEnter(g.p, pr)
	if baz.shooter != nil || pr.gone {
		t.Fatal("no police, no bazooka")
	}
}

func TestBazookaOnlyChasersCount(t *testing.T) {
	g, pr := bazScene(t, 2, true)
	for _, c := range g.cops {
		c.state = cSweep // patrolling, not on his heels
	}
	g.hideEnter(g.p, pr)
	if baz.shooter != nil {
		t.Fatal("officers that are not chasing him must not shoot")
	}
}

// the die of one in ten: over many rolls the rate is about 10 %
func TestBazookaOneInTen(t *testing.T) {
	r := rand.New(rand.NewSource(99))
	n := 0
	for i := 0; i < 10000; i++ {
		if r.Intn(bazChance) == 0 {
			n++
		}
	}
	if n < 900 || n > 1100 {
		t.Fatalf("%d hits in 10000", n)
	}
	if bazChance != 10 || bazGrace != 2.0 {
		t.Fatal("1 in 10 and 2 s of escape")
	}
}

func TestBazookaAnotherPartyStartsClean(t *testing.T) {
	g, pr := bazScene(t, 2, true)
	g.hideEnter(g.p, pr)
	g.lvl = &Level{Def: g.lvl.Def, Props: g.lvl.Props}
	g.bazSync()
	if baz.shooter != nil || baz.spent {
		t.Fatal("the state must reset with the level")
	}
}
