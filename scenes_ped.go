package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// PEDESTRIAN STREET SCENES (ideas 41-55 of the user): funny little things that happen now and then on the pavement and
// the edge of the road of the parties with a street, like the roadworks. They are scenes of the street-scene runner of
// streetscenes.go (its own dice, at most two per party, never two at a time, never while a street party event runs,
// a hard limit, NOT party events: the mean of events per party does not change):
//
//	41 compra    a granny's shopping bag breaks: the fruit rolls over the pavement (a car squashes what reaches the road)
//	42 cometa    a kid with a kite: it gets caught in a tree or a street lamp
//	46 anuncio   a sandwich-board man ("COMPRO ORO") who dances a choreography when he passes near the music
//	48 perros    a dog walker with 8 dogs that pull every way and drag him along
//	49 skater    a skater on the road: a trick, a fail, a crash into a cone; he walks off (never dies: he runs away)
//	50 pintura   a paint truck paints the edge line; whoever walks on it leaves coloured footprints for a while
//	51 acordeon  an accordionist on a corner who goes quiet while a policeman is near
//	55 cartero   a postman hands out letters until a dog chases him
//
// The people are pevPerf of their own (not guests: no cap of cap.go is touched, they never count for the level). They
// walk the PAVEMENT ROW (pedRow: a row of the pavement free from edge to edge, so nobody walks through a prop) or the
// asphalt strip by the kerb. The knife reaches them (sscnStab, from pevStab of pe_tvcrew.go): a body with a label, the
// player's kill like the street musicians (pe_killperf.go); the scene then ends cleanly. The dogs die like the stray
// dog (pe_dog.go). The skater cannot be stabbed: he runs away when a player comes close.
// Debug: -scene <id> -level N (streetscenes.go).
// ---------------------------------------------------------------------------

var (
	compraBreak = pevTexts("¡Ay, mi bolsa!", "¡Mis naranjas!", "¡Que se escapa la fruta!")
	compraPick  = pevTexts("Una menos...", "¿Y la otra dónde está?", "¡Ay, mis riñones!")
	compraCar   = pevTexts("¡Mis manzanas no!", "¡Ese coche me debe una pera!")
	compraBye   = pevTexts("Pues hoy cena ligera", "Lo que queda, para la sopa")
	cometaFly   = pevTexts("¡Mira qué alto!", "¡Vuela, vuela!")
	cometaSnag  = pevTexts("¡Mi cometa!", "¡Se ha enganchado!", "¡Baja, porfa!")
	cometaFree  = pevTexts("¡Bieeen!", "¡La tengo!")
	cometaCry   = pevTexts("Buaaa...", "Se lo diré a mi madre...")
	anuncioCry  = pevTexts("¡Compro oro!", "¡Oro, plata, dientes de oro!", "¡Pago al contado!")
	anuncioDnc  = pevTexts("¡Esto también es oro!", "¡Mueve el cartel!", "¡Ritmo de oro!")
	perrosSay   = pevTexts("¡Quietos!", "¡Toby, no!", "¡Por aquí no!", "¡Que me lleváis!", "¡Sentaos, por favor!")
	perrosAll   = pevTexts("¡Un gato! ¡Nooo!", "¡Todos a la vez no!")
	perrosLoose = pevTexts("¡Se escapan los perros!")
)

// the labels of the bodies and the names of the scenes (English below)
const (
	pedLblGranny = "Señora de la compra"
	pedLblKid    = "Niño de la cometa"
	pedLblBoard  = "Hombre anuncio"
	pedLblWalker = "Paseador de perros"
)

func init() {
	registerStreetScene(&sscnDef{ID: "compra", Name: "Señora a la que se le rompe la bolsa", start: compraStart})
	registerStreetScene(&sscnDef{ID: "cometa", Name: "Niño con cometa que se engancha", start: cometaStart})
	registerStreetScene(&sscnDef{ID: "anuncio", Name: "Hombre anuncio que baila", start: anuncioStart})
	registerStreetScene(&sscnDef{ID: "perros", Name: "Paseador con ocho perros", start: perrosStart})
	for es, en := range map[string]string{
		"¡Ay, mi bolsa!": "Oh no, my bag!", "¡Mis naranjas!": "My oranges!", "¡Que se escapa la fruta!": "The fruit is getting away!",
		"Una menos...": "One less...", "¿Y la otra dónde está?": "And where's the other one?", "¡Ay, mis riñones!": "Oh, my poor back!",
		"¡Mis manzanas no!": "Not my apples!", "¡Ese coche me debe una pera!": "That car owes me a pear!",
		"Pues hoy cena ligera": "Light dinner tonight, then", "Lo que queda, para la sopa": "What's left goes in the soup",
		"¡Mira qué alto!": "Look how high!", "¡Vuela, vuela!": "Fly, fly!", "¡Mi cometa!": "My kite!",
		"¡Se ha enganchado!": "It got stuck!", "¡Baja, porfa!": "Come down, please!", "¡Bieeen!": "Yaaay!", "¡La tengo!": "Got it!",
		"Buaaa...": "Waaah...", "Se lo diré a mi madre...": "I'm telling my mum...",
		"¡Compro oro!": "We buy gold!", "¡Oro, plata, dientes de oro!": "Gold, silver, gold teeth!", "¡Pago al contado!": "Cash on the spot!",
		"¡Esto también es oro!": "These moves are gold too!", "¡Mueve el cartel!": "Shake that sign!", "¡Ritmo de oro!": "Golden groove!",
		"¡Quietos!": "Stay!", "¡Toby, no!": "Toby, no!", "¡Por aquí no!": "Not this way!", "¡Que me lleváis!": "You're dragging me!",
		"¡Sentaos, por favor!": "Sit, please!", "¡Un gato! ¡Nooo!": "A cat! Nooo!", "¡Todos a la vez no!": "Not all at once!",
		"¡Se escapan los perros!": "The dogs are loose!",
		pedLblGranny:              "Shopping granny", pedLblKid: "Kite kid", pedLblBoard: "Sandwich-board man", pedLblWalker: "Dog walker",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// ---- the pavement row ------------------------------------------------------------------------------------------

// pedWay: the pavement beside one lane of the street.
type pedWay struct {
	l    sscnLane
	edge float64 // the kerb
	row  float64 // where the scene people walk (free from one screen edge to the other)
	room float64 // how deep the free pavement is from the kerb
}

// pedRowFree: nobody walking at y from one edge of the screen to the other goes through anything solid.
func (g *Game) pedRowFree(y float64) bool {
	if y < 24 || y > g.lvl.H-6 {
		return false
	}
	for x := 8.0; x < g.lvl.W-8; x += 4 {
		if !g.lvl.Free(Vec{x, y}) {
			return false
		}
	}
	return true
}

// pedWayOf: the pavement of the street with the deepest free row (ok=false: none, the scene does not come).
func (g *Game) pedWayOf() (pedWay, bool) {
	var best pedWay
	found := false
	for _, l := range g.sscnLanes() {
		e := g.sscnEdge(l)
		last := 0.0
		for off := 4.0; off <= 30; off += 2 {
			if !g.pedRowFree(e + l.sd*off) {
				break
			}
			last = off
		}
		if last < 6 || found && last <= best.room {
			continue
		}
		off := math.Min(12, math.Floor((4+last)/2)+1)
		best, found = pedWay{l: l, edge: e, row: math.Round(e + l.sd*off), room: last}, true
	}
	return best, found
}

// pedFree: a point of the pavement the scene animals may stand on (inside the pavement, nothing solid).
func (g *Game) pedFree(w pedWay, p Vec) bool {
	in := (p.Y - w.edge) * w.l.sd
	if in < 4 || in > w.room {
		return false
	}
	return p.X < 8 || p.X > g.lvl.W-8 || g.lvl.Free(p) // off the screen only the depth counts
}

// pedFrom: where a pedestrian walking dir (+1 right) comes in, and where he leaves.
func (g *Game) pedFrom(dir float64) float64 {
	if dir > 0 {
		return -24
	}
	return g.lvl.W + 24
}

func (g *Game) pedTo(dir float64) float64 { return g.pedFrom(-dir) }

func pedRandDir(r *rand.Rand) float64 {
	if r.Intn(2) == 0 {
		return -1
	}
	return 1
}

// pedGo: one step of a scene person towards to; true = arrived (a dead one never moves).
func pedGo(pf *pevPerf, to Vec, speed, dt float64) bool {
	if pf == nil || pf.dead {
		if pf != nil {
			pf.moving = false
		}
		return true
	}
	pf.path = []Vec{to}
	return sscnWalk(pf, speed, dt)
}

// pedOut: the person left the screen (or is dead).
func pedOut(g *Game, pf *pevPerf) bool {
	return pf == nil || pf.dead || pf.pos.X < -20 || pf.pos.X > g.lvl.W+20
}

// ---- the knife -----------------------------------------------------------------------------------------------

// sscnStabber: a running street scene that takes the blow of the knife.
type sscnStabber interface {
	pevStab(g *Game, p *Player, maxD float64) bool
}

// sscnStab: the knife on the people (and dogs) of the street scene that runs (pevStab, pe_tvcrew.go).
func (g *Game) sscnStab(p *Player, maxD float64) bool {
	if p == nil || g.mode != ModePlay || sscnSt == nil || sscnSt.lvl != g.lvl || sscnSt.cur == nil {
		return false
	}
	if s, ok := sscnSt.cur.play.(sscnStabber); ok {
		return s.pevStab(g, p, maxD)
	}
	return false
}

// pedDogStab: the knife on the nearest living dog within reach: like the stray dog (small points, no blame).
func (g *Game) pedDogStab(p *Player, maxD float64, r *rand.Rand, dogs ...*Animal) *Animal {
	var best *Animal
	bd := math.Min(maxD, tvReach)
	for _, d := range dogs {
		if d == nil || d.dead {
			continue
		}
		if dd := dist(p.pos, d.pos); dd <= bd {
			best, bd = d, dd
		}
	}
	if best == nil {
		return nil
	}
	best.dead, best.moving, best.icon = true, false, ""
	g.award(best.pos, dogKillPts, "")
	g.decals = append(g.decals, Decal{pos: best.pos, kind: 0, r: 4})
	pevPuff(g, best.pos, 8, r)
	g.snd.Play("stab")
	return best
}

// pedDogStep: a dog of a scene moves towards to (true = arrived); it keeps out of anything solid (ok decides).
func pedDogStep(d *Animal, to Vec, speed, dt float64, ok func(Vec) bool) bool {
	if d == nil || d.dead {
		return true
	}
	d.anim += dt
	dx, dy := to.X-d.pos.X, to.Y-d.pos.Y
	l := math.Hypot(dx, dy)
	if l < 1 {
		d.moving = false
		return true
	}
	st := math.Min(l, speed*dt)
	np := Vec{d.pos.X + dx/l*st, d.pos.Y + dy/l*st}
	if ok != nil && !ok(np) {
		if alt := (Vec{np.X, d.pos.Y}); ok(alt) { // slide along what blocks it
			np = alt
		} else {
			d.moving = false
			return false
		}
	}
	if math.Abs(dx) > 0.5 {
		d.face = math.Copysign(1, dx)
	}
	d.pos, d.moving = np, true
	return l <= speed*dt
}

func (g *Game) pedDrawDog(dst *ebiten.Image, d *Animal) {
	if d == nil || g.as == nil || g.as.animals == nil {
		return
	}
	g.drawAnimal(dst, d)
}

// pedLine: a 1-pixel line between two world points (a string, a leash).
func (g *Game) pedLine(dst *ebiten.Image, a, b Vec, col color.RGBA) {
	ax, ay := g.pevXY(a)
	bx, by := g.pevXY(b)
	drawLinePix(g.plotter(dst), ax, ay, bx, by, 1, col)
}

// ---- 41: the granny's shopping bag breaks ----------------------------------------------------------------------

type compraFruit struct {
	pos, vel Vec
	kind     int
	squashed bool
	picked   bool
	onRoad   bool
}

type compraPlay struct {
	w       pedWay
	dir     float64
	pf      *pevPerf
	breakX  float64
	phase   int // 0 walking, 1 the bag breaks, 2 picking up, 3 walking off, 4 over
	t0      float64
	fruit   []*compraFruit
	target  *compraFruit
	saidCar bool
	pickT   float64
	r       *rand.Rand
}

func compraStart(g *Game, s *sscnRun) sscnPlay {
	w, ok := g.pedWayOf()
	if !ok {
		return nil
	}
	r := s.r
	dir := pedRandDir(r)
	p := &compraPlay{w: w, dir: dir, r: r}
	p.breakX = g.pedFrom(dir) + dir*(240+r.Float64()*160)
	p.pf = sscnPerson(r, Vec{g.pedFrom(dir), w.row}, sscnDirOf(dir), func(sp *CharSpec) {
		sp.Female, sp.Hair2, sp.Hair = true, HairBun, hx(0xdcdce4)
		sp.Top, sp.Shirt, sp.Shirt2 = TopLong, hx(0x8a4a8a), hx(0x8a4a8a)
		sp.Bottom, sp.Pants, sp.Shoes = BotSkirt, hx(0x4a3a5a), hx(0x3a2a24)
		sp.Hat, sp.Mask, sp.Glasses, sp.Beard, sp.Stature, sp.Body = HatNone, color.RGBA{}, GlassRound, BeardNone, -1, BodyNormal
		sp.MaskKind = 0
	})
	return p
}

var compraCols = [][2]color.RGBA{
	{{0xf0, 0x8a, 0x20, 255}, {0xff, 0xc8, 0x70, 255}}, // orange
	{{0xd8, 0x30, 0x30, 255}, {0xff, 0x90, 0x80, 255}}, // apple
	{{0x7a, 0xc0, 0x40, 255}, {0xc8, 0xf0, 0x90, 255}}, // green apple
	{{0xf0, 0xd8, 0x40, 255}, {0xff, 0xf4, 0xb0, 255}}, // lemon
}

// onRoad: the fruit is on the asphalt (a car squashes it there; the granny does not go after it).
func (p *compraPlay) onRoad(f *compraFruit) bool { return (f.pos.Y-p.w.edge)*p.w.l.sd < 1 }

func (p *compraPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := p.r
	pf := p.pf
	p.rollFruit(g, dt)
	if pf.dead && p.phase < 4 {
		p.phase, p.t0 = 5, g.time
	}
	switch p.phase {
	case 0:
		if pedGo(pf, Vec{p.breakX, p.w.row}, 26, dt) {
			p.phase, p.t0 = 1, g.time
			pf.moving = false
			g.sscnSay(pf.pos, pevPick(r, compraBreak), 2.4)
			g.sscnLog("compra: the bag breaks at %.0f,%.0f", pf.pos.X, pf.pos.Y)
			n := 6 + r.Intn(3)
			for i := 0; i < n; i++ {
				a := -math.Pi/2 + (r.Float64()-0.5)*2.6 // mostly forward and to the sides
				sp := 30 + r.Float64()*45
				v := Vec{p.dir*math.Abs(math.Cos(a))*sp*0.8 + (r.Float64()-0.5)*30, math.Sin(a) * sp * 0.6 * -p.w.l.sd}
				if i%3 == 0 { // some always head for the road
					v.Y = -p.w.l.sd * (25 + r.Float64()*20)
				}
				p.fruit = append(p.fruit, &compraFruit{pos: Vec{pf.pos.X + p.dir*5, pf.pos.Y - 1}, vel: v, kind: r.Intn(len(compraCols))})
			}
		}
	case 1:
		if g.time-p.t0 > 2.6 {
			p.phase, p.t0 = 2, g.time
		}
	case 2:
		if p.target == nil || p.target.picked || p.target.squashed {
			p.target = nil
			bd := 1e9
			for _, f := range p.fruit {
				if f.picked || f.squashed || p.onRoad(f) || f.pos.X < 8 || f.pos.X > g.lvl.W-8 {
					continue
				}
				if d := dist(f.pos, pf.pos); d < bd {
					p.target, bd = f, d
				}
			}
			if p.target == nil || g.time-p.t0 > 22 {
				p.phase, p.t0 = 3, g.time
				g.sscnSay(pf.pos, pevPick(r, compraBye), 2.4)
				break
			}
		}
		f := p.target
		to := Vec{f.pos.X - p.dir*3, f.pos.Y}
		if !g.pedFree(p.w, to) {
			to.Y = p.w.row
		}
		if pedGo(pf, to, 22, dt) || dist(pf.pos, f.pos) < 6 {
			pf.moving = false
			if p.pickT == 0 {
				p.pickT = g.time
			}
			if f.vel.X == 0 && f.vel.Y == 0 && g.time-p.pickT > 0.8 { // she bends down for it
				f.picked, p.pickT = true, 0
				if r.Intn(3) == 0 {
					g.sscnSay(pf.pos, pevPick(r, compraPick), 1.8)
				}
			}
		}
	case 3:
		if pedGo(pf, Vec{g.pedTo(p.dir), p.w.row}, 26, dt) || pedOut(g, pf) {
			p.phase, p.t0 = 4, g.time
		}
	case 4:
		return true
	case 5: // she was stabbed: the fruit lies there a moment and the scene is over
		return g.time-p.t0 > 6
	}
	return false
}

// rollFruit: the fruit rolls and slows down; it stops against anything solid; a car squashes what it finds on the road.
func (p *compraPlay) rollFruit(g *Game, dt float64) {
	for _, f := range p.fruit {
		if f.picked || f.squashed {
			continue
		}
		if f.vel.X != 0 || f.vel.Y != 0 {
			np := Vec{f.pos.X + f.vel.X*dt, f.pos.Y + f.vel.Y*dt}
			in := (np.Y - p.w.edge) * p.w.l.sd // how deep into the pavement (< 0: on the road)
			wall := in > p.w.room || in >= 4 && np.X > 8 && np.X < g.lvl.W-8 && !g.lvl.Free(np)
			if np.Y < 4 || np.Y > g.lvl.H-4 || wall || in < 0 && math.Abs(np.Y-p.w.l.y) < 3 {
				f.vel = Vec{f.vel.X * 0.3, 0} // it stops against the kerb of the lane, a wall or a prop
			} else {
				f.pos = np
			}
			k := math.Pow(0.35, dt)
			f.vel = Vec{f.vel.X * k, f.vel.Y * k}
			if math.Hypot(f.vel.X, f.vel.Y) < 3 {
				f.vel = Vec{}
			}
		}
		if !p.onRoad(f) {
			continue
		}
		f.onRoad = true
		for _, a := range g.amb {
			if a.dead || !roadKind(a.kind) {
				continue
			}
			if math.Abs(a.y-f.pos.Y) < 11 && math.Abs(a.x-f.pos.X) < a.length/2+2 {
				f.squashed, f.vel = true, Vec{}
				if !p.saidCar && !p.pf.dead {
					p.saidCar = true
					g.sscnSay(p.pf.pos, pevPick(p.r, compraCar), 2.2)
				}
				break
			}
		}
	}
}

func (p *compraPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	plot := g.plotter(dst)
	for _, f := range p.fruit {
		f := f
		if f.picked {
			continue
		}
		items = append(items, drawItem{f.pos.Y - 0.5, func() {
			x, y := g.pevXY(f.pos)
			col := compraCols[f.kind]
			if f.squashed { // a splat
				plot(x-3, y-1, 7, 2, col[0])
				plot(x-1, y-2, 2, 1, col[0])
				plot(x+2, y, 2, 1, col[1])
				return
			}
			plot(x-1, y-5, 3, 1, col[0]) // a round fruit of 5x5 with a light spot, a darker belly and a leaf
			plot(x-2, y-4, 5, 3, col[0])
			plot(x-1, y-1, 3, 1, shade(col[0], 0.7))
			plot(x-1, y-4, 1, 1, col[1])
			plot(x, y-6, 1, 1, color.RGBA{0x3a, 0x6a, 0x20, 255})
		}})
	}
	pf := p.pf
	if !pf.dead && !pedOut(g, pf) {
		items = append(items, drawItem{pf.pos.Y, func() {
			anim := AnimIdle
			switch {
			case p.phase == 1:
				anim = AnimPanic
			case p.phase == 2 && !pf.moving:
				anim = AnimCrouch
			}
			g.sscnDrawPerson(dst, pf, anim, g.time*3, false)
			// the string bag in her hand: full, then torn and empty
			hx := pf.pos.X + p.dir*6
			if pf.dir == DirLeft || pf.dir == DirRight {
				hx = pf.pos.X + dirSign(pf.dir)*6
			}
			x, y := g.pevXY(Vec{hx, pf.pos.Y})
			net := color.RGBA{0xe8, 0x3a, 0x6a, 255}
			plot(x-1, y-14, 1, 3, net)
			if p.phase == 0 {
				plot(x-3, y-11, 6, 5, net)
				plot(x-2, y-10, 2, 2, compraCols[0][0])
				plot(x+1, y-9, 2, 2, compraCols[1][0])
			} else {
				plot(x-3, y-11, 1, 4, net)
				plot(x+2, y-11, 1, 3, net)
				plot(x-2, y-7, 1, 1, net)
			}
		}})
	}
	return items
}

func dirSign(d Dir) float64 {
	if d == DirLeft {
		return -1
	}
	return 1
}

func (p *compraPlay) pevStab(g *Game, pl *Player, maxD float64) bool {
	if p.phase >= 4 {
		return false
	}
	return g.pevStabPerf(pl, maxD, pedLblGranny, p.pf)
}

func (p *compraPlay) end(g *Game, s *sscnRun) { p.fruit, p.target = nil, nil }

// ---- 42: the kid with the kite ---------------------------------------------------------------------------------

type cometaPlay struct {
	w      pedWay
	dir    float64
	pf     *pevPerf
	snag   *Prop // the tree or street lamp it gets caught in (nil: it dives onto the pavement)
	snagX  float64
	kite   Vec // where the kite is now
	phase  int // 0 flying, 1 caught, 2 tugging, 3 walking off (kite back), 4 walking off crying, 5 over, 6 kid dead
	t0     float64
	tugs   int
	freed  bool
	nextSy float64
	r      *rand.Rand
}

// cometaSnagNames: what a kite gets caught in.
var cometaSnagNames = map[string]bool{"tree": true, "lamp": true, "palm": true, "par_lamp": true, "pine": true, "cypress": true,
	"alc_pottree": true, "umbrella": true}

func cometaStart(g *Game, s *sscnRun) sscnPlay {
	w, ok := g.pedWayOf()
	if !ok {
		return nil
	}
	r := s.r
	dir := pedRandDir(r)
	p := &cometaPlay{w: w, dir: dir, r: r}
	// the nearest tree or lamp on the pavement side, well inside the screen and ahead of the kid
	var best []*Prop
	for _, pr := range g.lvl.Props {
		if pr.gone || !cometaSnagNames[pr.Name] || pr.X < 140 || pr.X > g.lvl.W-140 {
			continue
		}
		if dy := (pr.Y - w.edge) * w.l.sd; dy < 0 || dy > 150 {
			continue
		}
		best = append(best, pr)
	}
	if len(best) > 0 {
		p.snag = best[r.Intn(len(best))]
		p.snagX = p.snag.X - dir*10
	} else {
		p.snagX = g.pedFrom(dir) + dir*(300+r.Float64()*200)
	}
	p.pf = sscnPerson(r, Vec{g.pedFrom(dir), w.row}, sscnDirOf(dir), func(sp *CharSpec) {
		sp.Stature, sp.Head, sp.Body = 7, HeadBig, BodySlim
		sp.Top, sp.Shirt, sp.Shirt2 = TopTee, hx(0x3a8ad8), hx(0xf4f4f4)
		sp.Bottom, sp.Pants = BotShorts, hx(0x3a4a6a)
		sp.Hat, sp.HatCol, sp.Beard, sp.Mask, sp.MaskKind, sp.Glasses = HatCap, hx(0xe83a3a), BeardNone, color.RGBA{}, 0, GlassNone
	})
	p.kite = p.flyAt(g)
	return p
}

// flyAt: where the kite flies behind the kid (high up, swaying in the wind).
func (p *cometaPlay) flyAt(g *Game) Vec {
	pf := p.pf
	return Vec{pf.pos.X - p.dir*34 + math.Sin(g.time*1.7)*6, pf.pos.Y - 66 + math.Sin(g.time*2.3)*4}
}

// snagAt: the top of the tree or lamp (or the pavement in front of the kid).
func (p *cometaPlay) snagAt(g *Game) Vec {
	if p.snag != nil {
		h := 40.0
		if k := propKinds[p.snag.Name]; k != nil && k.H > 0 {
			h = float64(k.H)
		}
		return Vec{p.snag.X + 6 + math.Sin(g.time*5)*1.2, p.snag.Y - h*0.75}
	}
	return Vec{p.snagX + p.dir*26, p.w.row + 2}
}

func (p *cometaPlay) hand() Vec { return Vec{p.pf.pos.X + p.dir*4, p.pf.pos.Y - 10} }

func (p *cometaPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := p.r
	pf := p.pf
	if pf.dead && p.phase != 6 {
		p.phase, p.t0 = 6, g.time
	}
	switch p.phase {
	case 0:
		p.kite = p.flyAt(g)
		if g.time >= p.nextSy && pf.pos.X > 20 && pf.pos.X < g.lvl.W-20 {
			p.nextSy = g.time + 9
			g.sscnSay(pf.pos, pevPick(r, cometaFly), 2)
		}
		if pedGo(pf, Vec{p.snagX, p.w.row}, 30, dt) {
			p.phase, p.t0 = 1, g.time
			g.sscnLog("cometa: caught at %.0f,%.0f (prop %v)", pf.pos.X, pf.pos.Y, p.snag != nil)
			g.sscnSay(pf.pos, pevPick(r, cometaSnag), 2.4)
		}
	case 1: // the wind throws it into the branches (or onto the ground)
		u := math.Min(1, (g.time-p.t0)/1.2)
		to := p.snagAt(g)
		p.kite = Vec{p.kite.X + (to.X-p.kite.X)*u, p.kite.Y + (to.Y-p.kite.Y)*u}
		pf.moving = false
		if u >= 1 {
			p.phase, p.t0 = 2, g.time
		}
	case 2: // he tugs the string three times
		p.kite = p.snagAt(g)
		pf.moving = false
		if g.time-p.t0 > 1.8 {
			p.t0 = g.time
			p.tugs++
			if p.tugs == 2 {
				g.sscnSay(pf.pos, pevPick(r, cometaSnag), 1.8)
			}
			if p.tugs >= 3 {
				if p.snag == nil || r.Intn(2) == 0 {
					p.freed = true
					p.phase = 3
					g.sscnSay(pf.pos, pevPick(r, cometaFree), 2)
				} else {
					p.phase = 4
					g.sscnSay(pf.pos, pevPick(r, cometaCry), 2.6)
				}
			}
		}
	case 3:
		u := math.Min(1, (g.time-p.t0)/1.5)
		fly := p.flyAt(g)
		p.kite = Vec{p.kite.X + (fly.X-p.kite.X)*u, p.kite.Y + (fly.Y-p.kite.Y)*u}
		if pedGo(pf, Vec{g.pedTo(p.dir), p.w.row}, 30, dt) || pedOut(g, pf) {
			p.phase = 5
		}
	case 4:
		p.kite = p.snagAt(g)
		if pedGo(pf, Vec{g.pedTo(p.dir), p.w.row}, 20, dt) || pedOut(g, pf) {
			p.phase, p.t0 = 5, g.time
		}
	case 5: // the kite left in the tree flutters a moment and the wind takes it
		if p.freed || g.time-p.t0 > 3 {
			return true
		}
		p.kite.Y -= 30 * dt
		p.kite.X += 20 * dt
	case 6: // the kid was stabbed: the kite flies away
		p.kite.Y -= 40 * dt
		p.kite.X += 25 * dt * p.dir
		return g.time-p.t0 > 3.5 || p.kite.Y < -20
	}
	return false
}

func (p *cometaPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	pf := p.pf
	plot := g.plotter(dst)
	kiteUp := p.kite
	held := !pf.dead && (p.phase <= 3) && !pedOut(g, pf)
	ky := pf.pos.Y + 0.1
	if p.snag != nil && p.phase >= 1 && p.phase <= 2 {
		ky = math.Max(ky, p.snag.Y+0.2) // in front of the branches
	}
	items = append(items, drawItem{ky, func() {
		if held {
			g.pedLine(dst, p.hand(), Vec{kiteUp.X, kiteUp.Y + 7}, color.RGBA{0xf0, 0xf0, 0xf0, 255})
		}
		x, y := g.pevXY(kiteUp)
		// the tail: little bows that wave
		for i := 1; i <= 5; i++ {
			tx := x + int(math.Round(math.Sin(g.time*6+float64(i))*3)) - int(p.dir)*i*2
			plot(tx-1, y+8+i*4, 3, 2, []color.RGBA{{0xf0, 0xd0, 0x30, 255}, {0x30, 0xa0, 0xe0, 255}}[i%2])
		}
		// the diamond, 11x15 (whole pixels), in four colours with a dark frame
		for row := 0; row < 15; row++ {
			hw := row
			if row > 7 {
				hw = 14 - row
			}
			hw = hw * 5 / 7
			for col := -hw; col <= hw; col++ {
				cc := color.RGBA{0xe8, 0x3a, 0x3a, 255}
				switch {
				case col == -hw || col == hw:
					cc = color.RGBA{0x5a, 0x1a, 0x2a, 255}
				case row < 7 && col < 0:
					cc = color.RGBA{0xf0, 0xd0, 0x30, 255}
				case row >= 7 && col >= 0:
					cc = color.RGBA{0x30, 0xa0, 0xe0, 255}
				case row >= 7 && col < 0:
					cc = color.RGBA{0x3a, 0xb8, 0x5a, 255}
				}
				plot(x+col, y-7+row, 1, 1, cc)
			}
		}
		plot(x, y-7, 1, 15, color.RGBA{0x3a, 0x2a, 0x1a, 255})
		plot(x-5, y-1, 11, 1, color.RGBA{0x3a, 0x2a, 0x1a, 255})
	}})
	if !pf.dead && !pedOut(g, pf) {
		items = append(items, drawItem{pf.pos.Y, func() {
			anim := AnimIdle
			switch p.phase {
			case 1, 2:
				anim = AnimPanic
				if p.phase == 2 && math.Mod(g.time-p.t0, 1.8) < 0.5 {
					anim = AnimCheer // the tug: arms up
				}
			case 4:
				anim = AnimTired
			}
			g.sscnDrawPerson(dst, pf, anim, g.time*3, false)
		}})
	}
	return items
}

func (p *cometaPlay) pevStab(g *Game, pl *Player, maxD float64) bool {
	if p.phase >= 5 {
		return false
	}
	return g.pevStabPerf(pl, maxD, pedLblKid, p.pf)
}

func (p *cometaPlay) end(g *Game, s *sscnRun) { p.snag = nil }

// ---- 46: the sandwich-board man who dances near the music --------------------------------------------------------

type anuncioPlay struct {
	w       pedWay
	dir     float64
	pf      *pevPerf
	danceX  float64 // where the music is loudest on the pavement (NaN: no music near)
	phase   int     // 0 walking to the music, 1 dancing, 2 walking off, 3 over, 4 dead
	t0      float64
	nextSay float64
	r       *rand.Rand
}

const anuncioDance = 8.0 // seconds of choreography

func anuncioStart(g *Game, s *sscnRun) sscnPlay {
	w, ok := g.pedWayOf()
	if !ok {
		return nil
	}
	r := s.r
	dir := pedRandDir(r)
	p := &anuncioPlay{w: w, dir: dir, r: r, danceX: math.NaN()}
	// the dance floor nearest to the pavement: he dances where he passes closest to it
	bd := 340.0
	for _, d := range g.lvl.Def.Dance {
		cy := d.Y + d.H/2
		if dd := math.Abs(cy - w.row); dd < bd {
			bd = dd
			p.danceX = math.Max(120, math.Min(g.lvl.W-120, d.X+d.W/2))
		}
	}
	p.pf = sscnPerson(r, Vec{g.pedFrom(dir), w.row}, sscnDirOf(dir), func(sp *CharSpec) {
		sp.Top, sp.Shirt, sp.Shirt2, sp.Pants = TopLong, hx(0x5a5a64), hx(0x5a5a64), hx(0x3a3a46)
		sp.Hat, sp.HatCol, sp.Mask, sp.MaskKind = HatCap, hx(0xe8c030), color.RGBA{}, 0
	})
	return p
}

func (p *anuncioPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := p.r
	pf := p.pf
	if pf.dead && p.phase != 4 {
		p.phase, p.t0 = 4, g.time
	}
	if p.phase != 1 && p.phase < 3 && g.time >= p.nextSay && pf.pos.X > 30 && pf.pos.X < g.lvl.W-30 {
		p.nextSay = g.time + 6 + r.Float64()*3
		g.sscnSay(pf.pos, pevPick(r, anuncioCry), 2.2)
	}
	switch p.phase {
	case 0:
		to := g.pedTo(p.dir)
		if !math.IsNaN(p.danceX) {
			to = p.danceX
		}
		if pedGo(pf, Vec{to, p.w.row}, 20, dt) {
			if math.IsNaN(p.danceX) {
				p.phase = 3
				break
			}
			p.phase, p.t0 = 1, g.time
			pf.dir = DirDown
			g.sscnSay(pf.pos, pevPick(r, anuncioDnc), 2.4)
			g.sscnLog("anuncio: dancing at %.0f,%.0f", pf.pos.X, pf.pos.Y)
		}
	case 1:
		pf.moving = false
		pf.dir = DirDown
		if g.time-p.t0 > anuncioDance {
			p.phase = 2
		}
	case 2:
		if pedGo(pf, Vec{g.pedTo(p.dir), p.w.row}, 20, dt) || pedOut(g, pf) {
			p.phase = 3
		}
	case 3:
		return true
	case 4:
		return g.time-p.t0 > 3
	}
	return false
}

// anuncioMove: the step of the choreography (which dance, which way the sign leans).
func (p *anuncioPlay) anuncioMove(g *Game) (anim int, lean, hop int) {
	k := int((g.time - p.t0) / 1.0)
	steps := []int{AnimDance3, AnimDance5, AnimDance7, AnimDance1}
	anim = steps[k%len(steps)]
	lean = []int{-2, 2, 0, 0}[k%4]
	if math.Mod(g.time*4, 2) < 1 {
		hop = 1
	}
	return
}

func (p *anuncioPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	pf := p.pf
	if pf.dead || pedOut(g, pf) {
		return items
	}
	plot := g.plotter(dst)
	items = append(items, drawItem{pf.pos.Y, func() {
		anim, lean, hop := AnimIdle, 0, 0
		if p.phase == 1 {
			anim, lean, hop = p.anuncioMove(g)
		}
		g.sscnDrawPerson(dst, pf, anim, g.time*4, false)
		// the sandwich board over the chest: wooden frame, white board, red letters
		x, y := g.pevXY(pf.pos)
		x += lean
		y -= hop
		bx, by := x-14, y-21 // over the chest and belly: his head shows above it
		plot(bx, by, 29, 14, color.RGBA{0x6a, 0x4a, 0x2a, 255})
		plot(bx+1, by+1, 27, 12, color.RGBA{0xf8, 0xf4, 0xe4, 255})
		l1, l2 := "COMPRO", "ORO"
		if uiLang == "en" {
			l1, l2 = "WE BUY", "GOLD"
		}
		pedTinyWord(plot, l1, x, by+2, color.RGBA{0xd0, 0x28, 0x28, 255})
		pedTinyWord(plot, l2, x, by+8, color.RGBA{0xc8, 0x90, 0x10, 255})
		plot(x-9, by-3, 1, 3, color.RGBA{0x3a, 0x2a, 0x1a, 255}) // the straps
		plot(x+9, by-3, 1, 3, color.RGBA{0x3a, 0x2a, 0x1a, 255})
		if p.phase == 1 {
			drawNotesPix(plot, x, y-40, 1, g.time, 2)
		}
	}})
	return items
}

func (p *anuncioPlay) pevStab(g *Game, pl *Player, maxD float64) bool {
	if p.phase >= 3 {
		return false
	}
	return g.pevStabPerf(pl, maxD, pedLblBoard, p.pf)
}

func (p *anuncioPlay) end(g *Game, s *sscnRun) {}

// pedTinyFont: the capitals of the sandwich board, 3x5.
var pedTinyFont = map[rune][5]uint8{
	'A': {2, 5, 7, 5, 5}, 'B': {6, 5, 6, 5, 6}, 'C': {7, 4, 4, 4, 7}, 'D': {6, 5, 5, 5, 6}, 'E': {7, 4, 6, 4, 7},
	'G': {7, 4, 5, 5, 7}, 'L': {4, 4, 4, 4, 7}, 'M': {5, 7, 7, 5, 5}, 'O': {7, 5, 5, 5, 7}, 'P': {7, 5, 7, 4, 4},
	'R': {6, 5, 6, 5, 5}, 'U': {5, 5, 5, 5, 7}, 'W': {5, 5, 7, 7, 5}, 'Y': {5, 5, 2, 2, 2},
}

// pedTinyWord: a word of 3x5 capitals centred on cx with its top at y.
func pedTinyWord(plot plotFn, s string, cx, y int, col color.RGBA) {
	rs := []rune(s)
	w := len(rs)*4 - 1
	x := cx - w/2
	for _, ch := range rs {
		if g, ok := pedTinyFont[ch]; ok {
			for r := 0; r < 5; r++ {
				for c := 0; c < 3; c++ {
					if g[r]>>(2-c)&1 == 1 {
						plot(x+c, y+r, 1, 1, col)
					}
				}
			}
		}
		x += 4
	}
}

// ---- 48: the dog walker with eight dogs ----------------------------------------------------------------------------

type perrosDog struct {
	a      *Animal
	pull   Vec // where it wants to go, relative to the walker
	pullT  float64
	loose  bool // the walker died: it runs off
	exitX  float64
	barkAt float64
}

type perrosPlay struct {
	w       pedWay
	dir     float64
	pf      *pevPerf
	dogs    []*perrosDog
	phase   int // 0 dragged along, 1 over, 2 the walker died (the dogs run off)
	t0      float64
	allT    float64 // all of them pull the same way until this time (a cat!)
	allDir  float64
	nextSay float64
	r       *rand.Rand

	saidLoose bool
}

const perrosLeash = 30.0

func perrosStart(g *Game, s *sscnRun) sscnPlay {
	w, ok := g.pedWayOf()
	if !ok {
		return nil
	}
	r := s.r
	dir := pedRandDir(r)
	p := &perrosPlay{w: w, dir: dir, r: r, nextSay: 2}
	start := Vec{g.pedFrom(dir) - dir*10, w.row}
	p.pf = sscnPerson(r, start, sscnDirOf(dir), func(sp *CharSpec) {
		sp.Top, sp.Shirt, sp.Shirt2, sp.Pants = TopHoodie, hx(0x3aa06a), hx(0x3aa06a), hx(0x4a4a5a)
		sp.Mask, sp.MaskKind = color.RGBA{}, 0
	})
	for i := 0; i < 8; i++ {
		a := &Animal{kind: animDog, pos: Vec{start.X + dir*(12+float64(i%4)*6), w.row + (float64(i%3)-1)*3}, face: dir, coat: i % 3, seed: r.Float64() * 10}
		p.dogs = append(p.dogs, &perrosDog{a: a})
	}
	return p
}

// leash: a dog is never farther than the leash from the walker (pulled back onto the pavement row if need be).
func (p *perrosPlay) leash(d *perrosDog, ok func(Vec) bool) {
	pf := p.pf
	l := dist(d.a.pos, pf.pos)
	if l <= perrosLeash+4 {
		return
	}
	k := (perrosLeash + 4) / l
	np := Vec{pf.pos.X + (d.a.pos.X-pf.pos.X)*k, pf.pos.Y + (d.a.pos.Y-pf.pos.Y)*k}
	if !ok(np) {
		np.Y = p.w.row
	}
	if !ok(np) {
		np = Vec{pf.pos.X - p.dir*4, p.w.row} // at his heels
	}
	d.a.pos = np
}

func (p *perrosPlay) hand() Vec { return Vec{p.pf.pos.X + p.dir*5, p.pf.pos.Y - 9} }

func (p *perrosPlay) dogOK(g *Game) func(Vec) bool {
	return func(v Vec) bool { return g.pedFree(p.w, v) }
}

func (p *perrosPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := p.r
	pf := p.pf
	if pf.dead && p.phase == 0 {
		p.phase, p.t0 = 2, g.time
		for _, d := range p.dogs {
			d.loose = true
			d.exitX = g.pedTo(p.dir)
			if r.Intn(2) == 0 {
				d.exitX = g.pedFrom(p.dir)
			}
		}
	}
	switch p.phase {
	case 0:
		if g.time >= p.nextSay && pf.pos.X > 20 && pf.pos.X < g.lvl.W-20 {
			p.nextSay = g.time + 3.5 + r.Float64()*2
			g.sscnSay(pf.pos, pevPick(r, perrosSay), 1.8)
			g.sscnLog("perros: walker at %.0f,%.0f", pf.pos.X, pf.pos.Y)
			if p.allT < g.time && r.Intn(3) == 0 { // a cat: all of them at once
				p.allT, p.allDir = g.time+2.2, pedRandDir(r)
				g.sscnSay(pf.pos, pevPick(r, perrosAll), 2)
			}
		}
		if g.time-s.t0 > 36 && g.time >= p.allT { // enough: they all head home at once
			p.allT, p.allDir = g.time+1, p.dir
		}
		// each dog pulls its own way on the pavement, inside the leash
		ok := p.dogOK(g)
		var pull Vec
		for i, d := range p.dogs {
			if d.a.dead {
				continue
			}
			if g.time >= d.pullT {
				d.pullT = g.time + 0.6 + r.Float64()*0.9
				ang := r.Float64() * 2 * math.Pi
				d.pull = Vec{math.Cos(ang)*perrosLeash + p.dir*10, math.Sin(ang) * p.w.room * 0.5}
			}
			want := d.pull
			if g.time < p.allT {
				want = Vec{p.allDir * perrosLeash, float64(i%3-1) * 4}
			}
			to := Vec{pf.pos.X + want.X, p.w.row + want.Y}
			pedDogStep(d.a, to, 46, dt, ok)
			p.leash(d, ok)
			pull.X += d.a.pos.X - pf.pos.X
			pull.Y += d.a.pos.Y - pf.pos.Y
			if g.time >= d.barkAt {
				d.barkAt = g.time + 4 + r.Float64()*6
				if r.Intn(3) == 0 && d.a.pos.X > 10 && d.a.pos.X < g.lvl.W-10 {
					d.a.icon, d.a.iconT = pevPick(r, dogBarks), 1.4
				}
			}
			if d.a.iconT > 0 {
				d.a.iconT -= dt
			}
		}
		// the walker is dragged: his own slow way plus the sum of the pulls
		n := float64(len(p.dogs))
		v := Vec{p.dir*20 + pull.X/n*1.4, pull.Y / n * 1.0}
		if g.time < p.allT {
			v.X = p.allDir * 70
		}
		np := Vec{pf.pos.X + v.X*dt, pf.pos.Y + v.Y*dt}
		if math.Abs(np.Y-p.w.row) > p.w.room*0.3 || !g.pedFree(p.w, np) {
			np.Y = pf.pos.Y
		}
		if !g.pedFree(p.w, np) {
			np = pf.pos
		}
		if dx := np.X - pf.pos.X; math.Abs(dx) > 0.01 {
			pf.dir = sscnDirOf(dx)
		}
		pf.moving = np != pf.pos
		if pf.moving {
			pf.anim += dt * stridePhase(40*paceK)
		}
		pf.pos = np
		for _, d := range p.dogs { // he moved: the leashes pull the dogs after him
			if !d.a.dead {
				p.leash(d, ok)
			}
		}
		// out when he and the dogs left the screen on his way
		if (pf.pos.X-g.pedTo(p.dir))*p.dir > -4 {
			p.phase = 1
		}
		if g.time-s.t0 > sscnMaxDur-8 { // he never gets anywhere: they all run off
			p.phase, p.t0 = 3, g.time
		}
	case 1:
		return true
	case 2, 3: // the dogs run off the screen (and the walker, if alive)
		all := true
		for _, d := range p.dogs {
			if d.a.dead || d.a.pos.X < -30 || d.a.pos.X > g.lvl.W+30 {
				continue
			}
			all = false
			ex := d.exitX
			if ex == 0 {
				ex = g.pedTo(p.dir)
			}
			pedDogStep(d.a, Vec{ex, p.w.row}, 70, dt, nil)
		}
		if !pf.dead && !pedOut(g, pf) {
			all = false
			pedGo(pf, Vec{g.pedTo(p.dir), p.w.row}, 60, dt)
		}
		if p.phase == 2 && !p.saidLoose {
			p.saidLoose = true
			g.sscnSay(Vec{pf.pos.X, pf.pos.Y - 10}, pevPick(r, perrosLoose), 1.6)
		}
		return all || g.time-p.t0 > 20
	}
	return false
}

func (p *perrosPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	pf := p.pf
	alive := !pf.dead && !pedOut(g, pf)
	for _, d := range p.dogs {
		d := d
		if d.a.pos.X < -30 || d.a.pos.X > g.lvl.W+30 {
			continue
		}
		items = append(items, drawItem{d.a.pos.Y, func() {
			if alive && !d.a.dead && !d.loose {
				g.pedLine(dst, p.hand(), Vec{d.a.pos.X - d.a.face*4, d.a.pos.Y - 6}, color.RGBA{0xd8, 0x30, 0x40, 255})
			}
			g.pedDrawDog(dst, d.a)
		}})
	}
	if alive {
		items = append(items, drawItem{pf.pos.Y, func() {
			anim := AnimPanic
			if g.time < p.allT {
				anim = AnimRun
			}
			pf.moving = false // he is dragged: his arms up, not his walk
			g.sscnDrawPerson(dst, pf, anim, g.time*4, false)
		}})
	}
	return items
}

func (p *perrosPlay) pevStab(g *Game, pl *Player, maxD float64) bool {
	if p.phase == 1 {
		return false
	}
	if p.phase == 0 && g.pevStabPerf(pl, maxD, pedLblWalker, p.pf) {
		return true
	}
	var as []*Animal
	for _, d := range p.dogs {
		if d.a.pos.X > -10 && d.a.pos.X < g.lvl.W+10 {
			as = append(as, d.a)
		}
	}
	return g.pedDogStab(pl, maxD, p.r, as...) != nil
}

func (p *perrosPlay) end(g *Game, s *sscnRun) { p.dogs = nil }
