package main

import (
	"flag"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIROS DE NIVEL (v1.4.1): an element that belongs to ONE kind of party and changes how it plays: the tide of the
// beach (twist_tide.go), the swell of the ships (twist_sway.go), zero gravity on the station (twist_zerog.go) and the
// real slipping on the ice and the snow (twist_ice.go). Rules shared by every twist:
//   - own dice (twistDice, never g.rng): the rest of the party rolls exactly as before
//   - NOT a party event: it never enters the plan of partyevents.go nor its average per party
//   - only in its level (match), "sometimes" (chance per party), never in the STEALTH mode nor on the island
//   - nobody is added and g.total is never touched; no wall, door or exit moves; nothing becomes solid
//   - `-twist <id>` (debug) forces it on the party of -level, early, so that a capture sees it
//
// A new twist: a twist_<name>.go with a twistDef registered in init() (twistRegister) whose start returns a
// twistImpl; embed twistNop to get every hook as a no-op and write only the ones it needs.
// ---------------------------------------------------------------------------

// twistImpl: the hooks a running twist may answer. They are called only while it runs, in its own party.
type twistImpl interface {
	tick(g *Game, dt float64)                                        // every frame of play (updatePlay)
	drawBack(g *Game, dst *ebiten.Image)                             // over the floor, under the props and the people
	drawFront(g *Game, dst *ebiten.Image)                            // over the world, under the bubbles and the HUD
	speedMul(g *Game, p *Player) float64                             // the walking speed of a player (1 = untouched)
	guestDraw(g *Game, gu *Guest, pos *Vec, yoff *float64, dir *Dir) // how a guest is drawn (only the drawing)
	camOff(g *Game) Vec                                              // a small offset of the whole world on screen
	on() bool                                                        // the effect is visible right now (tests, captures)
}

// twistNop: every hook doing nothing.
type twistNop struct{}

func (twistNop) tick(*Game, float64)                           {}
func (twistNop) drawBack(*Game, *ebiten.Image)                 {}
func (twistNop) drawFront(*Game, *ebiten.Image)                {}
func (twistNop) speedMul(*Game, *Player) float64               { return 1 }
func (twistNop) guestDraw(*Game, *Guest, *Vec, *float64, *Dir) {}
func (twistNop) camOff(*Game) Vec                              { return Vec{} }
func (twistNop) on() bool                                      { return false }

// twistDef: a kind of twist.
type twistDef struct {
	id      string
	chance  float64                                              // share of its parties that have it (1 = always)
	stealth bool                                                 // also in the STEALTH mode (the ground physics)
	match   func(d *LevelDef) bool                               // is this level its own?
	start   func(g *Game, rng *rand.Rand, forced bool) twistImpl // a party with it begins
}

var twistDefs []*twistDef

func twistRegister(d *twistDef) { twistDefs = append(twistDefs, d) }

func twistByID(id string) *twistDef {
	for _, d := range twistDefs {
		if d.id == id {
			return d
		}
	}
	return nil
}

// twistFor: the twist of this level (nil: none). One kind of party has at most one twist.
func twistFor(d *LevelDef) *twistDef {
	if d == nil {
		return nil
	}
	for _, t := range twistDefs {
		if t.match(d) {
			return t
		}
	}
	return nil
}

// twistIs: the level is the party with that campaign icon, or one of its rolls for the random mode (same title).
func twistIs(d *LevelDef, icon, title string) bool {
	return d != nil && (d.Icon == icon || strings.HasPrefix(d.Title, title))
}

var (
	twistForce string     // -twist <id>: forced on the party of -level (debug)
	twistRng   *rand.Rand // own dice (never g.rng)
	twistSeed  int64      // tests: non-zero = deterministic dice
)

func init() {
	flag.StringVar(&twistForce, "twist", "", "force the level twist <id> on the party of -level: tide, sway, zerog, ice, casino, cheer, queue (twist.go, debug)")
}

func twistDice() *rand.Rand {
	if twistRng == nil {
		sd := twistSeed
		if sd == 0 {
			sd = time.Now().UnixNano()
		}
		twistRng = rand.New(rand.NewSource(sd))
	}
	return twistRng
}

// twistRun: the twist of the party in play. It is a global (like iceLevel) because the walkers' followIce has no
// Game at hand; g tells whose party it is.
type twistRun struct {
	g   *Game
	def *twistDef
	im  twistImpl
}

var twistCur twistRun

// twistReset: a party begins (loadLevel, after the party events): roll this level's twist with the own dice.
func (g *Game) twistReset() {
	twistCur = twistRun{g: g}
	zgLive = nil // zero gravity belongs to its own party (twist_zerog.go)
	twistIceReset()
	if g.lvl == nil || g.levelIdx == specialJurassic {
		return
	}
	d := twistFor(g.lvl.Def)
	if d == nil || (g.stealth && !d.stealth) {
		return
	}
	forced := twistForce == d.id
	rng := twistDice()
	if !forced && d.chance < 1 && rng.Float64() >= d.chance {
		return
	}
	twistCur.def = d
	twistCur.im = d.start(g, rng, forced)
}

// twistNow: the running twist of this game (nil: none).
func (g *Game) twistNow() twistImpl {
	if twistCur.g != g || twistCur.im == nil {
		return nil
	}
	return twistCur.im
}

// twistID: the id of the running twist ("" none).
func (g *Game) twistID() string {
	if g.twistNow() == nil {
		return ""
	}
	return twistCur.def.id
}

func (g *Game) twistTick(dt float64) {
	if t := g.twistNow(); t != nil {
		t.tick(g, dt)
	}
}

func (g *Game) drawTwistBack(dst *ebiten.Image) {
	if t := g.twistNow(); t != nil {
		t.drawBack(g, dst)
	}
}

func (g *Game) drawTwistFront(dst *ebiten.Image) {
	if t := g.twistNow(); t != nil {
		t.drawFront(g, dst)
	}
}

func (g *Game) twistSpeedMul(p *Player) float64 {
	if t := g.twistNow(); t != nil {
		return t.speedMul(g, p)
	}
	return 1
}

func (g *Game) twistGuestDraw(gu *Guest, pos *Vec, yoff *float64, dir *Dir) {
	if t := g.twistNow(); t != nil {
		t.guestDraw(g, gu, pos, yoff, dir)
	}
}

// twistCam: the offset of the world on screen (whole pixels).
func (g *Game) twistCam() Vec {
	if t := g.twistNow(); t != nil {
		o := t.camOff(g)
		return Vec{math.Round(o.X), math.Round(o.Y)}
	}
	return Vec{}
}

// ---- small helpers shared by the twists ---------------------------------------------------------------------

func twistSmooth(x float64) float64 {
	x = clampF(x, 0, 1)
	return x * x * (3 - 2*x)
}

// twistFree: a guest/body may stand at p: inside the level, not in a solid (the walkers' own solids, with a little
// margin around) and not in a pool.
func twistFree(l *Level, p Vec) bool {
	if l == nil || l.Def == nil || p.X < 6 || p.Y < 6 || p.X > l.Def.W-6 || p.Y > l.Def.H-6 {
		return false
	}
	for _, o := range [...]Vec{{0, 0}, {-4, 0}, {4, 0}, {0, -3}, {0, 3}} {
		if l.solidNPC(p.X+o.X, p.Y+o.Y) || l.SolidP(p.X+o.X, p.Y+o.Y) {
			return false
		}
	}
	return !l.InPool(p)
}

// twistNudge moves p by d if the place is free (first the whole step, then each axis); true if it moved.
func twistNudge(l *Level, p *Vec, d Vec) bool {
	for _, s := range [...]Vec{d, {d.X, 0}, {0, d.Y}} {
		if s.X == 0 && s.Y == 0 {
			continue
		}
		n := Vec{p.X + s.X, p.Y + s.Y}
		if twistFree(l, n) {
			*p = n
			return true
		}
	}
	return false
}

// twistBodyFree: a body that nobody is handling (carried, claimed by the police or an ambulance).
func (g *Game) twistBodyFree(b *Body) bool {
	if b.carried || b.claimed != nil || b.resv != nil {
		return false
	}
	for _, pl := range g.players() {
		if pl.carrying == b {
			return false
		}
	}
	return true
}
