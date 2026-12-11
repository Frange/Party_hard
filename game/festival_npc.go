package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE NPC OF THE FESTIVAL: one per party (Papá Noer, Bruja Pirula, Cupito, Doña Comparsa, Don Campanada). It is NOT a
// guest: it is not in g.guests, it is never counted in BAJAS nor in the cap, nobody can stab it, the police ignore it.
// It wanders over free ground and, when a player comes close, gives him a GIFT picked with the festival's own dice:
//   - caramelos: +20, +40 or +60 points
//   - impunidad: the police and the guests cannot see him for festImpT seconds (never more than festImpMax at once)
//   - disfraz: impunity for half of that and +30 points, with a burst of confetti
// A player gets at most festGiftMax gifts per party and one every festGiftGap seconds.
// ---------------------------------------------------------------------------

type festNPC struct {
	cs        *CharSet
	rng       *rand.Rand
	pos       Vec
	target    Vec
	dir       Dir
	moving    bool
	wait      float64
	stuck     int
	say       string
	sayT      float64
	greetCool float64
}

const (
	festNPCSpeed   = 26.0 // px/s
	festNPCNear    = 52.0 // a player this close makes it stop and greet
	festNPCGiveAt  = 24.0 // ...and this close, it gives
	festNPCFarFrom = 90.0 // it appears at least this far from the players
)

// festNPCFree: ground the NPC may stand on: free, and clear of the HUD panel (its name tag rises 60 px over his feet).
func festNPCFree(l *Level, p Vec) bool {
	if p.X < 260 && p.Y < 175 || p.X > 780 && p.Y < 115 {
		return false
	}
	return twistFree(l, p)
}

// festNPCSpec: the look of the NPC of each festival (noOverride: no edited drawing is looked for by name).
func festNPCSpec(id string) *CharSpec {
	r := rand.New(rand.NewSource(77))
	var s CharSpec
	switch id {
	case "navidad":
		s = presetSanta(r)
	case "halloween":
		s = mk(r, "witch")
		s.Female, s.Skin, s.Hair, s.Hair2 = true, hx(0x8ac060), hx(0x14101a), HairLong
		s.Top, s.Shirt, s.Pants, s.Shoes = TopDress, hx(0x2a1840), hx(0x2a1840), hx(0x14101a)
		s.Hat, s.HatCol = HatWizard, hx(0x2a1840)
	case "valentin":
		s = mk(r, "cupid")
		s.Skin, s.Hair, s.Hair2 = hx(0xf0c8a8), hx(0xf0d060), HairCurly
		s.Top, s.Shirt, s.Pants, s.Shoes = TopTank, hx(0xf8f0f4), hx(0xf8f0f4), hx(0xf06a9a)
		s.Cape, s.Body = hx(0xffd0e0), BodySlim
	case "carnaval":
		s = mk(r, "comparsa")
		s.Female, s.Hair2, s.Hair = true, HairCurly, hx(0xe0409a)
		s.Top, s.Shirt, s.Shirt2, s.Pattern, s.Pants, s.Shoes = TopTee, hx(0x30c0d0), hx(0xe8c840), 2, hx(0x9a5ae0), hx(0xe8c840)
		s.Hat, s.HatCol = HatPartyCone, hx(0xe0409a)
	default:
		s = mk(r, "campanada")
		s.Skin, s.Hair = hx(0xe8c0a0), hx(0xd8d8e0)
		s.Top, s.Shirt, s.Shirt2, s.Accent, s.Pants, s.Shoes = TopSuit, hx(0x14101a), hx(0xf4f4f8), hx(0xe8c840), hx(0x14101a), hx(0x14101a)
		s.Hat, s.HatCol, s.Beard = HatTopHat, hx(0x14101a), BeardMustache
	}
	s.Name, s.noOverride = "fest_"+id, true
	return &s
}

// festSpawnNPC: put the NPC on free ground, away from the players.
func (g *Game) festSpawnNPC(rng *rand.Rand) {
	f := &festCur
	l := g.lvl
	d := l.Def
	n := &festNPC{cs: newCharSet(festNPCSpec(f.def.id)), rng: rand.New(rand.NewSource(rng.Int63())), dir: DirDown}
	var best Vec
	have := false
	for try := 0; try < 300; try++ {
		p := Vec{math.Round(40 + rng.Float64()*(d.W-80)), math.Round(60 + rng.Float64()*(d.H-100))}
		if !festNPCFree(l, p) {
			continue
		}
		far := true
		for _, pl := range g.players() {
			if pl != nil && dist(pl.pos, p) < festNPCFarFrom {
				far = false
			}
		}
		if far {
			best, have = p, true
			break
		}
		if !have {
			best = p
		}
	}
	if best == (Vec{}) {
		best = d.Start
	}
	n.pos, n.target = best, best
	f.npc = n
}

// festNPCPick: a new place to walk to.
func (n *festNPC) festNPCPick(g *Game) {
	d := g.lvl.Def
	for try := 0; try < 40; try++ {
		p := Vec{math.Round(40 + n.rng.Float64()*(d.W-80)), math.Round(60 + n.rng.Float64()*(d.H-100))}
		if festNPCFree(g.lvl, p) && dist(p, n.pos) > 40 {
			n.target, n.stuck = p, 0
			return
		}
	}
	n.target = n.pos
}

func festDirOf(dx, dy float64, def Dir) Dir {
	if dx == 0 && dy == 0 {
		return def
	}
	if math.Abs(dx) > math.Abs(dy) {
		if dx > 0 {
			return DirRight
		}
		return DirLeft
	}
	if dy > 0 {
		return DirDown
	}
	return DirUp
}

// festBye: what the NPC says after a gift (Spanish; translated by tr).
var festBye = map[string]string{
	"navidad": "¡Feliz Navidad!", "halloween": "¡Buuu! ¡Disfruta!", "valentin": "¡Amor para todos!",
	"carnaval": "¡Viva el Carnaval!", "nuevo": "¡Feliz Año!",
}

// festNPCTick: walk, greet and give.
func (g *Game) festNPCTick(f *festRun, dt float64) {
	n := f.npc
	if n == nil {
		return
	}
	if n.sayT > 0 {
		n.sayT -= dt
		if n.sayT <= 0 {
			n.say = ""
		}
	}
	if n.greetCool > 0 {
		n.greetCool -= dt
	}
	var near *Player
	nd := 1e9
	for _, p := range g.players() {
		if p != nil && !p.dead {
			if d := dist(p.pos, n.pos); d < nd {
				near, nd = p, d
			}
		}
	}
	if near != nil && nd < festNPCNear {
		n.moving = false
		n.dir = festDirOf(near.pos.X-n.pos.X, near.pos.Y-n.pos.Y, n.dir)
		if n.say == "" && n.greetCool <= 0 {
			n.say, n.sayT, n.greetCool = f.def.hello, 3.2, 10
		}
		if nd < festNPCGiveAt {
			g.festGive(f, near)
		}
		return
	}
	if n.wait > 0 {
		n.wait -= dt
		n.moving = false
		return
	}
	dx, dy := n.target.X-n.pos.X, n.target.Y-n.pos.Y
	dd := math.Hypot(dx, dy)
	if dd < 4 {
		n.wait = 1 + n.rng.Float64()*2.5
		n.festNPCPick(g)
		return
	}
	step := math.Min(dd, festNPCSpeed*dt)
	if np := (Vec{n.pos.X + dx/dd*step, n.pos.Y + dy/dd*step}); festNPCFree(g.lvl, np) && twistNudge(g.lvl, &n.pos, Vec{dx / dd * step, dy / dd * step}) {
		n.moving = true
		n.dir = festDirOf(dx, dy, n.dir)
		n.stuck = 0
		return
	}
	n.moving = false
	if n.stuck++; n.stuck > 6 {
		n.festNPCPick(g)
	}
}

// festGive: the gift of the NPC to a player (limits: festGiftMax per party, festGiftGap between gifts).
func (g *Game) festGive(f *festRun, p *Player) {
	i := g.playerIndex(p)
	if i < 0 || i > 1 || f.gifts[i] >= festGiftMax || f.cool[i] > 0 {
		return
	}
	f.gifts[i]++
	f.cool[i] = festGiftGap
	rng := festDice()
	at := Vec{p.pos.X, p.pos.Y}
	kind := rng.Intn(100)
	label := ""
	switch {
	case kind < 45:
		n := []int{20, 40, 60}[rng.Intn(3)]
		g.points += n
		label = "+" + itoa(n) + " caramelos"
	case kind < 75:
		f.imp[i] = math.Min(festImpMax, f.imp[i]+festImpT)
		label = "¡Impunidad!"
	default:
		f.imp[i] = math.Min(festImpMax, f.imp[i]+festImpT/2)
		g.points += 30
		label = "¡Disfraz! +30"
		g.burst(Vec{p.pos.X, p.pos.Y - 16}, 18, 70, f.def.col, 0.7, 2, 0)
	}
	g.floats = append(g.floats, floatText{pos: Vec{at.X, at.Y - 30}, txt: label, t: 1.8, col: rgb(0xffe060)})
	g.snd.Play("spark")
	f.npc.say, f.npc.sayT = festBye[f.def.id], 2.6
}

// festDrawNPC: the NPC with the people (it never wears a costume: festWearer is false for it).
func (g *Game) festDrawNPC(dst *ebiten.Image, f *festRun) {
	n := f.npc
	if n == nil {
		return
	}
	anim, phase := AnimDance0+int(f.def.id[0])%6, f.t*7
	if n.moving {
		anim, phase = AnimWalk, f.t*8
	}
	g.drawFestHalo(dst, f, 1, false) // under him (festival_halo.go)
	g.drawActor(dst, n.cs, anim, phase, n.pos, n.dir, 0, false)
}

// festImpMarks: a ring of sparks over each player while his impunity runs (he cannot be seen).
func (g *Game) festImpMarks(dst *ebiten.Image, f *festRun) {
	for _, p := range g.players() {
		i := g.playerIndex(p)
		if p == nil || i < 0 || i > 1 || f.imp[i] <= 0 {
			continue
		}
		cx, cy := g.wx(p.pos.X), g.wy(p.pos.Y)-charBase*g.charSc-4
		for k := 0; k < 6; k++ {
			a := f.t*3 + float64(k)*math.Pi/3
			fa := 1.0
			if f.imp[i] < 1.5 && int(f.t*8)%2 == 0 { // about to end: blinks
				fa = 0.3
			}
			fillRect(dst, math.Round(cx+math.Cos(a)*9), math.Round(cy+math.Sin(a)*3), 2, 2, color.RGBA{uint8(255 * fa), uint8(224 * fa), uint8(96 * fa), uint8(255 * fa)})
		}
	}
}

// festBox: the screen box of a text (bubble paper), kept inside the screen with the 16 px margin.
func (g *Game) festBox(s string, cx, bottom float64) (x, y, w, h float64) {
	w, h = g.bubbleFor(s, 1, 6, 4, false)
	x = math.Round(cx - w/2)
	y = math.Round(bottom - h)
	x = math.Max(16, math.Min(x, screenW-16-w))
	y = math.Max(16, y)
	return
}

// festNPCBubble: the name tag over the NPC and, when he speaks, the bubble over it. Whole scales, centred by the ink.
func (g *Game) festNPCBubble(dst *ebiten.Image, f *festRun) {
	n := f.npc
	if n == nil {
		return
	}
	cx := g.wx(n.pos.X)
	head := g.wy(n.pos.Y) - charBase*g.charSc - 6
	name := f.def.npc
	x, y, w, h := g.festBox(name, cx, head)
	fillRect(dst, x-1, y-1, w+2, h+2, color.RGBA{f.def.col.R, f.def.col.G, f.def.col.B, 255})
	fillRect(dst, x, y, w, h, color.RGBA{14, 10, 24, 255})
	g.textInBox(dst, name, x, y, w, h, color.RGBA{255, 244, 214, 255}, 1, true)
	if n.say != "" {
		bx, by, bw, bh := g.festBox(n.say, cx, y-8)
		fillRect(dst, bx-1, by-1, bw+2, bh+2, color.RGBA{20, 16, 30, 255})
		fillRect(dst, bx, by, bw, bh, color.RGBA{250, 246, 232, 255})
		g.textInBox(dst, n.say, bx, by, bw, bh, color.RGBA{30, 24, 40, 255}, 1, false)
	}
}
