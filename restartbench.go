package main

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// restartBench (debug: -restartbench N) times what the player feels when a party is RETRIED after dying or
// losing: for every row of the party list (and the secret island) it loads the party once (the first time),
// lets it play a few frames and starts it again N times (the R key / "reintentar" path: startLevel), timing
// the startLevel call itself, the Draw of the next frames and the wall time between frames (what the graphics
// card and the garbage collector add). It prints one line per party and the worst ones, and quits. Progress is
// frozen (debugFlagsActive), nothing is saved.
type restartBench struct {
	*Game
	rounds   int
	order    []int
	at, f    int // party of order[at], frame inside its cycle
	round    int
	lastUpd  time.Time
	gapW     time.Duration // worst wall time between two Updates after a start
	drawW    time.Duration // worst Draw after a start
	first    time.Duration // startLevel the first time
	restarts []time.Duration
	gcPause  time.Duration
	gcN      uint32
	rows     []restartRow
	t0       time.Time
}

type restartRow struct {
	idx            int
	title          string
	first, worst   time.Duration
	avg            time.Duration
	gapW, drawW    time.Duration
	gcPause        time.Duration
	gcN            uint32
	restartsMeasur int
}

const restartPlayFrames = 40 // frames of play between two starts (the guests move, the caches warm up)

func newRestartBench(g *Game, rounds int) *restartBench {
	b := &restartBench{Game: g, rounds: maxI(rounds, 1)}
	b.order = append(b.order, campaignSlots()...)
	b.order = append(b.order, specialJurassic)
	b.t0 = time.Now()
	return b
}

func (b *restartBench) start(idx int) time.Duration {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	n0, p0 := ms.NumGC, ms.PauseTotalNs
	t := time.Now()
	b.Game.startLevel(idx)
	d := time.Since(t)
	runtime.ReadMemStats(&ms)
	b.gcN += ms.NumGC - n0
	b.gcPause += time.Duration(ms.PauseTotalNs - p0)
	b.gapW, b.drawW = 0, 0
	b.lastUpd = time.Time{}
	return d
}

func (b *restartBench) Update() error {
	now := time.Now()
	if !b.lastUpd.IsZero() {
		if gap := now.Sub(b.lastUpd); gap > b.gapW && b.f < 8 {
			b.gapW = gap
		}
	}
	b.lastUpd = now
	if b.at >= len(b.order) {
		b.report()
		if benchStop != nil {
			benchStop()
		}
		os.Exit(0)
	}
	idx := b.order[b.at]
	switch {
	case b.f == 0 && b.round == 0:
		b.Game.god = true // nobody dies in the middle of the timing
		b.first = b.start(idx)
		b.Game.god = true
	case b.f == 0:
		b.restarts = append(b.restarts, b.start(idx))
		b.Game.god = true
	default:
		if err := b.Game.Update(); err != nil {
			return err
		}
	}
	b.f++
	if b.f >= restartPlayFrames {
		b.f = 0
		b.round++
		if b.round > b.rounds {
			b.finishRow(idx)
			b.round = 0
			b.at++
		}
	}
	return nil
}

func (b *restartBench) Draw(screen *ebiten.Image) {
	t := time.Now()
	b.Game.Draw(screen)
	if d := time.Since(t); d > b.drawW && b.f < 8 {
		b.drawW = d
	}
}

func (b *restartBench) finishRow(idx int) {
	r := restartRow{idx: idx, first: b.first, gapW: b.gapW, drawW: b.drawW, gcPause: b.gcPause, gcN: b.gcN}
	if b.Game.lvl != nil {
		r.title = b.Game.lvl.Def.Title
	}
	var sum time.Duration
	for _, d := range b.restarts {
		sum += d
		if d > r.worst {
			r.worst = d
		}
	}
	if n := len(b.restarts); n > 0 {
		r.avg = sum / time.Duration(n)
		r.restartsMeasur = n
	}
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	fmt.Printf("restart %2d %-28s primera %7.1f ms | reinicio media %7.1f peor %7.1f ms | frame peor %6.1f ms draw peor %6.1f ms | GC %d (%.1f ms)\n",
		idx+1, r.title, ms(r.first), ms(r.avg), ms(r.worst), ms(r.gapW), ms(r.drawW), r.gcN, ms(r.gcPause))
	b.rows = append(b.rows, r)
	b.restarts, b.gcPause, b.gcN = nil, 0, 0
}

func (b *restartBench) report() {
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	rows := append([]restartRow(nil), b.rows...)
	sort.Slice(rows, func(i, j int) bool { return rows[i].worst > rows[j].worst })
	var sum, worst time.Duration
	n := 0
	for _, r := range b.rows {
		sum += r.avg
		n++
		if r.worst > worst {
			worst = r.worst
		}
	}
	if n > 0 {
		fmt.Printf("restart bench: %d fiestas, reinicio medio %.1f ms, peor %.1f ms, total %.1f s\n", n, ms(sum/time.Duration(n)), ms(worst), time.Since(b.t0).Seconds())
	}
	for i := 0; i < len(rows) && i < 6; i++ {
		fmt.Printf("  peor %d: %s (%.1f ms)\n", i+1, rows[i].title, ms(rows[i].worst))
	}
}
