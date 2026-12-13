package game

import (
	"fmt"
	"strings"
	"testing"
)

// tipPlay: a party for the one-time tips (1 or 2 players): the tips on, a save with no party won and no tip seen, the
// hint of the start closed, the players away from the bottom, nothing going on (no bodies, nobody wanted, the guests far
// away). Everything goes back when the test ends.
func tipPlay(t *testing.T, two bool) (*Game, *float64) {
	t.Helper()
	g, now := barPlay(t, two)
	tipsInTests(t)
	prevWins, prevDemo, prevTips := *dbgWins, *tipDemo, g.tips
	prevBodies, prevWanted, prevProps, prevGuests := g.bodies, g.wanted, g.lvl.Props, g.guests
	prev := struct {
		dc         *dailyChallenge
		ch, st, ed bool
		arena      bool
		killer     lastKill
		cops       []*Cop
		caller     *Guest
	}{g.dc, g.challenge, g.stealth, g.fromEditor, g.bossArena, g.lastKiller, g.cops, g.callerGuest}
	type gs struct {
		pos    Vec
		state  int
		saw, w bool
		sawP   *Player
	}
	saved := make([]gs, len(g.guests))
	for i, gu := range g.guests {
		saved[i] = gs{gu.pos, int(gu.state), gu.sawKiller, gu.warned, gu.sawP}
	}
	stats := map[string]int{}
	for k, v := range g.progress.Stats {
		stats[k] = v
	}
	t.Cleanup(func() {
		*dbgWins, *tipDemo, g.tips = prevWins, prevDemo, prevTips
		g.bodies, g.wanted, g.lvl.Props, g.guests = prevBodies, prevWanted, prevProps, prevGuests
		g.dc, g.challenge, g.stealth, g.fromEditor, g.bossArena = prev.dc, prev.ch, prev.st, prev.ed, prev.arena
		g.lastKiller, g.cops, g.callerGuest = prev.killer, prev.cops, prev.caller
		for i, gu := range g.guests {
			if i < len(saved) {
				gu.pos, gu.sawKiller, gu.warned, gu.sawP = saved[i].pos, saved[i].saw, saved[i].w, saved[i].sawP
				gu.state = gState(saved[i].state)
			}
		}
		for _, pl := range g.players() {
			pl.jail.sus, pl.carrying, pl.hidden = false, nil, false
		}
		g.progress.Stats = stats
	})
	*dbgWins, *tipDemo = -1, 0
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	g.progress.Stats["wins"] = 0
	for _, k := range tipKeys {
		delete(g.progress.Stats, k)
	}
	g.tips = tipState{}
	g.dc, g.challenge, g.stealth, g.fromEditor, g.bossArena = nil, false, false, false, false
	g.bodies, g.wanted, g.cops, g.callerGuest, g.lastKiller = nil, 0, nil, nil, lastKill{}
	far := Vec{g.p.pos.X + 4000, g.p.pos.Y + 4000} // out of everybody's sight: no dance tip unless the test asks
	for _, gu := range g.guests {
		gu.pos, gu.sawKiller, gu.warned, gu.sawP = far, false, false, nil
	}
	var props []*Prop // no trap near by chance
	for _, pr := range g.lvl.Props {
		if !trapProp(pr) {
			props = append(props, pr)
		}
	}
	g.lvl.Props = props
	for _, pl := range g.players() {
		pl.jail.sus, pl.carrying, pl.hidden, pl.danceT = false, nil, false, 0
	}
	return g, now
}

// tipStep: one frame of the bar and of the tips, as updatePlay runs them.
func tipStep(g *Game, now *float64, dt float64) {
	*now += dt
	g.time += dt
	g.tickMsgBar(dt)
	g.tipsTick(dt)
	g.updateLevelHint(dt)
	g.updateToasts(dt)
}

// tipRun steps secs seconds and returns the tips that were on the bar, in order (each one once).
func tipRun(g *Game, now *float64, secs float64) (seq []int) {
	for i := 0; i < int(secs*60); i++ {
		tipStep(g, now, 1.0/60)
		if g.tips.on && g.bar.kind == barTip && (len(seq) == 0 || seq[len(seq)-1] != g.tips.cur) {
			seq = append(seq, g.tips.cur)
		}
	}
	return
}

// tipGuests: the first n plain living guests of the party.
func tipGuests(t *testing.T, g *Game, n int) []*Guest {
	t.Helper()
	var out []*Guest
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" && gu.py == nil && !gu.tech && len(out) < n {
			out = append(out, gu)
		}
	}
	if len(out) < n {
		t.Fatalf("only %d plain guests, want %d", len(out), n)
	}
	return out
}

// tipSetup puts player pl in the situation of tip i (and returns how to undo it).
func tipSetup(t *testing.T, g *Game, i int, pl *Player) func() {
	t.Helper()
	switch i {
	case tipBody:
		b := &Body{pos: Vec{pl.pos.X + 12, pl.pos.Y}}
		g.bodies = append(g.bodies, b)
		return func() { g.bodies = nil }
	case tipTrap:
		k := &PropKind{W: 16, H: 16, FW: 12, FH: 8, Trap: "explode"}
		pr := &Prop{Name: "tip_trap_test", K: k, X: pl.pos.X + 10, Y: pl.pos.Y, Foot: Rect{pl.pos.X + 6, pl.pos.Y - 4, 12, 8}}
		g.lvl.Props = append(g.lvl.Props, pr)
		return func() { g.lvl.Props = g.lvl.Props[:len(g.lvl.Props)-1] }
	case tipWitness:
		gu := tipGuests(t, g, 1)[0]
		gu.sawKiller, gu.sawP, gu.warned, gu.state = true, pl, false, gCall
		return func() { gu.sawKiller, gu.sawP, gu.state = false, nil, gIdle }
	case tipCuffs:
		g.wanted = 70
		pl.jail.sus = true
		return func() { g.wanted, pl.jail.sus = 0, false }
	case tipDance:
		gs := tipGuests(t, g, tipDanceN+1)[1:]
		for k, gu := range gs {
			gu.pos = g.lvl.NearestFree(Vec{pl.pos.X + float64(k-2)*14, pl.pos.Y + 18})
		}
		return func() {
			for _, gu := range gs {
				gu.pos = Vec{pl.pos.X + 4000, pl.pos.Y + 4000}
			}
		}
	}
	t.Fatalf("no setup for tip %d", i)
	return nil
}

// Each tip comes the first time its situation happens, shows its two lines with the real keys of the player for about
// tipSecs seconds without pausing anything, is marked in the save once read and never comes back, even while the
// situation is still there. One and two players (the second player's tip names him and uses his keys).
func TestTipsComeOnceOnTheirSituation(t *testing.T) {
	for _, two := range []bool{false, true} {
		for i := 0; i < tipCount; i++ {
			g, now := tipPlay(t, two)
			pl := g.players()[len(g.players())-1] // the second player when there are two
			if seq := tipRun(g, now, 1.5); len(seq) != 0 {
				t.Fatalf("two=%v tip %d: a tip (%v) with nothing going on", two, i, seq)
			}
			undo := tipSetup(t, g, i, pl)
			t0 := g.time
			if seq := tipRun(g, now, 0.5); len(seq) != 1 || seq[0] != i {
				t.Fatalf("two=%v tip %d: after its situation the bar showed %v (bar kind %d, tips %+v)", two, i, seq, g.bar.kind, g.tips)
			}
			if i == tipDance { // the guests stand around both players: whoever the game saw first
				pl = g.players()[g.tips.who]
			}
			if g.tips.who != pl.idx {
				t.Errorf("two=%v tip %d: it talks to player %d, the situation is of player %d", two, i, g.tips.who, pl.idx)
			}
			it := g.barItemNow()
			if it.kind != barTip || len(it.lines) != 2 {
				t.Fatalf("two=%v tip %d: bar item %+v, want a tip of two lines", two, i, it)
			}
			use, dance := tr(actionHintFor(actInteract, pl.idx)), tr(actionHintFor(actDance, pl.idx))
			text := tr(it.lines[0].s) + " | " + tr(it.lines[1].s)
			if strings.Contains(text, "%") {
				t.Errorf("two=%v tip %d: a key was not filled in: %q", two, i, text)
			}
			switch i {
			case tipBody, tipTrap:
				if !strings.Contains(text, use) {
					t.Errorf("two=%v tip %d: %q does not name the use key %q", two, i, text, use)
				}
			case tipDance:
				if !strings.Contains(text, dance) {
					t.Errorf("two=%v tip %d: %q does not name the dance key %q", two, i, text, dance)
				}
			}
			if two != strings.HasPrefix(it.lines[0].s, g.playerName(pl)+" · ") {
				t.Errorf("two=%v tip %d: first line %q (the name of the player, only with two)", two, i, it.lines[0].s)
			}
			if g.seen(tipKeys[i]) {
				t.Errorf("two=%v tip %d: marked as seen after half a second", two, i)
			}
			tipRun(g, now, tipSeenSecs)
			if !g.seen(tipKeys[i]) {
				t.Errorf("two=%v tip %d: not marked as seen after %.1f s on screen", two, i, g.time-t0)
			}
			life := tipSecs * float64(maxI(1, g.bar.pages)) // v1.9.215: 5 s per page of the box of the band, never cut
			tipRun(g, now, life-tipSeenSecs)
			if g.tips.on || g.bar.kind == barTip {
				t.Errorf("two=%v tip %d: still on after %.1f s", two, i, g.time-t0)
				t.Logf("DBG pages=%d pageT=%.1f centreOn=%v face=%v", g.bar.pages, g.bar.pageT, g.centreOn(), g.face != nil)
			}
			if d := g.time - t0; d < life || d > life+1.2 {
				t.Errorf("two=%v tip %d: it lasted about %.1f s, want about %.0f", two, i, d, life)
			}
			// the situation is still there: never again (this party, or the next one: the mark is in the save)
			if seq := tipRun(g, now, tipGap+3); len(seq) != 0 {
				t.Errorf("two=%v tip %d: it came back (%v)", two, i, seq)
			}
			g.tips = tipState{}
			if seq := tipRun(g, now, 2); len(seq) != 0 {
				t.Errorf("two=%v tip %d: it came back in a new party (%v)", two, i, seq)
			}
			undo()
		}
	}
}

// One at a time: with several situations at once the urgent one goes first and the next waits tipGap seconds; a save
// with three parties won gets none; the modes without tips get none.
func TestTipsOneAtATimeAndWhere(t *testing.T) {
	g, now := tipPlay(t, false)
	tipSetup(t, g, tipBody, g.p)
	tipSetup(t, g, tipCuffs, g.p)
	seq := tipRun(g, now, 0.5)
	if len(seq) != 1 || seq[0] != tipCuffs {
		t.Fatalf("a body and the cuffs at once: first %v, want the cuffs", seq)
	}
	last, both := -1.0, false
	for i := 0; i < int((tipSecs*3+tipGap+2)*60); i++ { // (v1.9.215: a tip stays 5 s per page of the box of the band)
		tipStep(g, now, 1.0/60)
		if g.tips.on && g.tips.cur == tipCuffs {
			last = g.time
		}
		if g.tips.on && g.tips.cur == tipBody && !both {
			both = true
			if gap := g.time - last; gap < tipGap-0.2 {
				t.Errorf("the second tip came %.1f s after the first, want >= %.0f", gap, tipGap)
			}
		}
	}
	if !both {
		t.Errorf("the tip of the body never came after the one of the cuffs")
	}
	// who gets none
	cases := []struct {
		name string
		set  func(g *Game)
	}{
		{"three parties won", func(g *Game) { g.progress.Stats["wins"] = tipWins }},
		{"RETO DE HOY", func(g *Game) { g.dc = &dailyChallenge{} }},
		{"RETO DE HOY (challenge)", func(g *Game) { g.challenge = true }},
		{"stealth", func(g *Game) { g.stealth = true }},
		{"editor", func(g *Game) { g.fromEditor = true }},
		{"boss fight", func(g *Game) { g.bossArena = true }},
		{"tips off", func(g *Game) { tipsTestsOff = true }},
	}
	for _, c := range cases {
		g, now := tipPlay(t, false)
		c.set(g)
		for i := 0; i < tipCount; i++ {
			tipSetup(t, g, i, g.p)
		}
		if seq := tipRun(g, now, 3); len(seq) != 0 || g.tipActive() {
			t.Errorf("%s: tips %v", c.name, seq)
		}
		for _, k := range tipKeys {
			if g.progress.Stats[k] != 0 {
				t.Errorf("%s: %s written to the save", c.name, k)
			}
		}
		tipsTestsOff = false
	}
	// the bonus parties and hell by the level itself
	for _, icon := range []string{wallyIcon, huntedIcon} {
		g, _ := tipPlay(t, false)
		prevIcon := g.lvl.Def.Icon
		g.lvl.Def.Icon = icon
		if g.tipsAllowed() {
			t.Errorf("bonus party %q: tips allowed", icon)
		}
		g.lvl.Def.Icon = prevIcon
	}
	g, _ = tipPlay(t, false)
	prevIdx := g.levelIdx
	for _, idx := range []int{hellLevelIndex, specialJurassic} {
		g.levelIdx = idx
		if g.tipsAllowed() {
			t.Errorf("level index %d: tips allowed", idx)
		}
	}
	g.levelIdx = prevIdx
	if !g.tipsAllowed() {
		t.Errorf("a normal campaign party: tips not allowed")
	}
}

// The bar: the hint plate of the start and the cards go first and the tip waits for them (it is not lost); the news
// wait for the tip; a tip hidden under a player all its time is not marked and comes again.
func TestTipsShareTheBar(t *testing.T) {
	oldCornerHUD(t)
	g, now := tipPlay(t, false)
	// the hint of the start is on: the tip waits
	g.lh = levelHint{lines: []string{"Fiesta en casa: que no quede ni uno en pie", "Los armarios y arbustos son buenos escondites"}}
	g.sb.t = sbDur + 1
	tipSetup(t, g, tipBody, g.p)
	tipRun(g, now, 1)
	if g.bar.kind != barHint || !g.tips.on || g.tips.t != 0 {
		t.Fatalf("with the hint of the start on: bar kind %d, tip on=%v t=%.2f (want the hint, the tip waiting)", g.bar.kind, g.tips.on, g.tips.t)
	}
	if seq := tipRun(g, now, lhDur+1); len(seq) != 1 || seq[0] != tipBody {
		t.Fatalf("after the hint: tips %v, want the body one", seq)
	}
	// a news line said meanwhile waits for the tip
	g.say("Suenan las sirenas: viene la policía")
	tipStep(g, now, 1.0/60)
	if g.bar.kind != barTip || len(g.msgs) != 0 {
		t.Errorf("a news line took the bar from the tip (kind %d, %d shown)", g.bar.kind, len(g.msgs))
	}
	tipRun(g, now, tipSecs+1)
	shown := false
	for i := 0; i < 240 && !shown; i++ {
		tipStep(g, now, 1.0/60)
		shown = g.bar.kind == barMsg
	}
	if !shown {
		t.Errorf("the news line never came after the tip")
	}

	// hidden under a player for all its time: not marked, and it comes again later
	g, now = tipPlay(t, false)
	tipSetup(t, g, tipCuffs, g.p)
	tipRun(g, now, 0.3)
	x, y, w, h := g.barRect(g.barItemNow())
	g.p.pos = Vec{(x + w/2 - g.camI.X) / wk, (y + h - 4 - g.camI.Y) / wk}
	seq := tipRun(g, now, barHintHold+tipSecs+1)
	if g.seen(tipKeys[tipCuffs]) {
		t.Errorf("a tip hidden under the player all its time was marked as seen (tips %v)", seq)
	}
	rec := barDraw(g)
	if g.bar.drawn && g.bar.kind == barTip {
		t.Errorf("the tip is drawn over the player (%d texts)", len(rec.texts))
	}
	barPlayersAt(g, 120)
	if seq := tipRun(g, now, tipGap+2); len(seq) == 0 || seq[len(seq)-1] != tipCuffs {
		t.Errorf("the tip that was never read did not come again (%v)", seq)
	}
	// a tip still waiting for the bar whose situation goes away is dropped: nothing to explain any more
	{
		g, now = tipPlay(t, false)
		g.lh = levelHint{lines: []string{"Fiesta en casa: que no quede ni uno en pie", "Los armarios y arbustos son buenos escondites"}}
		g.sb.t = sbDur + 1
		undo := tipSetup(t, g, tipBody, g.p)
		tipRun(g, now, 0.5)
		if !g.tips.on {
			t.Fatalf("the tip of the body did not start waiting behind the hint")
		}
		undo() // the body is gone (carried away, picked up by the ambulance) before the hint ends
		if seq := tipRun(g, now, lhDur+tipSecs+2); len(seq) != 0 || g.tips.on || g.seen(tipKeys[tipBody]) {
			t.Errorf("a tip whose situation went away while it waited was shown anyway (%v, on=%v)", seq, g.tips.on)
		}
	}
}

// The box of every tip, as drawn: at the bottom centre with its margins (16 px to the edges, 12 px over the key strip
// of the first seconds and to the minimap), two lines at most, every text 6 px inside, on whole pixels; one and two
// players, Spanish and English, at the start of the party (key strips on) and later; and translated.
func TestTipsLayout(t *testing.T) {
	oldCornerHUD(t)
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		for _, lang := range []string{"es", "en"} {
			for _, early := range []bool{true, false} {
				g, now := tipPlay(t, two)
				gameLang, editorLang, uiLang = lang, lang, lang
				if early {
					g.time = 2 // the key strips of the first seconds are on
				}
				_ = now
				for i := 0; i < tipCount; i++ {
					for who := range g.players() {
						g.tips = tipState{lvl: g.lvl}
						g.tips.start(i, who, true)
						g.updateMsgBar(1.0 / 60)
						what := fmt.Sprintf("two=%v %s early=%v tip %d player %d", two, lang, early, i, who+1)
						if g.bar.kind != barTip {
							t.Errorf("%s: bar kind %d", what, g.bar.kind)
							continue
						}
						rec := barDraw(g)
						barCheckLayout(t, g, rec, what)
						if len(rec.texts) != 2 {
							t.Errorf("%s: %d lines drawn, want 2 (no wrapping)", what, len(rec.texts))
						}
						hx, hy, hw, hh := hudX, hudY, hudW, g.hud.bottom-hudY
						if r := g.bar.rect; rectsHit(r[0], r[1], r[2], r[3], hx, hy, hw, hh) {
							t.Errorf("%s: the tip %v is over the HUD panel", what, r)
						}
						head, body := g.tipLines(i, who)
						for _, s := range []string{head, body} {
							if lang == "en" && tr(s) == s {
								t.Errorf("%s: %q has no English text", what, s)
							}
							if lang == "en" && strings.ContainsAny(tr(s), "áéíóúñ¿¡") {
								t.Errorf("%s: Spanish left in %q", what, tr(s))
							}
							if w := g.textW(s, 1); w > barRoom()-2*barPadX-40 {
								t.Errorf("%s: %q is %.0f px wide, too near the room of the bar (%.0f)", what, tr(s), w, barRoom()-2*barPadX)
							}
						}
					}
				}
			}
		}
	}
}

// The debug flag -tip N shows tip N after the hint of the start without writing its mark.
func TestTipsDemoFlag(t *testing.T) {
	g, now := tipPlay(t, false)
	g.progress.Stats["wins"] = 9 // a veteran save: the flag shows it anyway
	*tipDemo = tipWitness + 1
	*dbgWins = -1
	g.time = 0.5
	seq := tipRun(g, now, tipSecs*4+2) // (5 s per page)
	if len(seq) != 1 || seq[0] != tipWitness {
		t.Fatalf("-tip %d: tips %v", tipWitness+1, seq)
	}
	if g.progress.Stats[tipKeys[tipWitness]] != 0 {
		t.Errorf("-tip wrote the mark of the tip")
	}
	if seq := tipRun(g, now, tipGap+3); len(seq) != 0 {
		t.Errorf("-tip showed it twice (%v)", seq)
	}
}
