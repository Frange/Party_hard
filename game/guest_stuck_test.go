package game

import (
	"fmt"
	"os"
	"testing"
)

// stuckReport: plays one party for `secs` seconds and counts the guests who "walk" (gGoto, no performance) for a whole
// 8 s window, two windows in a row, but never leave a 30 px box (stuck on an object, or circling round another guest).
func stuckReport(t *testing.T, lv int, secs float64) (stuck int, names []string) {
	t.Helper()
	g0 := layerGame(t, false) // the shared audit game: what a party leaves behind (size of the people, pace, vehicles) is put back
	sc, vk, vs, pk, ox := g0.charSc, g0.visK, g0.vehSc, paceK, g0.ovalX
	t.Cleanup(func() { g0.charSc, g0.visK, g0.vehSc, paceK, g0.ovalX = sc, vk, vs, pk, ox })
	g := bigPlay(t, lv, 7, false)
	g.lvl.graded = true
	const win = 480
	type tr struct {
		minX, maxX, minY, maxY float64
		goto_, n               int
	}
	cur := map[*Guest]*tr{}
	reset := func() {
		cur = map[*Guest]*tr{}
		for _, gu := range g.guests {
			cur[gu] = &tr{minX: gu.pos.X, maxX: gu.pos.X, minY: gu.pos.Y, maxY: gu.pos.Y}
		}
	}
	reset()
	prev := map[*Guest]bool{} // stuck in the previous window too: 16 s without getting anywhere
	for f := 1; f <= int(secs*60) && g.mode == ModePlay; f++ {
		g.updatePlay(1.0 / 60)
		for gu, r := range cur {
			if gu.out() {
				delete(cur, gu)
				continue
			}
			r.n++
			if gu.state == gGoto && gu.perf == "" && gu.timer < 1000 {
				r.goto_++
			}
			r.minX, r.maxX = minF(r.minX, gu.pos.X), maxF(r.maxX, gu.pos.X)
			r.minY, r.maxY = minF(r.minY, gu.pos.Y), maxF(r.maxY, gu.pos.Y)
		}
		if f%win == 0 {
			now := map[*Guest]bool{}
			for gu, r := range cur {
				if r.goto_ >= win*9/10 && r.maxX-r.minX < 30 && r.maxY-r.minY < 30 {
					now[gu] = true
				}
				if now[gu] && prev[gu] {
					stuck++
					names = append(names, fmt.Sprintf("%s@%.0f,%.0f path=%v vel=%v", gu.name, gu.pos.X, gu.pos.Y, gu.path, gu.vel))
				}
			}
			prev = now
			reset()
		}
	}
	return
}

func TestGuestsNotStuckWalking(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	killTargetLevels(t)
	secs := 120.0
	if os.Getenv("STUCK_SECS") != "" {
		fmt.Sscan(os.Getenv("STUCK_SECS"), &secs)
	}
	total := 0
	for lv := 0; lv < campaignN; lv++ {
		if o := os.Getenv("STUCK_LV"); o != "" && o != fmt.Sprint(lv) {
			continue
		}
		if campaignRetired(lv) {
			continue
		}
		s, names := stuckReport(t, lv, secs)
		t.Logf("STUCK lv=%d %s: %d %v", lv, levelDefs[lv].Icon, s, names)
		total += s
	}
	if total > 0 {
		t.Errorf("%d stuck guests in total", total)
	}
}
