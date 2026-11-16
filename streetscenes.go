package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// STREET SCENES (ideas 28-38 of the user): little funny things that happen now and then on the road in front of the
// parties with a street, like the roadworks: a tow truck, a removal van that loses the sofa, the street sweeper, a
// pizza moped that falls, the driving school car, the wedding car, the ice cream van, a duck crossing with her
// ducklings, a peloton of cyclists, a speed camera and a limousine with a red carpet.
//
// They are NOT party events of the frame (partyevents.go): the mean of events per party does not change. Like the
// roadworks they are an element of the street with their OWN dice (sscnDice, never g.rng nor partyDice):
//   - only in the levels where the roadworks fit (rwFits: the street of the police cars, ordinary traffic, normal
//     scales), never in STEALTH, the RETO DE HOY or the island;
//   - the plan of the party is rolled on its first frame: no scene in ~58 % of the parties, one in ~27 %, two at most
//     (sscnPlanFor); never two at the same time and never while a street party event (averia, taxi) is running;
//   - every scene ends by itself and has a hard limit (sscnMaxDur): its vehicles go back to the traffic and its people
//     leave; nothing stays behind.
//
// THE TRAFFIC: the vehicles of a scene are Ambients of kind ambObj with a name "sscn:<id>" that is not a prop
// (drawAmbient draws nothing for them: the scene draws them). While they drive they are in g.amb, so they queue
// behind the other cars, the others queue behind them, they run people over like any car (runOver) and the tank or a
// bomb can destroy them (the scene then ends). While one of them STANDS it is taken out of g.amb (nobody is run over by
// a car that does not move) and the cars behind wait in a queue (streetHold) and honk, like the car out of fuel of
// events_street.go; it starts again only when nobody stands in front of it (streetClear, 4 s at most).
// The people of the scenes (drivers, movers, the owner of the towed car...) are pevPerf of their own: not guests (no
// cap of cap.go is touched), never killed and never counted.
//
// Debug: -scene <id> (sscnFlag) plays that scene 10 s after the start of the level given (-level N); the progress is
// frozen like with every debug flag. -scene list prints the ids.
// ---------------------------------------------------------------------------

const (
	sscnChance1  = 0.42  // a party gets a first scene
	sscnChance2  = 0.35  // ... and then a second one
	sscnFirstMin = 35.0  // the first scene comes between 35 s and 150 s
	sscnFirstVar = 115.0 //
	sscnGapMin   = 70.0  // the second one at least 70 s after the first one
	sscnGapVar   = 60.0
	sscnMaxDur   = 80.0 // hard limit of a scene (s): it is cleaned up whatever it was doing
	sscnRetry    = 5.0  // a scene that could not start tries again 5 s later (3 times)
	sscnPrefix   = "sscn:"
	sscnEnterX   = 100.0 // vehicles come in this far off the screen (like the ambient traffic: -100 / 1060)
	sscnDebugAt  = 10.0  // -scene: the scene starts 10 s in (the bar of the controls covers the lower lane until 16 s)
)

type sscnDef struct {
	ID, Name string
	start    func(g *Game, s *sscnRun) sscnPlay // nil = it cannot start now
}

// sscnPlay: a scene that runs. update returns true when it is over; end cleans up (always called, also when cut).
type sscnPlay interface {
	update(g *Game, s *sscnRun, dt float64) bool
	items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem
	end(g *Game, s *sscnRun)
}

type sscnRun struct {
	def  *sscnDef
	play sscnPlay
	t0   float64
	r    *rand.Rand
}

type sscnPlanned struct {
	id    string
	at    float64
	tries int
}

type sscnState struct {
	lvl  *Level
	plan []*sscnPlanned
	cur  *sscnRun
	done []string // the scenes played in this party (tests)
}

var (
	sscnRegistry []*sscnDef
	sscnRng      *rand.Rand
	sscnSeed     int64 // tests: non-zero = deterministic dice
	sscnOff      bool  // tests: no scenes
	sscnInTests  bool  // tests: roll the real plan under `go test`
	sscnForce    string
	sscnSt       *sscnState
	sscnFlag     = flag.String("scene", "", "debug: play that street scene 10 s after the start of the level (-scene list: the ids)")
)

func registerStreetScene(d *sscnDef) { sscnRegistry = append(sscnRegistry, d) }

func sscnByID(id string) *sscnDef {
	for _, d := range sscnRegistry {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// sscnIDs: the ids, sorted (the list of -scene list).
func sscnIDs() []string {
	var out []string
	for _, d := range sscnRegistry {
		out = append(out, d.ID)
	}
	sort.Strings(out)
	return out
}

func sscnDice() *rand.Rand {
	if sscnRng == nil {
		sd := sscnSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x5c3e7a11
		}
		sscnRng = rand.New(rand.NewSource(sd))
	}
	return sscnRng
}

// sscnDebugID: the scene asked with -scene (or by a test with sscnForce).
func sscnDebugID() string {
	if sscnForce != "" {
		return sscnForce
	}
	if sscnFlag != nil && *sscnFlag != "" && *sscnFlag != "list" {
		return *sscnFlag
	}
	return ""
}

// sscnListFlag: -scene list prints the ids and quits (main.go).
func sscnListFlag() bool {
	if sscnFlag == nil || *sscnFlag == "" {
		return false
	}
	if *sscnFlag == "list" {
		fmt.Println("street scenes:", strings.Join(sscnIDs(), ", "))
		return true
	}
	if sscnByID(*sscnFlag) == nil {
		fmt.Println("unknown street scene", *sscnFlag, "- valid:", strings.Join(sscnIDs(), ", "))
		return true
	}
	return false
}

// sscnFits: the levels with a street where the scenes can come: the same ones as the roadworks but the race circuit
// (its race cars come flat out every second or two: no place for a duck or a removal van).
func sscnFits(def *LevelDef) bool { return rwFits(def) && !raceTrack(def) }

// sscnPlanFor: what this party gets (ids and times). Pure function of the dice: the frequency test rolls it.
func sscnPlanFor(r *rand.Rand) []*sscnPlanned {
	roll1, roll2, t1, gap := r.Float64(), r.Float64(), r.Float64(), r.Float64()
	ids := sscnIDs()
	r.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	if roll1 >= sscnChance1 || len(ids) == 0 {
		return nil
	}
	at := sscnFirstMin + t1*sscnFirstVar
	plan := []*sscnPlanned{{id: ids[0], at: at}}
	if roll2 < sscnChance2 && len(ids) > 1 {
		plan = append(plan, &sscnPlanned{id: ids[1], at: at + sscnGapMin + gap*sscnGapVar})
	}
	return plan
}

// sscnRoll: the plan of the party being played (first frame of the level). The dice are always drawn.
func (g *Game) sscnRoll() []*sscnPlanned {
	plan := sscnPlanFor(sscnDice())
	def := g.lvl.Def
	if sscnOff || g.stealth || g.dc != nil || g.levelIdx == specialJurassic || !sscnFits(def) {
		return nil
	}
	if id := sscnDebugID(); id != "" {
		if sscnByID(id) == nil {
			return nil
		}
		if sscnForce == "" && sscnSeed == 0 { // -scene: the same scene every time (captures)
			sscnRng = rand.New(rand.NewSource(int64(len(id))*7919 + int64(id[0])))
		}
		return []*sscnPlanned{{id: id, at: sscnDebugAt}}
	}
	if testing.Testing() && !sscnInTests {
		return nil
	}
	return plan
}

// sscnActive: the state of the level being played (a new one, with its plan, when the level changed).
func (g *Game) sscnActive() *sscnState {
	if g.lvl == nil {
		return nil
	}
	if sscnSt == nil || sscnSt.lvl != g.lvl {
		sscnSt = &sscnState{lvl: g.lvl}
		sscnSt.plan = g.sscnRoll()
	}
	return sscnSt
}

// sscnStreetBusy: a street party event runs (the car out of fuel, the taxi): a scene waits.
func (g *Game) sscnStreetBusy() bool {
	return g.partyRunning("averia") != nil || g.partyRunning("taxi") != nil
}

// updateStreetScenes (game.go, right after the roadworks and BEFORE the guests and the traffic).
func (g *Game) updateStreetScenes(dt float64) {
	if g.mode != ModePlay {
		return
	}
	st := g.sscnActive()
	if st == nil {
		return
	}
	if run := st.cur; run != nil {
		if run.play.update(g, run, dt) || g.time-run.t0 > sscnMaxDur {
			run.play.end(g, run)
			st.done = append(st.done, run.def.ID)
			st.cur = nil
			if sscnDebugID() != "" && !testing.Testing() {
				fmt.Printf("street scene %s: %.1f s -> %.1f s\n", run.def.ID, run.t0, g.time)
			}
		}
		return
	}
	if len(st.plan) == 0 || g.time < st.plan[0].at || g.sscnStreetBusy() {
		return
	}
	p := st.plan[0]
	def := sscnByID(p.id)
	run := &sscnRun{def: def, t0: g.time, r: rand.New(rand.NewSource(sscnDice().Int63()))}
	if def != nil {
		run.play = def.start(g, run)
	}
	if run.play == nil {
		if p.tries++; p.tries < 3 && def != nil {
			p.at = g.time + sscnRetry
			return
		}
		st.plan = st.plan[1:]
		return
	}
	st.plan = st.plan[1:]
	st.cur = run
}

// streetSceneItems: what the running scene draws (draw.go, with the other items).
func (g *Game) streetSceneItems(dst *ebiten.Image, items []drawItem) []drawItem {
	if sscnSt == nil || sscnSt.lvl != g.lvl || sscnSt.cur == nil {
		return items
	}
	run := sscnSt.cur
	return run.play.items(g, dst, run, items)
}

// sscnRunning: the id of the scene that runs now ("" = none).
func (g *Game) sscnRunning() string {
	if sscnSt == nil || sscnSt.lvl != g.lvl || sscnSt.cur == nil {
		return ""
	}
	return sscnSt.cur.def.ID
}

// ---- the street of a scene ---------------------------------------------------------------------------------

// sscnLane: a lane of the street: its y, the way it drives (+1 right) and the side of the pavement beyond it (+1 below).
type sscnLane struct{ y, dir, sd float64 }

func (g *Game) sscnLanes() []sscnLane {
	ys, dirs := g.streetLanes()
	var out []sscnLane
	for i := range ys {
		sd := 1.0
		if ys[i] < g.lvl.Def.CarFrom.Y {
			sd = -1
		}
		out = append(out, sscnLane{ys[i], dirs[i], sd})
	}
	return out
}

func (g *Game) sscnPickLane(r *rand.Rand) sscnLane {
	ls := g.sscnLanes()
	return ls[r.Intn(len(ls))]
}

// sscnEdge: the y of the edge of the road on the side sd of a lane (the kerb).
func (g *Game) sscnEdge(l sscnLane) float64 { return rwEdgeY(g.lvl.Def, l.y, l.sd) }

// sscnStrip: the y where the people of a scene walk beside a lane: on the asphalt, between the lane and the kerb (a
// moving car runs over whoever is within 11 px of its lane; these people are not guests, so it is only a look).
func (g *Game) sscnStrip(l sscnLane) float64 {
	e := g.sscnEdge(l)
	return math.Round(l.y + (e-l.y)*0.62)
}

// sscnXOK: a place of the street where a scene can stop: away from the roadworks, the parking of the police and the
// screen edges.
func (g *Game) sscnXOK(x float64) bool {
	d := g.lvl.Def
	if x < 200 || x > g.lvl.W-200 {
		return false
	}
	if math.Abs(x-d.CarTo.X) < 110 || d.ParkX1 > d.ParkX0 && x > d.ParkX0-90 && x < d.ParkX1+90 {
		return false
	}
	if run := g.rwActive(); run != nil && math.Abs(x-run.site.hole.X) < 170 {
		return false
	}
	return true
}

// sscnStopX: a random place to stop (ok=false: none).
func (g *Game) sscnStopX(r *rand.Rand) (float64, bool) {
	var xs []float64
	for x := 200.0; x <= g.lvl.W-200; x += 10 {
		if g.sscnXOK(x) {
			xs = append(xs, x)
		}
	}
	if len(xs) == 0 {
		return 0, false
	}
	return xs[r.Intn(len(xs))], true
}

// sscnWorksX: the x of the hole of the roadworks (ok=false: no works).
func (g *Game) sscnWorksX() (float64, bool) {
	if run := g.rwActive(); run != nil {
		return run.site.hole.X, true
	}
	return 0, false
}

// ---- the vehicles of a scene -------------------------------------------------------------------------------

func sscnIsVeh(a *Ambient) bool { return a != nil && strings.HasPrefix(a.name, sscnPrefix) }

// sscnNewVeh: a vehicle of a scene at the start of its lane (not in g.amb yet: sscnEnter puts it there).
func (g *Game) sscnNewVeh(id string, l sscnLane, speed, length float64) *Ambient {
	x := -sscnEnterX
	if l.dir < 0 {
		x = 960 + sscnEnterX
	}
	v := speed * l.dir
	return &Ambient{kind: ambObj, name: sscnPrefix + id, x: x, y: l.y, vx: v, v0: v, phase: 1, stopX: -1e9, length: length}
}

// sscnEnter: it enters the street when the start of its lane is free (false: try again next frame).
func (g *Game) sscnEnter(a *Ambient) bool {
	for _, o := range g.amb {
		if !o.dead && math.Abs(o.y-a.y) < 8 && math.Abs(o.x-a.x) < (o.length+a.length)/2+40 {
			return false
		}
	}
	g.amb = append(g.amb, a)
	return true
}

// sscnArrive: it reached its stop and leaves the lane (the traffic behind waits); a sudden stop is never rammed.
func (g *Game) sscnArrive(a *Ambient, stopX float64) bool {
	dir := math.Copysign(1, a.v0)
	if !ambIn(g, a) || (stopX-a.x)*dir > 1 {
		return false
	}
	if over := (a.x - stopX) * dir; g.streetBehindGap(a) < 30 && over < 80 {
		return false
	}
	ambOut(g, a)
	a.vx = 0
	return true
}

// sscnDepart: back into its lane once nobody stands in its way (true = it drives; 4 s of waiting at most).
func (g *Game) sscnDepart(a *Ambient, dt float64, waited *float64, force bool) bool {
	if a == nil || a.dead || ambIn(g, a) {
		return true
	}
	dir := math.Copysign(1, a.v0)
	if !force && !g.streetClear(a.x, a.y, dir) && *waited < 4 {
		*waited += dt
		return false
	}
	*waited = 0
	a.vx, a.wait = a.v0, 0
	g.amb = append(g.amb, a)
	return true
}

// sscnGone: the vehicle left the street (drove off the screen) or was destroyed.
func (g *Game) sscnGone(a *Ambient) bool { return a == nil || a.dead || !ambIn(g, a) }

// sscnPark: the end of a scene: a vehicle still standing goes back to its lane (it drives off by itself); one that
// never got into the street is simply dropped.
func (g *Game) sscnPark(a *Ambient, entered bool) {
	if a == nil || a.dead {
		return
	}
	if entered && !ambIn(g, a) {
		var w float64
		g.sscnDepart(a, 0, &w, true)
	}
}

// sscnHoldBehind: the queue behind a standing vehicle (and its honks).
func (g *Game) sscnHoldBehind(a *Ambient, h *streetHonk, r *rand.Rand) {
	if a == nil || a.dead || ambIn(g, a) {
		return
	}
	h.update(g, r, g.streetHold(a.x, a.y, math.Copysign(1, a.v0), a.length))
}

// ---- the people of a scene ---------------------------------------------------------------------------------

// sscnWalk: a person of a scene walks his path at his own speed; true = arrived.
func sscnWalk(pf *pevPerf, speed, dt float64) bool {
	m, arr := follow(&pf.pos, &pf.dir, &pf.path, speed, dt)
	pf.moving = m
	if m {
		pf.anim += dt * stridePhase(speed*paceK)
	}
	return arr
}

// sscnPerson: a person of a scene (generic look, or dressed by the scene).
func sscnPerson(r *rand.Rand, at Vec, d Dir, dress func(*CharSpec)) *pevPerf {
	spec := genericSpec(r)
	spec.Name, spec.DisplayName = "", ""
	spec.Weapon, spec.Carry, spec.Ride = 0, 0, 0
	if dress != nil {
		dress(&spec)
	}
	return newPevPerf(spec, at, d)
}

// sscnDrawPerson: the person in an animation (walking or running while on the move).
func (g *Game) sscnDrawPerson(dst *ebiten.Image, pf *pevPerf, anim int, phase float64, run bool) {
	if pf == nil || pf.dead {
		return
	}
	if pf.moving {
		anim, phase = AnimWalk, pf.anim
		if run {
			anim = AnimRun
		}
	}
	g.drawActor(dst, pf.cs, anim, phase, pf.pos, pf.dir, 0, false)
}

// sscnSay: a line of a scene over a point (a world bubble, shown for dur seconds).
func (g *Game) sscnSay(pos Vec, txt string, dur float64) { g.bubbleAt(pos, txt, dur) }

// sscnLog: a line for the captures of -scene (never in tests nor in a normal party).
func (g *Game) sscnLog(format string, a ...any) {
	if sscnFlag != nil && *sscnFlag != "" && !testing.Testing() {
		fmt.Printf("street scene t=%.1f: "+format+"\n", append([]any{g.time}, a...)...)
	}
}

func sscnDirOf(dir float64) Dir {
	if dir < 0 {
		return DirLeft
	}
	return DirRight
}
