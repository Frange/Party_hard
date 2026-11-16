package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIRO 64 · COLAS EN LA ATRACCIÓN (v1.4.1): PARQUE DE ATRACCIONES and SKATE PARK. In some parties (qChance, own
// dice of twist.go), now and then (every qGapMin..qGapMax s) a ride gets full and a QUEUE forms at its entrance:
//   - the ride: the ferris wheel, the carousel or the roller coaster of the fair; a skate bowl in the skate park (the
//     riders take turns). The entrance is a free point by the foot of the prop (never inside a bowl: the guests'
//     navigation keeps them out); the line goes away from it in the first direction with qMin..qMax free slots in
//     sight of each other, qSlot px apart (the slot finder of the toilet queue, pe_toiletq.go, plus the bowls).
//   - the line: the free guests nearest to it (pevFreeGuest: nobody of a party event, no famous act...) walk to their
//     slots and wait facing the entrance (pevMem held idle: they do not wander off nor change their mind). Every
//     qTurnMin..qTurnMax s the first one gets his turn ("¡Me toca!") and leaves, and everybody steps forward; the
//     tail is filled up with new guests while the queue lasts (qSession s).
//   - NOBODY STAYS FOR EVER: a guest leaves after qWaitMax s in the line ("¡Me harto de esperar!"); at the end of the
//     session everybody is let go; a guest the game takes for something else (a fright, a murder, an alarm, a party
//     event) is just forgotten (pevMem.mine).
//   - PANIC: while in the line a guest only sees qPanicR px (twistSightAt): a death or a body farther away does not
//     scare him, one closer does (the usual fright of the game takes him and the line forgets him). If a policeman
//     comes within qCopR of the entrance the whole line breaks at once (everybody is let go).
//   - a good target for traps: they stand still in a row.
//   - drawn: little posts with a red rope along the line (paint only, nothing solid).
// Never in the STEALTH mode. `-twist queue -level N` (N = the PARQUE DE ATRACCIONES or the SKATE PARK) forms the
// first one at ~3 s.
// ---------------------------------------------------------------------------

const (
	qChance   = 0.65
	qFirstAt  = 30.0 // the first queue comes qFirstAt..+qFirstV seconds into the party
	qFirstV   = 40.0
	qGapMin   = 45.0 // seconds between two queues
	qGapMax   = 80.0
	qSession  = 45.0 // a queue lasts at most this long
	qMin      = 4
	qMax      = 6
	qSlot     = 14.0 // px between two people of the line
	qWaitMax  = 15.0 // seconds a guest waits at most
	qTurnMin  = 3.5
	qTurnMax  = 5.0
	qPanicR   = 80.0 // what a guest in the line sees (deaths farther away do not scare him)
	qCopR     = 200.0
	qFillGap  = 2.0 // a new guest joins the tail at most this often
	qGatherR  = 300.0
	qDemoAt   = 3.0
	qWalkMax  = 20.0 // a guest who cannot reach his slot in this long leaves the line
	qRefillTo = 12.0 // nobody new joins in the last seconds of the session
)

var (
	qTurnL    = []string{"¡Me toca!", "¡Por fin!"}
	qBoredL   = []string{"¡Me harto de esperar!", "Paso, mucha cola"}
	qJoinL    = []string{"¿Esta es la cola?", "Qué cola..."}
	qBreakMsg = "¡La poli! Se deshace la cola."
)

func init() {
	for k, v := range map[string]string{
		"¡Me toca!":             "My turn!",
		"¡Por fin!":             "At last!",
		"¡Me harto de esperar!": "I'm sick of waiting!",
		"Paso, mucha cola":      "Forget it, too long",
		"¿Esta es la cola?":     "Is this the queue?",
		"Qué cola...":           "What a queue...",
		qBreakMsg:               "Cops! The queue breaks up.",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	twistRegister(&twistDef{
		id: "queue", chance: qChance,
		match: func(d *LevelDef) bool { return qKind(d) != "" },
		start: func(g *Game, rng *rand.Rand, forced bool) twistImpl { return newTwistQueue(g, rng, forced) },
	})
}

// qKind: "fair" or "skate" (the levels with rides), "" elsewhere.
func qKind(d *LevelDef) string {
	switch {
	case twistIs(d, "funfair", "PARQUE DE ATRACCIONES"):
		return "fair"
	case twistIs(d, "skate", "SKATE PARK"):
		return "skate"
	}
	return ""
}

// qRides: the props that get a queue.
var qRides = map[string][]string{"fair": {"ferris", "carousel", "coaster"}, "skate": {"skatebowl"}}

type qMem struct {
	m      *pevMem
	joined float64
	sent   float64 // last time he was sent to his slot
}

type qLine struct {
	prop     *Prop
	gate     Vec
	dir      Vec
	n        int // slots
	mems     []*qMem
	t0       float64
	nextTurn float64
	nextFill float64
	turnAt   float64 // the last turn (the hop of the one who goes)
	turnGu   *Guest
}

type twistQueue struct {
	twistNop
	rng      *rand.Rand
	kind     string
	forced   bool
	nextAt   float64
	cur      *qLine
	sessions int // tests
	served   int
	bored    int
	broken   int
	maxLine  int
}

func newTwistQueue(g *Game, rng *rand.Rand, forced bool) *twistQueue {
	q := &twistQueue{rng: rng, kind: qKind(g.lvl.Def), forced: forced}
	q.nextAt = g.time + qFirstAt + rng.Float64()*qFirstV
	if forced {
		q.nextAt = g.time + qDemoAt
	}
	return q
}

func (q *twistQueue) on() bool { return q.cur != nil }

func (l *qLine) slot(i int) Vec {
	d := qSlot*float64(i) + 2
	return Vec{l.gate.X + l.dir.X*d, l.gate.Y + l.dir.Y*d}
}

func (l *qLine) has(gu *Guest) bool {
	for _, m := range l.mems {
		if m.m.gu == gu {
			return true
		}
	}
	return false
}

// qSlotOK: a slot of a line: walkable, out of the bowls and of the pools.
func (g *Game) qSlotOK(p Vec) bool {
	return g.tqSlotOK(p) && !g.lvl.InBowl(p) && !g.lvl.InBowl(Vec{p.X + 6, p.Y}) && !g.lvl.InBowl(Vec{p.X - 6, p.Y}) && twistFree(g.lvl, p)
}

// qPlace: the entrance of a ride and the direction of its line (ok false: no room).
func (g *Game) qPlace(pr *Prop, n int) (Vec, Vec, bool) {
	f := pr.Foot
	if f.W <= 0 || f.H <= 0 {
		f = Rect{pr.X - 10, pr.Y - 6, 20, 6}
	}
	gates := []Vec{
		{f.X + f.W/2, f.Y + f.H + 10}, {f.X - 12, f.Y + f.H/2}, {f.X + f.W + 12, f.Y + f.H/2},
		{f.X + f.W/2, f.Y + f.H + 26}, {f.X + f.W/2, f.Y - 12},
	}
	dirs := []Vec{{0, 1}, {-1, 0}, {1, 0}, {-0.7, 0.7}, {0.7, 0.7}, {0, -1}}
	for _, gt := range gates {
		if !g.qSlotOK(gt) {
			continue
		}
		for _, d := range dirs {
			ok, prev := true, gt
			for i := 0; i < n && ok; i++ {
				p := Vec{gt.X + d.X*(qSlot*float64(i)+2), gt.Y + d.Y*(qSlot*float64(i)+2)}
				ok = g.qSlotOK(p) && g.lvl.clearLine(prev, p)
				prev = p
			}
			if ok {
				return gt, d, true
			}
		}
	}
	return Vec{}, Vec{}, false
}

func (q *twistQueue) tick(g *Game, dt float64) {
	if q.cur == nil {
		if g.time >= q.nextAt {
			if !q.form(g) {
				q.nextAt = g.time + 5 // no room or nobody free: try again a bit later
			}
		}
		return
	}
	q.step(g)
}

// form: a ride is full; its queue begins.
func (q *twistQueue) form(g *Game) bool {
	var rides []*Prop
	for _, pr := range g.lvl.Props {
		if pr.gone {
			continue
		}
		for _, n := range qRides[q.kind] {
			if pr.Name == n {
				rides = append(rides, pr)
			}
		}
	}
	if len(rides) == 0 {
		return false
	}
	n := qMin + q.rng.Intn(qMax-qMin+1)
	first := q.rng.Intn(len(rides))
	for k := range rides {
		pr := rides[(first+k)%len(rides)]
		gate, d, ok := g.qPlace(pr, n)
		if !ok || !g.pevPlayerFar(gate, 50) || q.copNear(g, gate) {
			continue
		}
		l := &qLine{prop: pr, gate: gate, dir: d, n: n, t0: g.time}
		for len(l.mems) < n && q.join(g, l) {
		}
		if len(l.mems) < 3 {
			q.release(l.mems)
			continue
		}
		l.nextTurn = g.time + 6 + q.rng.Float64()*2 // when the first ones have settled
		l.nextFill = g.time + qFillGap
		q.cur = l
		q.sessions++
		if gu := l.mems[len(l.mems)-1].m.gu; gu.icon == "" {
			gu.icon, gu.iconT = qJoinL[q.rng.Intn(len(qJoinL))], 2.0
		}
		return true
	}
	return false
}

// join: the nearest free guest walks to the next free slot; false = nobody.
func (q *twistQueue) join(g *Game, l *qLine) bool {
	i := len(l.mems)
	if i >= l.n {
		return false
	}
	at := l.slot(i)
	var best *Guest
	bd := qGatherR
	for _, gu := range g.guests {
		if !g.pevFreeGuest(gu) || l.has(gu) || g.lvl.InBowl(gu.pos) {
			continue
		}
		if d := dist(gu.pos, at); d < bd {
			best, bd = gu, d
		}
	}
	if best == nil {
		return false
	}
	m := &pevMem{gu: best, pt: at}
	if !g.pevSendTo(m, at) {
		return false
	}
	l.mems = append(l.mems, &qMem{m: m, joined: g.time, sent: g.time})
	if len(l.mems) > q.maxLine {
		q.maxLine = len(l.mems)
	}
	return true
}

// copNear: a policeman by the entrance.
func (q *twistQueue) copNear(g *Game, p Vec) bool {
	for _, c := range g.cops {
		if !c.medic && c.state != cLeave && dist(c.pos, p) < qCopR {
			return true
		}
	}
	return false
}

func (q *twistQueue) release(ms []*qMem) {
	for _, m := range ms {
		if m.m.mine() {
			pevRelease(m.m, q.rng)
		} else {
			pevForget(m.m)
		}
	}
}

// end: the queue is over; everybody is let go and the next one is rolled.
func (q *twistQueue) end(g *Game) {
	if q.cur != nil {
		q.release(q.cur.mems)
	}
	q.cur = nil
	q.nextAt = g.time + qGapMin + q.rng.Float64()*(qGapMax-qGapMin)
}

func (q *twistQueue) step(g *Game) {
	l := q.cur
	if q.copNear(g, l.gate) { // the police: the line breaks at once
		q.broken++
		g.say(qBreakMsg)
		q.end(g)
		return
	}
	// the ones the game took for something else are forgotten
	keep := l.mems[:0]
	moved := false
	for _, m := range l.mems {
		if !m.m.mine() {
			pevForget(m.m)
			moved = true
			continue
		}
		keep = append(keep, m)
	}
	l.mems = keep
	// the waiting limit
	keep = l.mems[:0]
	for i, m := range l.mems {
		gu := m.m.gu
		walking := gu.state == gGoto
		if g.time-m.joined > qWaitMax || walking && g.time-m.sent > qWalkMax {
			if i > 0 || walking || g.time-m.joined > qWaitMax+6 { // the first one waits for his turn a bit more
				pevRelease(m.m, q.rng)
				if gu.icon == "" {
					gu.icon, gu.iconT = qBoredL[q.rng.Intn(len(qBoredL))], 2.0
				}
				q.bored++
				moved = true
				continue
			}
		}
		keep = append(keep, m)
	}
	l.mems = keep
	// the turn of the first one
	if len(l.mems) > 0 && g.time >= l.nextTurn {
		h := l.mems[0]
		if q.settled(h) {
			gu := h.m.gu
			pevRelease(h.m, q.rng)
			gu.icon, gu.iconT = qTurnL[q.rng.Intn(len(qTurnL))], 1.8
			gu.dir = faceTo(gu.pos, l.gate)
			l.turnAt, l.turnGu = g.time, gu
			l.mems = l.mems[1:]
			q.served++
			moved = true
			l.nextTurn = g.time + qTurnMin + q.rng.Float64()*(qTurnMax-qTurnMin)
		} else if h.m.gu.state != gGoto || g.time-l.nextTurn > 6 {
			l.nextTurn = g.time + 1
		}
	}
	// everybody steps forward
	if moved {
		keep = l.mems[:0]
		for i, m := range l.mems {
			at := l.slot(i)
			m.m.pt = at
			if dist(m.m.gu.pos, at) > 3 {
				if !g.pevSendTo(m.m, at) {
					pevRelease(m.m, q.rng)
					continue
				}
				m.sent = g.time
			}
			keep = append(keep, m)
		}
		l.mems = keep
	}
	// the held ones wait facing the entrance
	for _, m := range l.mems {
		gu := m.m.gu
		if gu.state == gIdle && gu.timer > 1000 {
			m.m.want = gIdle
			m.m.keep()
			gu.dir = faceTo(gu.pos, l.gate)
		}
	}
	// new people at the tail while it lasts
	age := g.time - l.t0
	if age < qSession-qRefillTo && len(l.mems) < l.n && g.time >= l.nextFill {
		q.join(g, l)
		l.nextFill = g.time + qFillGap
	}
	if age >= qSession || len(l.mems) == 0 {
		q.end(g)
	}
}

// settled: he is standing at his slot.
func (q *twistQueue) settled(m *qMem) bool {
	gu := m.m.gu
	return gu.state == gIdle && gu.timer > 1000 && dist(gu.pos, m.m.pt) < 6
}

// sightAt: a guest in the line sees only qPanicR (only a death close to him scares him).
func (q *twistQueue) sightAt(g *Game, from Vec, r float64) float64 {
	if q.cur == nil || r <= qPanicR {
		return r
	}
	for _, m := range q.cur.mems {
		if m.m.gu.pos == from {
			return qPanicR
		}
	}
	return r
}

// guestDraw: the one whose turn it is gives a little hop.
func (q *twistQueue) guestDraw(g *Game, gu *Guest, _ *Vec, yoff *float64, _ *Dir) {
	if l := q.cur; l != nil && l.turnGu == gu && g.time-l.turnAt < 0.6 {
		*yoff -= math.Round(3 * math.Sin((g.time-l.turnAt)/0.6*math.Pi))
	}
}

// drawBack: little posts with a red rope along the side of the line (paint only).
func (q *twistQueue) drawBack(g *Game, dst *ebiten.Image) {
	l := q.cur
	if l == nil {
		return
	}
	side := Vec{-l.dir.Y, l.dir.X} // perpendicular
	var prev Vec
	for i := 0; i <= l.n; i += 2 {
		c := l.slot(i)
		p := Vec{c.X + side.X*10, c.Y + side.Y*10}
		x, y := math.Round(g.wx(p.X)), math.Round(g.wy(p.Y))
		if i > 0 { // the rope, sagging a pixel in the middle
			px, py := math.Round(g.wx(prev.X)), math.Round(g.wy(prev.Y))
			steps := int(math.Max(math.Abs(x-px), math.Abs(y-py)))
			for s := 1; s < steps; s++ {
				k := float64(s) / float64(steps)
				sag := math.Round(2 * math.Sin(k*math.Pi))
				fillRect(dst, math.Round(px+(x-px)*k), math.Round(py+(y-py)*k)-5+sag, 1, 1, rgb(0xc8202c))
			}
		}
		fillRect(dst, x-1, y-7, 2, 8, rgb(0x3a3a44))
		fillRect(dst, x-1, y-8, 2, 1, rgb(0xd8b464))
		fillRect(dst, x-2, y, 4, 1, rgb(0x22222a))
		prev = p
	}
}
