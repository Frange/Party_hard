package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// PERSECUCIÓN COLECTIVA (v1.9.3): "everybody against you", a piece that any party can reuse (the LABERINTONTO is the first
// user, maze_play.go; another batch will give it to existing parties). A chaseCrowd holds the guests that may hunt the
// players, tells them apart by WAVE (zone), and runs the whole hunt:
//
//   - a member that is awake (his wave is on, cfg.Awake) notices a player when he SEES him (line of sight within cfg.See)
//     or HEARS him (the walking distance, along the corridors, is within cfg.Hear); the first to notice shouts, and every
//     awake member within cfg.Shout of the shouter wakes up a moment later (a different delay each, so they do not move
//     as one);
//   - the hunters walk along the real corridors: one flow field (a BFS over the navigation grid of the level, 8 px cells)
//     is grown from every player (refreshed when the player changes cell, never more than every 0.15 s) and every hunter
//     only reads it: no path search per hunter, no getting stuck on a hedge (the field routes round every solid the
//     level knows). The hunter walks towards the farthest cell of the downhill chain that he can reach in a straight
//     line, and straight at the player when he sees him;
//   - at cfg.Reach he stops, winds up (a red ring on the floor where the blow will land, WindT s: the player can hit
//     first or step away), strikes (StrikeT) and recovers (RecoverT); at most cfg.MaxStrike hunters wind up at once, the
//     others wait a step away;
//   - a hunter that cannot perceive any player for cfg.GiveUp s gives up and goes back to the party (and sleeps for 3 s).
//
// The hit itself is cfg.Hit (the party decides what a blow does). Nothing here knows about hedges or mazes.
// ---------------------------------------------------------------------------

type chaseCfg struct {
	Speed, See, Hear, Shout, Reach float64
	WindT, StrikeT, RecoverT       float64
	HitR                           float64
	MaxStrike                      int
	GiveUp                         float64
	MaxChase                       func() int                           // most hunters on the chase at once (nil = no limit); the rest keep wandering (v1.9.204)
	EnrolGap                       float64                              // seconds between two enrolments, so they arrive one by one
	Awake                          func(zone int) bool                  // is this wave on? (nil = always)
	Hit                            func(p *Player, from Vec, gu *Guest) // the blow lands on a player
}

const (
	chIdle = iota
	chRun
	chWind
	chStrike
	chRecover
)

type chaseMem struct {
	gu     *Guest
	zone   int
	st     int
	t      float64 // time in the state
	unseen float64
	delay  float64 // the shout: he wakes up when it runs out
	woken  bool
	lock   Vec
	cool   float64 // g.time until he can be enrolled again
	tgt    *Player
	look   int // frames since the descent was read
	wp     Vec // the waypoint of the descent
	hasWp  bool
	still  float64 // seconds without getting anywhere while running (the nudge of moveToward)
}

// chaseField: the walking distance (in 8 px navigation cells) from a player to every cell (-1 = no way).
type chaseField struct {
	dist   []int32
	cx, cy int
	age    float64
	ok     bool
}

type chaseCrowd struct {
	cfg    chaseCfg
	mem    map[*Guest]*chaseMem
	list   []*chaseMem
	enrolT float64 // g.time of the last enrolment
	field  map[*Player]*chaseField
	queue  []int32
	soundT float64
}

func newChaseCrowd(cfg chaseCfg) *chaseCrowd {
	return &chaseCrowd{cfg: cfg, mem: map[*Guest]*chaseMem{}, field: map[*Player]*chaseField{}}
}

// add: this guest belongs to the crowd (zone = his wave).
func (c *chaseCrowd) add(gu *Guest, zone int) {
	if c.mem[gu] != nil {
		return
	}
	m := &chaseMem{gu: gu, zone: zone}
	c.mem[gu] = m
	c.list = append(c.list, m)
}

// hunting: how many members are on the hunt now (running, winding up or striking).
func (c *chaseCrowd) hunting() int {
	n := 0
	for _, m := range c.list {
		if m.st != chIdle && !m.gu.out() {
			n++
		}
	}
	return n
}

// striking: members winding up or striking.
func (c *chaseCrowd) striking() int {
	n := 0
	for _, m := range c.list {
		if (m.st == chWind || m.st == chStrike) && !m.gu.out() {
			n++
		}
	}
	return n
}

// huntingAt: the positions of the members that hunt (the hints of the party use them).
func (c *chaseCrowd) huntingAt() []Vec {
	var out []Vec
	for _, m := range c.list {
		if m.st != chIdle && !m.gu.out() {
			out = append(out, m.gu.pos)
		}
	}
	return out
}

// refresh grows the flow field of a player (or keeps the one of the last 0.15 s while he stays in his cell).
func (c *chaseCrowd) refresh(l *Level, p *Player, dt float64) *chaseField {
	f := c.field[p]
	if f == nil {
		f = &chaseField{}
		c.field[p] = f
	}
	f.age += dt
	s := l.NearestFree(p.pos)
	cx, cy := l.cellOf(s)
	if f.ok && f.cx == cx && f.cy == cy && f.age < 0.5 || f.ok && f.age < 0.15 {
		return f
	}
	f.age, f.cx, f.cy = 0, cx, cy
	if len(f.dist) != l.cw*l.ch {
		f.dist = make([]int32, l.cw*l.ch)
	}
	for i := range f.dist {
		f.dist[i] = -1
	}
	if !l.cellFree(cx, cy) {
		f.ok = true
		return f
	}
	q := c.queue[:0]
	start := int32(cy*l.cw + cx)
	f.dist[start] = 0
	q = append(q, start)
	for h := 0; h < len(q); h++ {
		cur := q[h]
		x, y := int(cur)%l.cw, int(cur)/l.cw
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if !l.cellFree(nx, ny) {
				continue
			}
			ni := int32(ny*l.cw + nx)
			if f.dist[ni] >= 0 {
				continue
			}
			f.dist[ni] = f.dist[cur] + 1
			q = append(q, ni)
		}
	}
	c.queue = q
	f.ok = true
	return f
}

// walkDist: the walking distance in pixels from a point to the player of the field (-1 = no way).
func (f *chaseField) walkDist(l *Level, p Vec) float64 {
	if !f.ok || len(f.dist) == 0 {
		return -1
	}
	cx, cy := l.cellOf(p)
	if !l.cellFree(cx, cy) {
		s := l.NearestFree(p)
		cx, cy = l.cellOf(s)
	}
	if !l.cellFree(cx, cy) {
		return -1
	}
	d := f.dist[cy*l.cw+cx]
	if d < 0 {
		return -1
	}
	return float64(d) * navCell
}

// next: the cell to step to from (cx,cy): the neighbour with the lowest distance (a diagonal only when both of its sides
// are free). ok=false at the player's cell or when there is no way.
func (f *chaseField) next(l *Level, cx, cy int) (int, int, bool) {
	cur := f.dist[cy*l.cw+cx]
	if cur <= 0 {
		return cx, cy, false
	}
	bx, by, bd := cx, cy, cur
	for _, d := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		nx, ny := cx+d[0], cy+d[1]
		if !l.cellFree(nx, ny) {
			continue
		}
		if d[0] != 0 && d[1] != 0 && (!l.cellFree(cx+d[0], cy) || !l.cellFree(cx, cy+d[1])) {
			continue
		}
		nd := f.dist[ny*l.cw+nx]
		if nd >= 0 && nd < bd {
			bx, by, bd = nx, ny, nd
		}
	}
	return bx, by, bd < cur
}

// nearestAlive: the player closest to a point that is on his feet and not hidden.
func (g *Game) chaseTarget(from Vec) *Player {
	var best *Player
	bd := math.MaxFloat64
	for _, p := range g.players() {
		if p == nil || p.dead || p.hidden {
			continue
		}
		if d := dist(from, p.pos); d < bd {
			best, bd = p, d
		}
	}
	return best
}

// tick: every frame, once (before the guests move): the fields of the live players.
func (c *chaseCrowd) tick(g *Game, dt float64) {
	if c.soundT > 0 {
		c.soundT -= dt
	}
	for _, p := range g.players() {
		if p != nil && !p.dead {
			c.refresh(g.lvl, p, dt)
		}
	}
}

// step: the hook of updateGuest. True = this guest is hunting and took the frame.
func (c *chaseCrowd) step(g *Game, gu *Guest, dt float64) bool {
	m := c.mem[gu]
	if m == nil || gu.out() || g.mode != ModePlay {
		return false
	}
	cfg := c.cfg
	awake := cfg.Awake == nil || cfg.Awake(m.zone)
	if m.st == chIdle {
		if !awake || g.time < m.cool || gu.state == gLift || gu.state == gZombie || gu.perf != "" {
			return false
		}
		tg := g.chaseTarget(gu.pos)
		if tg == nil {
			return false
		}
		seen := dist(gu.pos, tg.pos) < cfg.See && g.sees(gu.pos, gu.dir, tg.pos, cfg.See, -2)
		heard := false
		if !seen {
			if f := c.field[tg]; f != nil {
				if wd := f.walkDist(g.lvl, gu.pos); wd >= 0 && wd <= cfg.Hear {
					heard = true
				}
			}
		}
		if m.woken && m.delay > 0 {
			m.delay -= dt
			if m.delay > 0 {
				return false
			}
			seen = true
		}
		if !seen && !heard {
			return false
		}
		if cfg.MaxChase != nil && c.active() >= cfg.MaxChase() {
			return false // the pack is full: he keeps wandering and joins when a hunter gives up or dies
		}
		if g.time < c.enrolT+cfg.EnrolGap {
			return false // one by one, never all in the same breath
		}
		c.enrol(g, m, tg, !m.woken)
	}
	return c.run(g, m, dt)
}

// enrol: the member starts to hunt; the first one shouts and wakes the awake members around him.
func (c *chaseCrowd) enrol(g *Game, m *chaseMem, tg *Player, shout bool) {
	gu := m.gu
	c.enrolT = g.time
	m.st, m.t, m.unseen, m.woken, m.tgt = chRun, 0, 0, false, tg
	gu.state, gu.timer, gu.path = gIdle, 0, nil
	gu.icon, gu.iconT = "!", 1
	if c.soundT <= 0 {
		g.snd.Play("alert")
		c.soundT = 0.8
	}
	if !shout {
		return
	}
	for _, o := range c.list {
		if o == m || o.st != chIdle || o.gu.out() || o.woken || g.time < o.cool {
			continue
		}
		if c.cfg.Awake != nil && !c.cfg.Awake(o.zone) {
			continue
		}
		if dist(o.gu.pos, gu.pos) <= c.cfg.Shout && g.lvl.LOS(o.gu.pos, gu.pos) { // the shout does not cross the hedges (v1.9.204)
			o.woken, o.delay = true, 0.15+0.45*float64((len(c.list)+int(o.gu.pos.X)+int(o.gu.pos.Y))%10)/10
		}
	}
}

// drop: the member stops hunting and goes back to the party.
func (c *chaseCrowd) drop(g *Game, m *chaseMem) {
	gu := m.gu
	m.st, m.t, m.hasWp, m.tgt = chIdle, 0, false, nil
	m.cool = g.time + 3
	gu.state, gu.timer, gu.path, gu.icon = gIdle, 1+float64(int(gu.pos.X)%3), nil, ""
}

// run: one frame of a hunter.
func (c *chaseCrowd) run(g *Game, m *chaseMem, dt float64) bool {
	cfg, gu := c.cfg, m.gu
	m.t += dt
	gu.moving = false
	tg := m.tgt
	if tg == nil || tg.dead || tg.hidden {
		tg = g.chaseTarget(gu.pos)
		m.tgt = tg
	}
	if tg == nil { // nobody left to hunt
		c.drop(g, m)
		return false
	}
	d := dist(gu.pos, tg.pos)
	switch m.st {
	case chRun:
		if d < cfg.See*1.5 && g.sees(gu.pos, gu.dir, tg.pos, cfg.See*1.5, -2) {
			m.unseen = 0
		} else if wd := c.walkDist(g, tg, gu.pos); wd >= 0 && wd <= cfg.Hear*1.6 {
			m.unseen = 0
		} else {
			m.unseen += dt
			if m.unseen > cfg.GiveUp {
				c.drop(g, m)
				return false
			}
		}
		if d < cfg.Reach {
			if c.striking() < cfg.MaxStrike {
				u := Vec{(tg.pos.X - gu.pos.X) / math.Max(1, d), (tg.pos.Y - gu.pos.Y) / math.Max(1, d)}
				m.lock = Vec{gu.pos.X + u.X*math.Min(d, 14), gu.pos.Y + u.Y*math.Min(d, 14)}
				m.st, m.t = chWind, 0
				gu.dir = faceTo(gu.pos, tg.pos)
				gu.icon, gu.iconT = "!", 0.3
			}
			return true // too close to walk on (or waiting for his turn)
		}
		c.moveToward(g, m, tg, dt)
	case chWind:
		gu.icon, gu.iconT = "!", 0.1
		if m.t >= cfg.WindT {
			m.st, m.t = chStrike, 0
			gu.stabT = 0.3
			g.snd.Play("thud")
			for _, p := range g.players() {
				if p != nil && !p.dead && dist(p.pos, m.lock) < cfg.HitR+4 && cfg.Hit != nil {
					cfg.Hit(p, gu.pos, gu)
				}
			}
		}
	case chStrike:
		if m.t >= cfg.StrikeT {
			m.st, m.t = chRecover, 0
		}
	case chRecover:
		if m.t >= cfg.RecoverT {
			m.st, m.t, m.hasWp = chRun, 0, false
		}
	}
	return true
}

// walkDist: the walking distance of a point to a player (-1 = unknown).
func (c *chaseCrowd) walkDist(g *Game, tg *Player, p Vec) float64 {
	if f := c.field[tg]; f != nil {
		return f.walkDist(g.lvl, p)
	}
	return -1
}

// moveToward: one frame of walking along the flow field of the target.
func (c *chaseCrowd) moveToward(g *Game, m *chaseMem, tg *Player, dt float64) {
	gu, l := m.gu, g.lvl
	if f := c.field[tg]; f != nil && f.ok {
		if g.sees(gu.pos, gu.dir, tg.pos, c.cfg.See, -2) && l.clearLine(gu.pos, tg.pos) && l.clearFoot(gu.pos, tg.pos) {
			gu.path = []Vec{tg.pos} // in plain sight: straight at him
		} else {
			m.look--
			if m.look <= 0 || len(gu.path) == 0 {
				m.look = 6
				cx, cy := l.cellOf(gu.pos)
				if !l.cellFree(cx, cy) {
					cx, cy = l.cellOf(l.NearestFree(gu.pos))
				}
				best, ok := Vec{}, false
				first := Vec{}
				x, y := cx, cy
				for s := 0; s < 7; s++ {
					nx, ny, mv := f.next(l, x, y)
					if !mv {
						break
					}
					x, y = nx, ny
					cc := cellCenter(x, y)
					if s == 0 {
						first = cc
					}
					// v1.9.204: the straight line must fit his FEET (the 8x5 box), not only the nav cells: a line that
					// grazes a hedge corner made him creep along it a hair a frame.
					if l.clearLine(gu.pos, cc) && l.clearFoot(gu.pos, cc) && !l.SolidP(cc.X, cc.Y) {
						best, ok = cc, true
					}
				}
				if !ok && first != (Vec{}) { // no straight line fits his feet: round the corner by the axes, or by the middle of his cell
					switch {
					case !l.SolidP(first.X, first.Y) && l.clearFoot(gu.pos, Vec{gu.pos.X, first.Y}) && l.clearFoot(Vec{gu.pos.X, first.Y}, first):
						gu.path, ok = []Vec{{gu.pos.X, first.Y}, first}, true
					case !l.SolidP(first.X, first.Y) && l.clearFoot(gu.pos, Vec{first.X, gu.pos.Y}) && l.clearFoot(Vec{first.X, gu.pos.Y}, first):
						gu.path, ok = []Vec{{first.X, gu.pos.Y}, first}, true
					default:
						mid := cellCenter(cx, cy)
						if !l.SolidP(mid.X, mid.Y) {
							gu.path, ok = []Vec{mid, first}, true
						} else {
							gu.path, ok = []Vec{first}, true
						}
					}
					if ok {
						c.walkStep(g, m, gu, dt)
						return
					}
				}
				if ok {
					gu.path = []Vec{best}
				} else if len(gu.path) == 0 {
					gu.path = l.Path(gu.pos, tg.pos) // no way known (a cell off the grid): the ordinary search
				}
			}
		}
	}
	c.walkStep(g, m, gu, dt)
}

// walkStep: one frame along gu.path, then the slide (below).
func (c *chaseCrowd) walkStep(g *Game, m *chaseMem, gu *Guest, dt float64) {
	before := gu.pos
	gu.walk(c.cfg.Speed, dt)
	gu.anim += dt * 8
	c.slide(g, m, before)
}

// slide (v1.9.204): the hunter never ends a step with his feet inside a hedge (the walk is a straight line and does not
// know the hedges: the guest settler used to snap him out and wipe his path every frame, so he stood still against a
// corner). If the step enters a solid he keeps the part of it that is free, axis by axis; and if he made no progress for
// a third of a second he is pushed to the middle of his cell (the nearest free spot) and walks on from there.
func (c *chaseCrowd) slide(g *Game, m *chaseMem, before Vec) {
	gu, l := m.gu, g.lvl
	if l.SolidP(gu.pos.X, gu.pos.Y) && !l.SolidP(before.X, before.Y) {
		np := gu.pos
		switch {
		case !l.SolidP(np.X, before.Y):
			gu.pos = Vec{np.X, before.Y}
		case !l.SolidP(before.X, np.Y):
			gu.pos = Vec{before.X, np.Y}
		default:
			gu.pos = before
		}
		gu.path = nil
		m.look = 0
	}
	if dist(gu.pos, before) < 0.05 {
		m.still += 1.0 / 60
	} else {
		m.still = 0
	}
	if m.still > 0.33 {
		m.still = 0
		if f := l.NearestFree(gu.pos); f != gu.pos {
			gu.pos = Vec{gu.pos.X + math.Max(-1.5, math.Min(1.5, f.X-gu.pos.X)), gu.pos.Y + math.Max(-1.5, math.Min(1.5, f.Y-gu.pos.Y))}
		}
		gu.path = nil
		m.look = 0
	}
}

// busy: is this guest on the chase (the guest settler must leave him alone)?
func (c *chaseCrowd) busy(gu *Guest) bool {
	m := c.mem[gu]
	return m != nil && m.st != chIdle
}

// drawTelegraph: the red ring of every blow that is about to land (on the floor, under the characters' feet). Pixels
// only: the ring is drawn as short dashes at integer positions.
func (c *chaseCrowd) drawTelegraph(g *Game, dst *ebiten.Image) {
	for _, m := range c.list {
		if m.st != chWind || m.gu.out() {
			continue
		}
		k := math.Min(1, m.t/c.cfg.WindT)
		r := c.cfg.HitR
		col := color.RGBA{255, uint8(70 + 60*k), 50, uint8(120 + 110*k)}
		cx, cy := g.wx(m.lock.X), g.wy(m.lock.Y)
		for a := 0.0; a < 2*math.Pi; a += 0.35 {
			fillRect(dst, math.Round(cx+math.Cos(a)*r), math.Round(cy+math.Sin(a)*r*0.7), 2, 2, col)
		}
	}
}

// active: the hunters on the chase now (running, winding up, striking or recovering).
func (c *chaseCrowd) active() int {
	n := 0
	for _, m := range c.list {
		if m.st != chIdle && !m.gu.out() {
			n++
		}
	}
	return n
}
