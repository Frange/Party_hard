package game

import "testing"

// v1.8.2: the visitors (the only way in of the shop_only characters) go first to the faces with kills already.
func TestGoalVisitorsFollowKills(t *testing.T) {
	prevScale := charVisitorsScale // these pin the usual 12; the scaling has its own test (prio_help_test.go)
	charVisitorsScale = false
	t.Cleanup(func() { charVisitorsScale = prevScale })
	g := goalsGame(t)
	prev, prevK, prevG := g.progress.CharKills, famPrioKills, g.guests
	t.Cleanup(func() { g.progress.CharKills, famPrioKills, g.guests = prev, prevK, prevG })
	g.guests = nil // a face already in the party is skipped: start from an empty one
	pool := g.charLockedPool()
	if len(pool) < 30 {
		t.Skip("not enough locked characters")
	}
	g.progress.CharKills = map[string]int{}
	near := map[string]bool{}
	for _, s := range pool[:charVisitors] { // 8 faces one kill from winning
		g.progress.CharKills[albumKeyOf(s)] = charKillsNeed - 1
		near[s] = true
	}
	for _, s := range pool[charVisitors : charVisitors*2] { // 8 with 1 kill
		g.progress.CharKills[albumKeyOf(s)] = 1
	}
	for run := 0; run < 5; run++ {
		before := len(g.guests)
		g.spawnGoalVisitors()
		added := g.guests[before:]
		if len(added) != charVisitors+charVisitorsFocus {
			t.Fatalf("%d visitors, want %d", len(added), charVisitors+charVisitorsFocus)
		}
		inNear := 0
		for _, gu := range added {
			if near[gu.cs.Spec.Name] {
				inNear++
			}
		}
		if inNear < charVisitors {
			t.Fatalf("run %d: only %d of the %d nearest faces came", run, inNear, charVisitors)
		}
		g.guests = g.guests[:before]
	}
}
