package game

import (
	"image/color"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// BAZOOKA (v1.9.1): two or more officers are chasing the player and they SEE him duck into a hiding place (bush,
// closet, stall, dumpster, portable toilet...). One chance in ten (own dice, rolled ONCE per hiding, g.rng never
// moves) that one of them takes out a bazooka: he stops, aims at the refuge for BAZAIM seconds (tube in his
// shoulder, red reticle on the hiding place, "bazooka" line), fires, and the refuge is blown away for the rest of
// the party (pr.gone: it is drawn no more). The blast is only scenery (no damage by itself): the hidden player is
// thrown out where he went in and gets BAZGRACE seconds of escape in which no officer can catch him; then the chase
// goes on as usual. Once per case (it is armed again when the police are gone / a new case starts). Stars, the 20 s
// on scene and the rest of the police rules are not touched. With 2 players it works the same for whoever hid.
// ---------------------------------------------------------------------------

const (
	bazChance = 10   // 1 in 10
	bazAim    = 1.4  // seconds of aiming (the warning)
	bazGrace  = 2.0  // seconds of escape after the blast
	bazSee    = 150. // an officer "sees" him hide when he is chasing and this close
)

var (
	bazRng  *rand.Rand
	bazSeed int64 // tests: non-zero = deterministic dice
)

type bazState struct {
	lvl     *Level
	shooter *Cop
	prop    *Prop
	who     *Player
	aimT    float64
	spent   bool // fired in this case: no second one until the case is over
	graceT  float64
	graceP  *Player
	fired   int // how many bazookas this party (tests)
}

var baz bazState

func bazDice() *rand.Rand {
	if bazRng == nil {
		sd := bazSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0xba2005a
		}
		bazRng = rand.New(rand.NewSource(sd))
	}
	return bazRng
}

func (g *Game) bazSync() {
	if baz.lvl != g.lvl {
		baz = bazState{lvl: g.lvl}
	}
}

// bazChasers: the officers that are on his heels and can see the place.
func (g *Game) bazChasers(p *Player) []*Cop {
	var out []*Cop
	for _, c := range g.cops {
		if c.medic || c.state != cChase || g.copTarget(c) != p {
			continue
		}
		if dist(c.pos, p.pos) < bazSee && g.lvl.LOS(c.pos, p.pos) {
			out = append(out, c)
		}
	}
	return out
}

// bazOnHide: the player p has just gone into the hiding place pr (hideexit.go hideEnter).
func (g *Game) bazOnHide(p *Player, pr *Prop) {
	g.bazSync()
	if g.lvl == nil || g.mode != ModePlay || baz.spent || baz.shooter != nil || pr == nil || pr.gone {
		return
	}
	ch := g.bazChasers(p)
	if len(ch) < 2 {
		return
	}
	if bazDice().Intn(bazChance) != 0 { // the die is rolled once per hiding, only when it could happen
		return
	}
	sh := ch[0]
	for _, c := range ch {
		if dist(c.pos, p.pos) < dist(sh.pos, p.pos) {
			sh = c
		}
	}
	baz.shooter, baz.prop, baz.who, baz.aimT = sh, pr, p, bazAim
	sh.icon, sh.iconT = "¡Bazooka! ¡Sal de ahí!", bazAim+0.4
	sh.dir = faceTo(sh.pos, Vec{pr.X, pr.Y})
	g.snd.Play("alert")
}

// bazHook: the officer who aims stands still (updateCop). True = he does nothing else this frame.
func (g *Game) bazHook(c *Cop) bool {
	return baz.shooter == c && baz.lvl == g.lvl && baz.aimT > 0
}

// bazUpdate: every frame of the play (game.go updatePlay).
func (g *Game) bazUpdate(dt float64) {
	g.bazSync()
	g.bazDemo()
	if baz.graceT > 0 {
		baz.graceT -= dt
		if baz.graceT <= 0 {
			baz.graceP = nil
		}
	}
	if baz.spent && !g.policeCalled && len(g.cops) == 0 { // the case is over: armed again
		baz.spent = false
	}
	if baz.shooter == nil {
		return
	}
	c, pr := baz.shooter, baz.prop
	gone := true
	for _, o := range g.cops {
		if o == c {
			gone = false
		}
	}
	if gone || pr == nil || pr.gone || c.state != cChase {
		baz.shooter, baz.prop, baz.who, baz.aimT = nil, nil, nil, 0 // the officer left / was relieved: no shot
		return
	}
	c.dir = faceTo(c.pos, Vec{pr.X, pr.Y})
	c.moving = false
	baz.aimT -= dt
	if baz.aimT > 0 {
		return
	}
	g.bazFire(c, pr)
}

func (g *Game) bazFire(c *Cop, pr *Prop) {
	p := baz.who
	pr.gone = true
	g.explodeAt(pr.X, pr.Y)
	g.burst(Vec{pr.X, pr.Y - 16}, 24, 110, rgb(0xfff4a0), 0.5, 2, 20)
	g.shake = math.Max(g.shake, 0.6)
	c.icon, c.iconT = "¡FUEGO!", 1.2
	if p != nil && p.hidden && p.hideProp == pr {
		g.hideLeave(p) // thrown out where he went in
		p.cooldown = 0
		baz.graceT, baz.graceP = bazGrace, p
		g.say("¡Han volado tu escondite! ¡Corre!")
	}
	baz.spent = true
	baz.fired++
	baz.shooter, baz.prop, baz.who, baz.aimT = nil, nil, nil, 0
}

// bazGraced: p is in the 2 s of escape: nobody can catch him.
func (g *Game) bazGraced(p *Player) bool {
	return baz.lvl == g.lvl && baz.graceT > 0 && (baz.graceP == nil || baz.graceP == p)
}

// bazDraw: the bazooka on the shoulder of the aiming officer and the reticle on the refuge (draw.go, cops).
func (g *Game) bazDraw(dst *ebiten.Image, c *Cop, cp Vec) {
	if baz.shooter != c || baz.lvl != g.lvl || baz.prop == nil {
		return
	}
	dx := 1.0
	if c.dir == DirLeft {
		dx = -1
	}
	tube := color.RGBA{70, 80, 60, 255}
	x, y := g.wx(cp.X), g.wy(cp.Y)-22
	if dx > 0 {
		fillRect(dst, x-4, y, 18, 4, tube)
		fillRect(dst, x+14, y-1, 3, 6, color.RGBA{50, 50, 50, 255})
	} else {
		fillRect(dst, x-14, y, 18, 4, tube)
		fillRect(dst, x-17, y-1, 3, 6, color.RGBA{50, 50, 50, 255})
	}
	pr := baz.prop
	rx, ry := g.wx(pr.X), g.wy(pr.Y)-10
	if int(baz.aimT*8)%2 == 0 {
		red := color.RGBA{255, 40, 40, 255}
		fillRect(dst, rx-14, ry-14, 10, 2, red)
		fillRect(dst, rx+4, ry-14, 10, 2, red)
		fillRect(dst, rx-14, ry+12, 10, 2, red)
		fillRect(dst, rx+4, ry+12, 10, 2, red)
		fillRect(dst, rx-14, ry-14, 2, 8, red)
		fillRect(dst, rx+12, ry-14, 2, 8, red)
		fillRect(dst, rx-14, ry+6, 2, 8, red)
		fillRect(dst, rx+12, ry+6, 2, 8, red)
	}
}

// bazNow: -baznow (debug): a few frames after the start two officers run at the player, he hides and the die is a hit.
var bazNow bool

func (g *Game) bazDemo() {
	if !bazNow || g.tick < 20 || baz.fired > 0 || baz.shooter != nil || g.lvl == nil || len(g.cops) > 0 {
		return
	}
	st := g.p.pos
	pr := &Prop{Name: "closet", K: propKinds["closet"], X: st.X + 6, Y: st.Y}
	pr.Foot = Rect{pr.X - 13, pr.Y, 26, 4}
	g.lvl.Props = append(g.lvl.Props, pr)
	for i := 0; i < 2; i++ {
		c := &Cop{pos: Vec{st.X - 34 - float64(i)*10, st.Y}, dir: DirRight, state: cChase, maxChase: 99, onSceneT: 1, lastSeen: st}
		g.cops = append(g.cops, c)
	}
	g.policeCalled, g.wanted = true, 20
	for s := int64(1); ; s++ {
		if rand.New(rand.NewSource(s)).Intn(bazChance) == 0 {
			bazRng = rand.New(rand.NewSource(s))
			break
		}
	}
	g.hideEnter(g.p, pr)
}
