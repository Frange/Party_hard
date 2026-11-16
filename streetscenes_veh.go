package main

import (
	"image/color"
	"math"
	"math/rand"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

// Street scenes with a vehicle (streetscenes.go): 28 the tow truck, 29 the removal van that loses the sofa, 30 the
// street sweeper, 31 the pizza moped that falls, 32 the driving school car, 33 the wedding car, 34 the ice cream van.

var (
	gruaShout = pevTexts("¡Eh! ¡Que es mi coche!", "¡Pare, pare!", "¡Solo fueron cinco minutos!", "¡Que lo iba a quitar ya!")
	gruaGive  = pevTexts("¡Mi coche!", "Esto me lo cobran seguro...", "¡Pues ahora vuelvo andando!")
	mudFall   = pevTexts("¡Uy! ¡El sofá!", "¿Quién ha atado esto?", "¡Se ha caído el sofá!")
	mudLift   = pevTexts("¡A la de tres!", "Uno, dos... ¡y tres!", "¡Cuidado con la espalda!", "¡Arriba con él!")
	mudGo     = pevTexts("Ahora sí que está atado", "¡Perdón por el atasco!")
	barrSay   = pevTexts("¡Qué guarros!", "Esto es un no parar", "Ni que fuera Nochevieja", "¡Vasos por todas partes!")
	pizzaFall = pevTexts("¡Ay, ay, ay!", "¡Mi pizza!", "¡Que alguien pare esa pizza!")
	pizzaTook = pevTexts("¡Eh, esa pizza es de otro!", "Hoy no cobro propina...", "¡Me van a echar!")
	pizzaGrab = pevTexts("¡Pizza gratis!", "¿Es de jamón? ¡Me la quedo!", "¡Gracias, señor del cielo!")
	autoStall = pevTexts("¡Embrague, embrague!", "¡Que se te cala!", "¡Ay, mi corazón!", "¿Quién te dio el carné?")
	autoSorry = pevTexts("Perdón, perdón...", "¡Es que se ha calado solo!", "¿Cuál era el freno?")
	bodaHonk  = pevTexts("¡PIII, PIII, PIII!", "¡Vivan los novios!", "¡Que se besen!", "¡Recién casados!")
	heladoCry = pevTexts("¡Helados! ¡Ricos helados!", "¡Hay de fresa y de chocolate!")
	heladoBuy = pevTexts("¡Uno de fresa!", "¡De chocolate, por favor!", "¡Qué rico!", "¡Con dos bolas!")
	heladoOut = pevTexts("¡Se acabó el helado!", "¡Nooo!")
	heladoNo  = pevTexts("Hoy nadie quiere helado...")
)

func init() {
	registerStreetScene(&sscnDef{ID: "grua", Name: "Grúa que se lleva un coche", start: gruaStart})
	registerStreetScene(&sscnDef{ID: "mudanza", Name: "Camión de mudanzas que pierde el sofá", start: mudStart})
	registerStreetScene(&sscnDef{ID: "barrendero", Name: "Barredora municipal", start: barrStart})
	registerStreetScene(&sscnDef{ID: "pizza", Name: "Repartidor de pizza que se cae", start: pizzaStart})
	registerStreetScene(&sscnDef{ID: "autoescuela", Name: "Coche de autoescuela que se cala", start: autoStart})
	registerStreetScene(&sscnDef{ID: "boda", Name: "Coche de boda con latas", start: bodaStart})
	registerStreetScene(&sscnDef{ID: "helados", Name: "Camión de los helados", start: heladoStart})
}

// ---- a vehicle of a scene and its life on the street --------------------------------------------------------

type sscnVeh struct {
	a        *Ambient
	l        sscnLane
	entered  bool
	standing bool
	left     bool // it drove off the street (or was destroyed)
	waited   float64
	honk     streetHonk
}

func (g *Game) sscnVehOf(id string, l sscnLane, speed, length float64) *sscnVeh {
	return &sscnVeh{a: g.sscnNewVeh(id, l, speed, length), l: l}
}

func (v *sscnVeh) right() bool { return v.l.dir > 0 }

// shown: it is on the street (driving or standing).
func (v *sscnVeh) shown() bool { return v.entered && !v.left && !v.a.dead }

// tick: it enters when its lane is free; while it stands the traffic behind waits; it notices when it is gone.
func (g *Game) sscnVehTick(v *sscnVeh, r *rand.Rand) {
	if !v.entered {
		v.entered = g.sscnEnter(v.a)
		return
	}
	if v.a.dead {
		v.left, v.standing = true, false
		return
	}
	if v.standing {
		g.sscnHoldBehind(v.a, &v.honk, r)
		return
	}
	if !v.left && !ambIn(g, v.a) {
		v.left = true
	}
}

// stop: it pulls up at x (true once it stands).
func (g *Game) sscnVehStop(v *sscnVeh, x float64) bool {
	if v.standing {
		return true
	}
	if v.entered && !v.left && g.sscnArrive(v.a, x) {
		v.standing = true
		g.sscnLog("%s stops at x=%.0f y=%.0f", v.a.name, v.a.x, v.a.y)
	}
	return v.standing
}

// drive: back into the lane (true once it drives).
func (g *Game) sscnVehGo(v *sscnVeh, dt float64, force bool) bool {
	if !v.standing {
		return true
	}
	if g.sscnDepart(v.a, dt, &v.waited, force) {
		v.standing = false
	}
	return !v.standing
}

// passed: the vehicle is at or past x along its way.
func (v *sscnVeh) passed(x float64) bool { return (v.a.x-x)*v.l.dir >= 0 }

func (g *Game) sscnVehEnd(v *sscnVeh) {
	if v != nil && v.standing {
		g.sscnVehGo(v, 0, true)
	}
}

func sscnOffScreen(g *Game, p Vec) bool { return p.X < -30 || p.X > g.lvl.W+30 }

// sscnNearEdgeX: the screen edge nearest to x (just off it).
func sscnNearEdgeX(g *Game, x float64) float64 {
	if x < g.lvl.W/2 {
		return -40
	}
	return g.lvl.W + 40
}

// ---- 28: the tow truck and the owner running after it ---------------------------------------------------------

type gruaPlay struct {
	v        *sscnVeh
	owner    *pevPerf
	giveX    float64
	phase    int // 0 truck coming, 1 owner chasing, 2 owner gives up, 3 owner walks off, 4 done
	t0       float64
	nextSay  float64
	carV     int
	ownerOut bool
	startX   float64
}

const gruaLen = 70.0

func gruaStart(g *Game, s *sscnRun) sscnPlay {
	r := s.r
	l := g.sscnPickLane(r)
	p := &gruaPlay{v: g.sscnVehOf("grua", l, 72, gruaLen), carV: r.Intn(4)}
	p.startX = p.v.a.x
	p.giveX = g.lvl.W/2 + l.dir*(60+r.Float64()*120)
	return p
}

func (p *gruaPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	v := p.v
	g.sscnVehTick(v, r)
	strip := g.sscnStrip(v.l)
	switch p.phase {
	case 0:
		if v.left {
			p.phase = 4
			return true
		}
		// the owner comes out running once the truck is well in
		if v.entered && math.Abs(v.a.x-p.startX) > 260 {
			back := v.a.x - v.l.dir*90
			p.owner = sscnPerson(r, Vec{back, strip}, sscnDirOf(v.l.dir), nil)
			p.phase, p.t0, p.nextSay = 1, g.time, g.time
		}
	case 1:
		o := p.owner
		// he runs after the truck along the edge of the road, a bit slower, never past it
		limit := v.a.x - v.l.dir*(gruaLen/2+18)
		if v.left {
			limit = o.pos.X + v.l.dir*200
		}
		o.path = []Vec{{limit, strip}}
		sscnWalk(o, 58, dt)
		if (o.pos.X-limit)*v.l.dir > 0 {
			o.pos.X = limit
		}
		if g.time >= p.nextSay {
			p.nextSay = g.time + 2.4
			g.sscnSay(o.pos, pevPick(r, gruaShout), 2)
		}
		if (o.pos.X-p.giveX)*v.l.dir >= 0 || g.time-p.t0 > 14 {
			p.phase, p.t0 = 2, g.time
			o.path, o.moving = nil, false
			g.sscnSay(o.pos, pevPick(r, gruaGive), 2.4)
		}
	case 2:
		if g.time-p.t0 > 2.6 {
			p.phase = 3
			p.owner.path = []Vec{{sscnNearEdgeX(g, p.owner.pos.X), strip}}
		}
	case 3:
		if sscnWalk(p.owner, 50, dt) || sscnOffScreen(g, p.owner.pos) {
			p.ownerOut = true
		}
		if p.ownerOut && (v.left || !v.entered) {
			p.phase = 4
			return true
		}
	case 4:
		return true
	}
	return false
}

func (p *gruaPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	v := p.v
	if v.shown() {
		a := v.a
		right := v.right()
		dir := v.l.dir
		// the badly parked car rides on the flat bed, at the back of the truck (like the wrecks of maybeTow)
		items = append(items, drawItem{a.y, func() {
			g.sscnDrawProp(dst, "car", p.carV, a.x-dir*12, a.y-9, right)
			g.sscnBlit(dst, towSide(), a.x, a.y, right)
		}})
	}
	if o := p.owner; o != nil && p.phase >= 1 && !p.ownerOut {
		anim := AnimIdle
		if p.phase == 2 {
			anim = AnimPanic
		}
		items = append(items, drawItem{o.pos.Y, func() { g.sscnDrawPerson(dst, o, anim, g.time*3, p.phase == 1) }})
	}
	return items
}

func (p *gruaPlay) end(g *Game, s *sscnRun) { g.sscnVehEnd(p.v) }

// ---- 29: the removal van loses the sofa -----------------------------------------------------------------------

type mudPlay struct {
	v       *sscnVeh
	stopX   float64
	phase   int // 0 coming, 1 the sofa falls, 2 movers out, 3 to the sofa, 4 carry it back, 5 up it goes, 6 get in, 7 leaving
	t0      float64
	sofa    Vec     // where it lies on the road
	up      float64 // how high it is above the road while it falls / is carried
	movers  [2]*pevPerf
	nextSay float64
}

const mudLen = 100.0

func mudStart(g *Game, s *sscnRun) sscnPlay {
	if g.as != nil && len(g.as.props["boxtruck"]) == 0 {
		return nil
	}
	r := s.r
	l := g.sscnPickLane(r)
	x, ok := g.sscnStopX(r)
	if !ok {
		return nil
	}
	return &mudPlay{v: g.sscnVehOf("mudanza", l, 70, mudLen), stopX: x}
}

// roofAt: where the sofa rides (on the box, near its back).
func (p *mudPlay) roofAt() Vec { return Vec{p.v.a.x - p.v.l.dir*16, p.v.a.y - 41} }

// tailAt: the place on the road just behind the van where the sofa falls.
func (p *mudPlay) tailAt() Vec { return Vec{p.v.a.x - p.v.l.dir*(mudLen/2+20), p.v.a.y + 1} }

func (p *mudPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	v := p.v
	g.sscnVehTick(v, r)
	if v.a.dead {
		return true
	}
	age := g.time - p.t0
	switch p.phase {
	case 0:
		if v.left {
			return true
		}
		if g.sscnVehStop(v, p.stopX) {
			p.phase, p.t0 = 1, g.time
			p.sofa = p.tailAt()
			g.sscnSay(Vec{v.a.x + v.l.dir*30, v.a.y}, pevPick(r, mudFall), 2.4)
		}
	case 1: // it slides off the back and drops on the road
		k := math.Min(1, age/0.7)
		p.up = (1 - k) * 41
		ra, ta := p.roofAt(), p.tailAt()
		p.sofa = Vec{ra.X + (ta.X-ra.X)*k, ta.Y}
		if k >= 1 {
			p.phase, p.t0 = 2, g.time
			pevPuff(g, p.sofa, 7, r)
			g.snd.Play("thud")
			door := Vec{v.a.x + v.l.dir*36, v.a.y + 3}
			for i := range p.movers {
				m := sscnPerson(r, door, sscnDirOf(-v.l.dir), func(sp *CharSpec) {
					sp.Top, sp.Bottom, sp.Shirt, sp.Pants = TopTee, BotPants, hx(0x2a5ac8), hx(0x2e3e62)
					sp.Hat, sp.HatCol = HatCap, hx(0x2a5ac8)
				})
				m.path = []Vec{{p.sofa.X + v.l.dir*float64(10-i*20), v.a.y + 3 + float64(i)*2}}
				p.movers[i] = m
			}
		}
	case 2, 3:
		arrived := true
		for _, m := range p.movers {
			if !sscnWalk(m, 34, dt) {
				arrived = false
			}
		}
		if arrived || age > 10 {
			p.phase, p.t0 = 4, g.time
			g.sscnSay(p.movers[0].pos, pevPick(r, mudLift), 2)
			back := p.roofAt().X
			for i, m := range p.movers {
				m.path = []Vec{{back + v.l.dir*float64(10-i*20), m.pos.Y}}
			}
		}
	case 4:
		arrived := true
		for _, m := range p.movers {
			if !sscnWalk(m, 18, dt) {
				arrived = false
			}
		}
		p.sofa = Vec{(p.movers[0].pos.X + p.movers[1].pos.X) / 2, v.a.y + 1}
		p.up = 14
		if arrived || age > 12 {
			p.phase, p.t0 = 5, g.time
		}
	case 5: // up onto the roof
		k := math.Min(1, age/0.8)
		ra := p.roofAt()
		p.sofa.X += (ra.X - p.sofa.X) * k
		p.up = 14 + k*27
		if k >= 1 {
			p.phase, p.t0 = 6, g.time
			door := Vec{v.a.x + v.l.dir*36, v.a.y + 3}
			for _, m := range p.movers {
				m.path = []Vec{door}
			}
		}
	case 6:
		arrived := true
		for _, m := range p.movers {
			if !sscnWalk(m, 34, dt) {
				arrived = false
			}
		}
		if arrived || age > 8 {
			if g.sscnVehGo(v, dt, false) {
				p.phase, p.t0 = 7, g.time
				g.sscnSay(Vec{v.a.x, v.a.y}, pevPick(r, mudGo), 2)
			}
		}
	case 7:
		return v.left
	}
	return false
}

func (p *mudPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	v := p.v
	if !v.shown() {
		return items
	}
	a := v.a
	right := v.right()
	items = append(items, drawItem{a.y, func() { g.sscnDrawProp(dst, "boxtruck", 0, a.x, a.y, right) }})
	onRoof := p.phase == 0 || p.phase >= 6
	if onRoof {
		items = append(items, drawItem{a.y + 0.05, func() { ra := p.roofAt(); g.sscnBlit(dst, sscnSofaImg(), ra.X, ra.Y, !right) }})
		// the straps
		items = append(items, drawItem{a.y + 0.06, func() {
			ra := p.roofAt()
			g.sscnPx(dst, ra.X-8, ra.Y-11, 1, 11, c(0xd8a040))
			g.sscnPx(dst, ra.X+7, ra.Y-11, 1, 11, c(0xd8a040))
		}})
	} else {
		sy := p.sofa.Y
		if p.phase == 5 {
			sy = p.roofAt().Y + 41
		}
		pos := p.sofa
		items = append(items, drawItem{sy + 2, func() { g.sscnBlit(dst, sscnSofaImg(), pos.X, sy-p.up, !right) }})
	}
	for _, m := range p.movers {
		if m == nil || p.phase < 2 || p.phase == 7 {
			continue
		}
		m := m
		anim := AnimIdle
		if p.phase == 4 || p.phase == 5 {
			anim = AnimCarry
		}
		items = append(items, drawItem{m.pos.Y, func() { g.sscnDrawPerson(dst, m, anim, m.anim, false) }})
	}
	return items
}

func (p *mudPlay) end(g *Game, s *sscnRun) { g.sscnVehEnd(p.v) }

// ---- 30: the street sweeper -------------------------------------------------------------------------------

type barrPlay struct {
	v       *sscnVeh
	litter  []Vec
	kinds   []int
	nextFx  float64
	nextSay float64
	said    int
}

func barrStart(g *Game, s *sscnRun) sscnPlay {
	r := s.r
	l := g.sscnPickLane(r)
	p := &barrPlay{v: g.sscnVehOf("barrendero", l, 34, 54), nextSay: g.time + 6}
	wx, works := g.sscnWorksX()
	for i := 0; i < 10; i++ {
		x := 70 + r.Float64()*(g.lvl.W-140)
		if works && math.Abs(x-wx) < 100 {
			continue
		}
		y := l.y + (r.Float64()*2-1)*6
		if i%2 == 0 {
			y = g.sscnStrip(l) + (r.Float64()*2-1)*2
		}
		p.litter = append(p.litter, Vec{math.Round(x), math.Round(y)})
		p.kinds = append(p.kinds, r.Intn(3))
	}
	return p
}

func (p *barrPlay) brushAt() Vec { return Vec{p.v.a.x + p.v.l.dir*24, p.v.a.y} }

func (p *barrPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	v := p.v
	g.sscnVehTick(v, r)
	if v.left {
		return true
	}
	if !v.entered {
		return false
	}
	b := p.brushAt()
	// it sweeps up what it drives over
	keep := p.litter[:0]
	kk := p.kinds[:0]
	for i, q := range p.litter {
		if math.Abs(q.X-b.X) < 10 && math.Abs(q.Y-b.Y) < 16 {
			pevPuff(g, q, 2, r)
			continue
		}
		keep, kk = append(keep, q), append(kk, p.kinds[i])
	}
	p.litter, p.kinds = keep, kk
	if g.time >= p.nextFx && len(g.parts) < 500 { // dust behind the brushes
		p.nextFx = g.time + 0.12
		l := 0.5 + r.Float64()*0.4
		g.parts = append(g.parts, Particle{pos: Vec{b.X - v.l.dir*4, b.Y - 2}, vel: Vec{-v.l.dir * (8 + r.Float64()*14), -6 - r.Float64()*8},
			life: l, max: l, col: color.RGBA{0xb8, 0xac, 0x90, 255}, size: 2, grav: 10})
	}
	if g.time >= p.nextSay && p.said < 2 && v.a.x > 80 && v.a.x < g.lvl.W-80 {
		p.said++
		p.nextSay = g.time + 9
		g.sscnSay(Vec{v.a.x, v.a.y}, pevPick(r, barrSay), 2.2)
	}
	return false
}

func (p *barrPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	for i, q := range p.litter {
		q, k := q, p.kinds[i]
		items = append(items, drawItem{q.Y - 30, func() { g.sscnDrawLitter(dst, q, k) }})
	}
	v := p.v
	if !v.shown() {
		return items
	}
	a := v.a
	right := v.right()
	items = append(items, drawItem{a.y, func() {
		g.sscnBlit(dst, sscnSweeperImg(), a.x, a.y, !right)
		// the two spinning brushes under the nose
		b := p.brushAt()
		for k := 0; k < 2; k++ {
			cx, cy := math.Round(g.wx(b.X-v.l.dir*float64(k*7))), math.Round(g.wy(b.Y))
			fillRect(dst, cx-4, cy-2, 9, 3, c(0x6a4a2a))
			ph := int(g.time*20) + k
			for j := 0; j < 4; j++ {
				dx := float64((ph+j*2)%9) - 4
				fillRect(dst, cx+dx, cy-3+float64(j%2)*4, 1, 1, c(0xe0c070))
			}
		}
	}})
	return items
}

func (p *barrPlay) end(g *Game, s *sscnRun) { g.sscnVehEnd(p.v); p.litter, p.kinds = nil, nil }

// ---- 31: the pizza moped falls and the pizza flies --------------------------------------------------------

type pizzaPlay struct {
	v       *sscnVeh
	stopX   float64
	phase   int // 0 coming, 1 fallen (the box flies), 2 someone goes for it, 3 the rider gets back on, 4 leaving
	t0      float64
	rider   *pevPerf
	from    Vec
	land    Vec
	boxAt   Vec
	boxUp   float64
	boxGone bool
	taker   *pevMem
	dog     *Animal
	dogPath []Vec
	dogOut  bool
	gotIt   bool
	onPave  bool // it fell on the pavement (a guest may go for it), not on the road
}

func pizzaStart(g *Game, s *sscnRun) sscnPlay {
	r := s.r
	l := g.sscnPickLane(r)
	x, ok := g.sscnStopX(r)
	if !ok {
		return nil
	}
	return &pizzaPlay{v: g.sscnVehOf("pizza", l, 95, 32), stopX: x}
}

func (p *pizzaPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	v := p.v
	g.sscnVehTick(v, r)
	age := g.time - p.t0
	if v.a.dead {
		p.boxGone = true
		return true
	}
	switch p.phase {
	case 0:
		if v.left {
			return true
		}
		if g.sscnVehStop(v, p.stopX) {
			p.phase, p.t0 = 1, g.time
			g.snd.Play("thud")
			pevPuff(g, Vec{v.a.x, v.a.y}, 5, r)
			p.rider = sscnPerson(r, Vec{v.a.x + v.l.dir*14, g.sscnStrip(v.l)}, sscnDirOf(v.l.dir), func(sp *CharSpec) {
				sp.Top, sp.Shirt, sp.Hat, sp.HatCol = TopHoodie, hx(0x2a3a8a), HatHelmet, hx(0xd83a2a)
			})
			g.sscnSay(p.rider.pos, pevPick(r, pizzaFall), 2.2)
			p.from = Vec{v.a.x, v.a.y}
			e := g.sscnEdge(v.l)
			want := Vec{v.a.x + v.l.dir*34, e + v.l.sd*9}
			if q := g.lvl.NearestFree(want); dist(q, want) < 12 && !g.lvl.InPool(q) {
				p.land, p.onPave = q, true
			} else {
				p.land = Vec{want.X, g.sscnStrip(v.l)}
			}
		}
	case 1: // the box flies in an arc
		k := math.Min(1, age/0.9)
		p.boxAt = Vec{p.from.X + (p.land.X-p.from.X)*k, p.from.Y + (p.land.Y-p.from.Y)*k}
		p.boxUp = 30*math.Sin(math.Pi*k) + 14*(1-k)
		if k >= 1 {
			p.boxUp = 0
			p.phase, p.t0 = 2, g.time
			p.pickTaker(g, r)
		}
	case 2:
		if p.taker != nil {
			m := p.taker
			if !m.mine() {
				pevForget(m)
				p.taker = nil
				p.sendDog(g, r)
			} else if gu := m.gu; gu.state == gIdle && gu.timer > 1000 && dist(gu.pos, p.land) < 9 {
				p.boxGone, p.gotIt = true, true
				gu.icon, gu.iconT = pevPick(r, pizzaGrab), 2.4
				pevRelease(m, r)
				p.taker = nil
			} else if age > 16 {
				pevRelease(m, r)
				p.taker = nil
				p.sendDog(g, r)
			}
		}
		if d := p.dog; d != nil && !p.dogOut {
			d.anim += dt
			var dd Dir
			mv, arr := follow(&d.pos, &dd, &p.dogPath, 62, dt)
			d.moving = mv
			if len(p.dogPath) > 0 {
				dogSetFace(d, d.pos, p.dogPath[0])
			}
			if d.iconT > 0 {
				if d.iconT -= dt; d.iconT <= 0 {
					d.icon = ""
				}
			}
			if !p.boxGone && dist(d.pos, p.land) < 6 {
				p.boxGone, p.gotIt = true, true
				d.icon, d.iconT = pevPick(r, dogBarks), 1.6
				p.dogPath = []Vec{{sscnNearEdgeX(g, d.pos.X+v.l.dir*200), d.pos.Y}}
			}
			if arr && p.boxGone || sscnOffScreen(g, d.pos) && p.boxGone {
				p.dogOut = true
			}
		}
		if p.gotIt && p.rider != nil && age > 0.5 {
			g.sscnSay(p.rider.pos, pevPick(r, pizzaTook), 2.4)
			p.gotIt = false
		}
		if p.boxGone && (p.dog == nil || p.dogOut) || age > 22 {
			p.phase, p.t0 = 3, g.time
			p.rider.path = []Vec{{v.a.x, g.sscnStrip(v.l)}}
		}
	case 3:
		if sscnWalk(p.rider, 30, dt) || age > 5 {
			if g.sscnVehGo(v, dt, false) {
				p.phase, p.t0, p.boxGone = 4, g.time, true
				if p.dog != nil {
					p.dogOut = true
				}
			}
		}
	case 4:
		return v.left
	}
	return false
}

// pickTaker: a guest close to where the pizza fell goes for it; else a stray dog runs in and takes it.
func (p *pizzaPlay) pickTaker(g *Game, r *rand.Rand) {
	if p.onPave && r.Float64() < 0.6 {
		var best *Guest
		bd := 170.0
		for _, gu := range g.guests {
			if !g.pevFreeGuest(gu) || gu.name != "" || gu.keep {
				continue
			}
			if d := dist(gu.pos, p.land); d < bd {
				best, bd = gu, d
			}
		}
		if best != nil && g.lvl.Free(p.land) {
			m := &pevMem{gu: best}
			if g.pevSendTo(m, p.land) {
				p.taker = m
				return
			}
			pevForget(m)
		}
	}
	p.sendDog(g, r)
}

func (p *pizzaPlay) sendDog(g *Game, r *rand.Rand) {
	if p.dog != nil {
		return
	}
	y := p.land.Y
	from := Vec{sscnNearEdgeX(g, p.land.X), y}
	p.dog = &Animal{kind: animDog, pos: from, face: 1, coat: r.Intn(3), seed: r.Float64() * 10}
	p.dog.icon, p.dog.iconT = pevPick(r, dogBarks), 2
	p.dogPath = []Vec{p.land}
}

func (p *pizzaPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	v := p.v
	if v.shown() {
		a := v.a
		right := v.right()
		if v.standing && p.phase < 4 {
			items = append(items, drawItem{a.y, func() { g.sscnBlit(dst, sscnPizzaImg(true), a.x, a.y, !right) }})
		} else {
			items = append(items, drawItem{a.y, func() { g.sscnBlit(dst, sscnPizzaImg(false), a.x, a.y, !right) }})
		}
	}
	if (p.phase == 1 || p.phase == 2 || p.phase == 3) && !p.boxGone {
		at, up := p.boxAt, p.boxUp
		items = append(items, drawItem{at.Y + 0.1, func() { g.sscnDrawPizzaBox(dst, at, up) }})
	}
	if rd := p.rider; rd != nil && p.phase >= 1 && p.phase <= 3 {
		anim := AnimIdle
		if p.phase == 1 {
			anim = AnimLying
		}
		items = append(items, drawItem{rd.pos.Y, func() { g.sscnDrawPerson(dst, rd, anim, g.time*2, false) }})
	}
	if d := p.dog; d != nil && !p.dogOut {
		items = append(items, drawItem{d.pos.Y, func() {
			if g.as == nil || g.as.animals == nil {
				return
			}
			g.drawAnimal(dst, d)
			if p.boxGone && p.phase == 2 {
				g.sscnDrawPizzaBox(dst, Vec{d.pos.X + d.face*7, d.pos.Y}, 5)
			}
		}})
	}
	return items
}

func (p *pizzaPlay) end(g *Game, s *sscnRun) {
	if p.taker != nil {
		pevReleaseAll([]*pevMem{p.taker}, s.r)
		p.taker = nil
	}
	p.dog = nil
	g.sscnVehEnd(p.v)
}

// ---- 32: the driving school car ---------------------------------------------------------------------------

type autoPlay struct {
	v       *sscnVeh
	base    float64
	stopX   float64
	phase   int // 0 jerking along, 1 stalled, 2 jerking off
	t0      float64
	stalls  int
	nextSay float64
	nextFx  float64
}

func autoStart(g *Game, s *sscnRun) sscnPlay {
	r := s.r
	l := g.sscnPickLane(r)
	x, ok := g.sscnStopX(r)
	if !ok {
		return nil
	}
	return &autoPlay{v: g.sscnVehOf("autoescuela", l, 60, 66), base: 60, stopX: x}
}

func (p *autoPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	v := p.v
	g.sscnVehTick(v, r)
	if v.a.dead {
		return true
	}
	age := g.time - p.t0
	if !v.standing {
		// in fits and starts: a burst of gas, then nearly nothing
		k := 1.0
		if math.Mod(g.time*1.0, 1.3) > 0.75 {
			k = 0.15
		}
		v.a.v0 = v.l.dir * p.base * k
	}
	switch p.phase {
	case 0:
		if v.left {
			return true
		}
		if g.sscnVehStop(v, p.stopX) {
			p.phase, p.t0, p.stalls = 1, g.time, p.stalls+1
			v.a.v0 = v.l.dir * p.base
			g.sscnSay(Vec{v.a.x, v.a.y}, pevPick(r, autoStall), 2.4)
			p.nextSay = g.time + 2.6
		}
	case 1:
		if g.time >= p.nextFx && len(g.parts) < 500 { // a black puff from the exhaust
			p.nextFx = g.time + 0.5
			pevPuff(g, Vec{v.a.x - v.l.dir*34, v.a.y - 4}, 2, r)
		}
		if g.time >= p.nextSay && age < 4 {
			p.nextSay = g.time + 9
			g.sscnSay(Vec{v.a.x - v.l.dir*10, v.a.y + 6}, pevPick(r, autoSorry), 2)
		}
		if age > 4.5 && g.sscnVehGo(v, dt, false) {
			p.phase, p.t0 = 2, g.time
		}
	case 2:
		return v.left
	}
	return false
}

func (p *autoPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	v := p.v
	if !v.shown() {
		return items
	}
	a := v.a
	right := v.right()
	dir := v.l.dir
	items = append(items, drawItem{a.y, func() {
		jolt := 0.0
		if !v.standing && math.Abs(a.vx) < p.base*0.3 && math.Abs(a.vx) > 1 {
			jolt = float64(int(g.time*12) % 2) // the car nods while it jerks
		}
		g.sscnDrawProp(dst, "car", 1, a.x, a.y-jolt, right)
		g.sscnDrawLSign(dst, a.x+dir*4, a.y-29-jolt)
		if p.phase == 1 {
			// the instructor in the front seat with his hands on his head
			hx := a.x - dir*10
			wx, wy := math.Round(g.wx(hx)), math.Round(g.wy(a.y-27))
			fillRect(dst, wx-2, wy, 4, 4, c(0xe8b890))
			fillRect(dst, wx-2, wy, 4, 1, c(0x6a4a2a))
			up := float64(int(g.time*4) % 2)
			fillRect(dst, wx-4, wy-1-up, 2, 2, c(0xe8b890))
			fillRect(dst, wx+2, wy-1-up, 2, 2, c(0xe8b890))
		}
	}})
	return items
}

func (p *autoPlay) end(g *Game, s *sscnRun) {
	p.v.a.v0 = p.v.l.dir * p.base
	g.sscnVehEnd(p.v)
}

// ---- 33: the wedding car with the tin cans ------------------------------------------------------------------

type bodaPlay struct {
	v       *sscnVeh
	nextSay float64
	nextFx  float64
	cheered int
}

func bodaStart(g *Game, s *sscnRun) sscnPlay {
	l := g.sscnPickLane(s.r)
	return &bodaPlay{v: g.sscnVehOf("boda", l, 78, 66), nextSay: g.time + 3}
}

func (p *bodaPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	v := p.v
	g.sscnVehTick(v, r)
	if v.left {
		return true
	}
	if !v.entered {
		return false
	}
	a := v.a
	if g.time >= p.nextFx && len(g.parts) < 500 && a.x > 0 && a.x < g.lvl.W { // little hearts out of the windows
		p.nextFx = g.time + 0.35
		l := 0.9 + r.Float64()*0.4
		g.parts = append(g.parts, Particle{pos: Vec{a.x + (r.Float64()*2-1)*14, a.y - 30}, vel: Vec{(r.Float64() - 0.5) * 10, -16},
			life: l, max: l, col: color.RGBA{0xf2, 0x7a, 0xa8, 255}, size: 2, grav: -4})
	}
	if g.time >= p.nextSay && a.x > 60 && a.x < g.lvl.W-60 {
		p.nextSay = g.time + 3.2
		g.sscnSay(Vec{a.x, a.y}, bodaHonk[0], 1.6)
		// a guest near the road cheers
		if p.cheered < 2 {
			for _, gu := range g.guests {
				if g.pevFreeGuest(gu) && gu.icon == "" && math.Abs(gu.pos.X-a.x) < 110 && math.Abs(gu.pos.Y-a.y) < 120 {
					gu.icon, gu.iconT = pevPick(r, bodaHonk[1:]), 2.2
					p.cheered++
					break
				}
			}
		}
	}
	return false
}

func (p *bodaPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	v := p.v
	if !v.shown() {
		return items
	}
	a := v.a
	right := v.right()
	items = append(items, drawItem{a.y, func() {
		g.sscnDrawCans(dst, a.x-v.l.dir*33, a.y, v.l.dir, g.time)
		g.sscnBlit(dst, sscnWeddingImg(), a.x, a.y, right)
	}})
	return items
}

func (p *bodaPlay) end(g *Game, s *sscnRun) { g.sscnVehEnd(p.v) }

// ---- 34: the ice cream van ----------------------------------------------------------------------------------

type heladoPlay struct {
	v       *sscnVeh
	stopX   float64
	phase   int // 0 coming, 1 serving, 2 leaving
	t0      float64
	buyers  []*pevMem
	spots   []Vec
	served  int
	nBuy    int
	runsOut bool
	nextFx  float64
	nextBuy float64
	said    bool
}

func (p *heladoPlay) pevHas(gu *Guest) bool { return pevHasIn(p.buyers, gu) }

func heladoStart(g *Game, s *sscnRun) sscnPlay {
	if g.as != nil && len(g.as.props["icetruck"]) == 0 {
		return nil
	}
	r := s.r
	// the lane on the side of most guests: they never cross the other one
	ls := g.sscnLanes()
	var my float64
	n := 0
	for _, gu := range g.guests {
		if !gu.out() {
			my += gu.pos.Y
			n++
		}
	}
	// the lanes, the one on the side of most guests first (they never cross the other one); a lane with no open
	// pavement beyond it (the street at the edge of the map) has no places to wait
	r.Shuffle(len(ls), func(i, j int) { ls[i], ls[j] = ls[j], ls[i] })
	if n > 0 {
		my /= float64(n)
		sort.SliceStable(ls, func(i, j int) bool { return math.Abs(ls[i].y-my) < math.Abs(ls[j].y-my) })
	}
	p := &heladoPlay{runsOut: r.Float64() < 0.4}
	var xs []float64
	var l sscnLane
	var e float64
	for _, l = range ls {
		e = g.sscnEdge(l)
		for x := 200.0; x <= g.lvl.W-200; x += 20 {
			if !g.sscnXOK(x) {
				continue
			}
			ok := true
			for k := 0; k < 3 && ok; k++ {
				q := Vec{x + float64(k-1)*14, e + l.sd*12}
				f := g.lvl.NearestFree(q)
				ok = dist(f, q) < 4 && !g.lvl.InPool(f) && !g.lvl.SolidP(f.X, f.Y)
			}
			if ok {
				xs = append(xs, x)
			}
		}
		if len(xs) > 0 {
			break
		}
	}
	if len(xs) == 0 {
		return nil
	}
	p.stopX = xs[r.Intn(len(xs))]
	for k := 0; k < 3; k++ {
		p.spots = append(p.spots, Vec{p.stopX + float64(k-1)*14, e + l.sd*12})
	}
	p.v = g.sscnVehOf("helados", l, 62, 84)
	return p
}

func (p *heladoPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	v := p.v
	g.sscnVehTick(v, r)
	if v.a.dead {
		return true
	}
	age := g.time - p.t0
	if v.shown() && g.time >= p.nextFx && len(g.parts) < 500 { // the music: notes floating up
		p.nextFx = g.time + 0.45
		l := 1.2
		g.parts = append(g.parts, Particle{pos: Vec{v.a.x + (r.Float64()*2-1)*20, v.a.y - 44}, vel: Vec{(r.Float64() - 0.5) * 8, -14},
			life: l, max: l, col: color.RGBA{0xe8, 0x50, 0x88, 255}, size: 2, grav: -2})
	}
	switch p.phase {
	case 0:
		if v.left {
			return true
		}
		if g.sscnVehStop(v, p.stopX) {
			p.phase, p.t0, p.nextBuy = 1, g.time, g.time+1.5
			g.sscnSay(Vec{v.a.x, v.a.y}, pevPick(r, heladoCry), 2.6)
			p.callBuyers(g, r)
		}
	case 1:
		live := p.buyers[:0]
		for _, m := range p.buyers {
			if !m.mine() {
				pevForget(m)
				continue
			}
			live = append(live, m)
		}
		p.buyers = live
		// serve the ones waiting at the hatch, one at a time
		if g.time >= p.nextBuy {
			for _, m := range p.buyers {
				gu := m.gu
				if m.next != 0 || gu.state != gIdle || gu.timer < 1000 || dist(gu.pos, m.pt) > 8 {
					continue
				}
				p.nextBuy = g.time + 1.6
				m.next = g.time
				p.served++
				last := p.served >= p.nBuy
				if p.runsOut && last {
					g.sscnSay(Vec{v.a.x, v.a.y}, heladoOut[0], 2.4)
					gu.icon, gu.iconT = heladoOut[1], 2.2
				} else {
					gu.icon, gu.iconT = pevPick(r, heladoBuy), 2.2
					gu.dir = DirDown
					if v.l.sd > 0 {
						gu.dir = DirUp
					}
				}
				break
			}
		}
		// the served ones go back to the party
		keep := p.buyers[:0]
		for _, m := range p.buyers {
			if m.next != 0 && g.time-m.next > 1.4 {
				pevRelease(m, r)
				continue
			}
			keep = append(keep, m)
		}
		p.buyers = keep
		if len(p.buyers) == 0 && age > 6 || age > 18 {
			if p.served == 0 && !p.said {
				p.said = true
				g.sscnSay(Vec{v.a.x, v.a.y}, heladoNo[0], 2.2)
			}
			pevReleaseAll(p.buyers, r)
			p.buyers = nil
			if g.sscnVehGo(v, dt, false) {
				p.phase, p.t0 = 2, g.time
			}
		}
	case 2:
		return v.left
	}
	return false
}

// callBuyers: 1-3 guests near the van walk to the hatch.
func (p *heladoPlay) callBuyers(g *Game, r *rand.Rand) {
	want := 1 + r.Intn(3)
	var cand []*Guest
	for _, gu := range g.guests {
		if g.pevFreeGuest(gu) && gu.name == "" && !gu.keep && pevFxs[gu] == nil && dist(gu.pos, p.spots[1]) < 260 {
			cand = append(cand, gu)
		}
	}
	sortGuestsBy(cand, func(gu *Guest) float64 { return dist(gu.pos, p.spots[1]) })
	for _, gu := range cand {
		if len(p.buyers) >= want {
			break
		}
		k := len(p.buyers)
		m := &pevMem{gu: gu, pt: g.lvl.NearestFree(p.spots[k]), idx: k}
		if !g.pevSendTo(m, m.pt) {
			pevForget(m)
			continue
		}
		p.buyers = append(p.buyers, m)
	}
	p.nBuy = len(p.buyers)
}

func (p *heladoPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	v := p.v
	if !v.shown() {
		return items
	}
	a := v.a
	right := v.right()
	items = append(items, drawItem{a.y, func() { g.sscnDrawProp(dst, "icetruck", 0, a.x, a.y, right) }})
	return items
}

func (p *heladoPlay) end(g *Game, s *sscnRun) {
	pevReleaseAll(p.buyers, s.r)
	p.buyers = nil
	g.sscnVehEnd(p.v)
}
