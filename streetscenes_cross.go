package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Street scenes (streetscenes.go): 35 the duck and her ducklings crossing, 36 the peloton of cyclists, 37 the speed
// camera, 38 the limousine with the short red carpet.
//
// THE DUCKS (decided with care, 35): nobody runs them over and they give nothing. While they cross, the traffic of
// BOTH lanes waits in a queue in front of them (streetHold, every frame); they only step onto the road when no
// vehicle is within reach of their crossing. If a vehicle that stops for nobody comes (tank, monster truck, tow truck)
// they flutter off the road at once in a cloud of feathers: never a death, a body, points, stars or a news line.
// They are not guests nor animals of g.animals (the animal cap of cap.go is untouched) and cannot be attacked.

var (
	patoCar   = pevTexts("¡Oooh, patitos!", "Tranquilos, que pasen", "¡Paso de patos!")
	patoQuack = pevTexts("¡Cuac!", "¡Cuac, cuac!", "¡Cuiii!")
	cicloSay  = pevTexts("¡Relevo!", "¡Vamos, vamos, vamos!", "¡A rueda!", "¡Hay que coger el pelotón!")
	cicloUni  = pevTexts("¡Esperadme!", "¡Que voy en monociclo!")
	radarWave = pevTexts("¡Patata!", "¡Hola, mamá!", "¿Salgo guapo?", "¡Mándamela por correo!")
	radarTech = pevTexts("¡Multa al canto!", "¡Cazado!", "Otro más para la colección")
	limoSay   = pevTexts("¡Sin fotos, por favor!", "¡Hola, fans!", "¿Ya se acabó la alfombra?", "¡Soy famosísimo!")
	limoFull  = pevTexts("¿Fiesta llena? Pues me voy")
)

func init() {
	registerStreetScene(&sscnDef{ID: "patos", Name: "Pato y patitos cruzando", start: patoStart})
	registerStreetScene(&sscnDef{ID: "ciclistas", Name: "Pelotón de ciclistas", start: cicloStart})
	registerStreetScene(&sscnDef{ID: "radar", Name: "Radar con flash", start: radarStart})
	registerStreetScene(&sscnDef{ID: "limusina", Name: "Limusina con alfombra roja", start: limoStart})
}

// ---- 35: the duck and her ducklings -------------------------------------------------------------------------

type patoPlay struct {
	x       float64 // where they cross
	y0, y1  float64 // from one kerb to the other (just beyond the edges of the road)
	enterX  float64 // they come along the kerb from this screen edge and leave by it, along the other kerb
	ducks   []Vec   // 0 = the mother
	s       float64 // how far the mother has walked along their way (the others follow her steps, patoSpacing apart)
	phase   int     // 0 along the kerb, 1 waiting for a gap, 2 crossing, 3 along the far kerb, 4 done
	t0      float64
	step    float64
	fled    bool
	saidCar bool
	nextQ   float64
}

const (
	patoSpeed   = 13.0 // crossing (they waddle)
	patoWalkV   = 30.0 // along the kerb
	patoSpacing = 8.0
	patoClear   = 120.0 // no vehicle this close (x) when they step onto the road
)

// way: the three legs of their walk (along the kerb, across, back along the other kerb).
func (p *patoPlay) way() (kerb, cross, out float64) {
	return math.Abs(p.x - p.enterX), math.Abs(p.y1 - p.y0), math.Abs(p.x - p.enterX)
}

// at: the point d pixels along their way.
func (p *patoPlay) at(d float64) Vec {
	k, c, _ := p.way()
	side := math.Copysign(1, p.enterX-p.x)
	dirY := math.Copysign(1, p.y1-p.y0)
	switch {
	case d <= k:
		return Vec{p.enterX - side*math.Max(0, d), p.y0}
	case d <= k+c:
		return Vec{p.x, p.y0 + dirY*(d-k)}
	}
	return Vec{p.x + side*(d-k-c), p.y1}
}

func (p *patoPlay) place() {
	for i := range p.ducks {
		p.ducks[i] = p.at(p.s - float64(i)*patoSpacing)
	}
}

func patoStart(g *Game, s *sscnRun) sscnPlay {
	r := s.r
	ls := g.sscnLanes()
	top, bot := 1e9, -1e9
	for _, l := range ls {
		e := g.sscnEdge(l)
		top, bot = math.Min(top, math.Min(e, l.y)), math.Max(bot, math.Max(e, l.y))
	}
	if bot-top < 20 || bot-top > 160 {
		return nil
	}
	// a crossing a short walk from one of the screen edges, away from the works and the police
	// (their walk along the kerb from the edge never passes the roadworks or the parked police)
	wx, works := g.sscnWorksX()
	var xs []float64
	for x := 200.0; x <= g.lvl.W-200; x += 10 {
		if !g.sscnXOK(x) || x >= 400 && x <= g.lvl.W-400 {
			continue
		}
		e := sscnNearEdgeX(g, x)
		lo, hi := math.Min(e, x)-110, math.Max(e, x)+110
		if works && wx > lo && wx < hi || g.lvl.Def.CarTo.X > lo && g.lvl.Def.CarTo.X < hi {
			continue
		}
		xs = append(xs, x)
	}
	if len(xs) == 0 {
		return nil
	}
	p := &patoPlay{x: xs[r.Intn(len(xs))], y0: top - 4, y1: bot + 4, nextQ: g.time + 1}
	if r.Intn(2) == 0 {
		p.y0, p.y1 = p.y1, p.y0
	}
	p.enterX = sscnNearEdgeX(g, p.x)
	p.ducks = make([]Vec, 5+r.Intn(2))
	p.place()
	return p
}

// stopper: a vehicle that stops for nobody is coming at the crossing (the tank, the monster truck, the tow truck of
// the wrecks: the queues of streetHold do not hold them).
func (p *patoPlay) stopper(g *Game) bool {
	for _, a := range g.amb {
		if a.dead || !(a.kind == ambTank || a.kind == ambTow || a.name == "monstertruck") {
			continue
		}
		if ahead := (p.x - a.x) * math.Copysign(1, a.v0); ahead > -a.length/2 && ahead < 220 {
			return true
		}
	}
	return false
}

// laneFree: no vehicle near the crossing in any lane (they never step in front of a car that is about to pass).
func (p *patoPlay) laneFree(g *Game) bool {
	for _, a := range g.amb {
		if a.dead || !(roadKind(a.kind) || a.kind == ambTow) || a.v0 == 0 {
			continue
		}
		if math.Abs(a.x-p.x) < patoClear+a.length/2 {
			return false
		}
	}
	return true
}

func (p *patoPlay) onRoad(i int) bool {
	lo, hi := math.Min(p.y0, p.y1)+3, math.Max(p.y0, p.y1)-3
	return p.ducks[i].Y > lo && p.ducks[i].Y < hi
}

func (p *patoPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	p.step += dt * 6
	k, c, o := p.way()
	nd := float64(len(p.ducks)-1) * patoSpacing
	crossing := p.s > k && p.s-nd < k+c // one of them is on the road
	// the queues in front of them, in every lane, while one of them is on the road
	if crossing {
		for _, l := range g.sscnLanes() {
			first := g.streetHold(p.x-l.dir*24, l.y, l.dir, 30)
			if first != nil && !p.saidCar {
				p.saidCar = true
				g.sscnSay(Vec{first.x, first.y}, pevPick(r, patoCar), 2.4)
			}
		}
		if !p.fled && p.stopper(g) {
			p.fled = true
			for i := range p.ducks {
				pevPuff(g, p.ducks[i], 3, r)
			}
			g.sscnSay(p.ducks[0], patoQuack[1], 1.6)
		}
	}
	if g.time >= p.nextQ && p.phase < 4 && p.ducks[0].X > 0 && p.ducks[0].X < g.lvl.W {
		p.nextQ = g.time + 4 + r.Float64()*3
		g.sscnSay(p.ducks[0], pevPick(r, patoQuack), 1.4)
	}
	switch p.phase {
	case 0: // along the kerb to the crossing, in a line behind the mother
		p.s = math.Min(k, p.s+patoWalkV*dt)
		if p.s >= k {
			p.phase, p.t0 = 1, g.time
		}
	case 1: // they step onto the road only with no vehicle near
		if p.laneFree(g) {
			p.phase, p.t0 = 2, g.time
		}
	case 2, 3:
		v := patoWalkV
		if crossing {
			v = patoSpeed
		}
		if p.fled {
			v = 70
		}
		p.s += v * dt
		if p.s-nd > k+c {
			p.phase = 3
		}
		if p.s-nd >= k+c+o+30 {
			p.phase = 4
		}
	case 4:
		return true
	}
	p.place()
	return false
}

func (p *patoPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	down := p.y1 > p.y0
	k, c, _ := p.way()
	to := math.Copysign(1, p.x-p.enterX) // the way they walk to the crossing
	for i, d := range p.ducks {
		d, big := d, i == 0
		st := p.step + float64(i)
		fx := to
		if p.s-float64(i)*patoSpacing > k+c {
			fx = -to // back along the far kerb
		}
		items = append(items, drawItem{d.Y, func() { g.sscnDrawDuck(dst, d, big, down, fx, st) }})
	}
	return items
}

func (p *patoPlay) end(g *Game, s *sscnRun) { p.ducks = nil }

// ---- 36: the peloton (and one on a unicycle at the back) ------------------------------------------------------

type cicloPlay struct {
	v       *sscnVeh
	cols    []int
	nextSay float64
	said    int
}

const cicloLen = 150.0

func cicloStart(g *Game, s *sscnRun) sscnPlay {
	r := s.r
	l := g.sscnPickLane(r)
	p := &cicloPlay{v: g.sscnVehOf("ciclistas", l, 74, cicloLen), nextSay: g.time + 4}
	for i := 0; i < 6; i++ {
		p.cols = append(p.cols, r.Intn(6))
	}
	return p
}

// riderAt: where cyclist i rides (0 leads); 6 is the one on the unicycle, at the back and wobbling.
func (p *cicloPlay) riderAt(g *Game, i int) Vec {
	a := p.v.a
	dir := p.v.l.dir
	if i == 6 {
		lag := 4 * math.Sin(g.time*2.3)
		return Vec{a.x - dir*(cicloLen/2-8+lag), a.y}
	}
	dy := float64(i%2)*5 - 2
	return Vec{math.Round(a.x + dir*(cicloLen/2-12-float64(i)*17)), a.y + dy}
}

func (p *cicloPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	v := p.v
	g.sscnVehTick(v, r)
	if v.left {
		return true
	}
	if v.entered && g.time >= p.nextSay && p.said < 3 && v.a.x > 100 && v.a.x < g.lvl.W-100 {
		p.nextSay = g.time + 3
		if p.said == 1 {
			g.sscnSay(p.riderAt(g, 6), pevPick(r, cicloUni), 2)
		} else {
			g.sscnSay(p.riderAt(g, 0), pevPick(r, cicloSay), 2)
		}
		p.said++
	}
	return false
}

func (p *cicloPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	v := p.v
	if !v.shown() {
		return items
	}
	right := v.right()
	f := int(v.a.phase*6) % 2
	for i := 0; i <= 6; i++ {
		i := i
		at := p.riderAt(g, i)
		if i == 6 {
			items = append(items, drawItem{at.Y, func() { g.sscnBlit(dst, sscnUnicycleImg(f), at.X, at.Y, !right) }})
			continue
		}
		col := p.cols[i]
		items = append(items, drawItem{at.Y, func() { g.sscnBlit(dst, sscnCyclistImg(col, (f+i)%2), at.X, at.Y, !right) }})
	}
	return items
}

func (p *cicloPlay) end(g *Game, s *sscnRun) { g.sscnVehEnd(p.v) }

// ---- 37: the speed camera ---------------------------------------------------------------------------------

type radarPlay struct {
	l       sscnLane
	tech    *pevPerf
	at      Vec // the radar
	v       *sscnVeh
	phase   int // 0 the technician brings it, 1 the fast car comes, 2 flash and wave, 3 he takes it away, 4 done
	t0      float64
	flashT  float64
	waveT   float64
	carried bool
}

func radarStart(g *Game, s *sscnRun) sscnPlay {
	r := s.r
	l := g.sscnPickLane(r)
	// the radar stands a short walk from the screen edge the cars of the lane come from
	from := -40.0
	if l.dir < 0 {
		from = g.lvl.W + 40
	}
	var xs []float64
	for x := 200.0; x <= g.lvl.W-200; x += 10 {
		if g.sscnXOK(x) && math.Abs(x-from) < 380 {
			xs = append(xs, x)
		}
	}
	if len(xs) == 0 {
		return nil
	}
	x := xs[r.Intn(len(xs))]
	strip := g.sscnStrip(l)
	p := &radarPlay{l: l, at: Vec{x, strip + l.sd*2}, carried: true}
	p.tech = sscnPerson(r, Vec{from, strip}, sscnDirOf(-l.dir), func(sp *CharSpec) {
		sp.Top, sp.Bottom, sp.Shirt, sp.Pants = TopVest, BotPants, hx(0xd8e040), hx(0x2e3e62)
		sp.Hat, sp.HatCol = HatCap, hx(0x2a3a6a)
	})
	p.tech.path = []Vec{{x - l.dir*14, strip}}
	return p
}

func (p *radarPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := s.r
	age := g.time - p.t0
	if p.v != nil {
		g.sscnVehTick(p.v, r)
	}
	switch p.phase {
	case 0:
		if sscnWalk(p.tech, 40, dt) || age > 14 {
			p.carried = false
			p.tech.dir = sscnDirOf(p.l.dir)
			p.phase, p.t0 = 1, g.time
			p.v = g.sscnVehOf("radar", p.l, 185, 66)
		}
	case 1:
		v := p.v
		if v.a.dead || v.left {
			p.phase, p.t0 = 3, g.time
			break
		}
		if v.entered && v.passed(p.at.X) {
			p.phase, p.t0, p.flashT, p.waveT = 2, g.time, g.time+0.3, g.time+1.6
			g.sscnLog("radar flash at x=%.0f", p.at.X)
			g.sscnSay(Vec{v.a.x, v.a.y}, pevPick(r, radarWave), 2.2)
		}
		if age > 25 { // the car never came (a jam): he packs up
			p.phase, p.t0 = 3, g.time
		}
	case 2:
		if age > 1.4 {
			g.sscnSay(p.tech.pos, pevPick(r, radarTech), 2.2)
			p.phase, p.t0 = 3, g.time
		}
	case 3:
		if age > 2 && !p.carried {
			p.carried = true
			from := -40.0
			if p.l.dir < 0 {
				from = g.lvl.W + 40
			}
			p.tech.path = []Vec{{from, p.tech.pos.Y}}
		}
		if p.carried && (sscnWalk(p.tech, 40, dt) || sscnOffScreen(g, p.tech.pos)) {
			if p.v == nil || p.v.left || !p.v.entered {
				p.phase = 4
				return true
			}
		}
	case 4:
		return true
	}
	return false
}

func (p *radarPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	t := p.tech
	if p.phase < 4 {
		items = append(items, drawItem{t.pos.Y, func() {
			anim := AnimIdle
			if p.carried {
				anim = AnimCarry
			}
			g.sscnDrawPerson(dst, t, anim, t.anim, false)
			if p.carried {
				g.sscnDrawRadar(dst, Vec{t.pos.X + 2, t.pos.Y - 10}, p.l.dir < 0, false)
			}
		}})
		if !p.carried {
			at := p.at
			flash := g.time < p.flashT
			items = append(items, drawItem{at.Y, func() { g.sscnDrawRadar(dst, at, p.l.dir < 0, flash) }})
		}
	}
	if v := p.v; v != nil && v.shown() {
		a := v.a
		right := v.right()
		items = append(items, drawItem{a.y, func() {
			g.sscnDrawProp(dst, "car", 0, a.x, a.y, right)
			if g.time < p.waveT { // the driver's hand out of the window, waving
				hx, hy := math.Round(g.wx(a.x-v.l.dir*6)), math.Round(g.wy(a.y-26))
				w := float64(int(g.time*8) % 2)
				fillRect(dst, hx-1+w*2, hy-6, 3, 3, c(0xe8b890))
				fillRect(dst, hx, hy-3, 2, 4, c(0xe8b890))
			}
		}})
	}
	return items
}

func (p *radarPlay) end(g *Game, s *sscnRun) {
	if p.v != nil {
		g.sscnVehEnd(p.v)
	}
}

// ---- 38: the limousine with the short red carpet ------------------------------------------------------------

type limoPlay struct {
	v      *sscnVeh
	stopX  float64
	door   Vec
	end_   Vec // the end of the carpet (on the pavement)
	star   *pevPerf
	spec   CharSpec
	phase  int     // 0 coming, 1 the carpet rolls out, 2 he walks it, 3 poses, 4 into the party (or back in), 5 carpet in, 6 leaving
	carpet float64 // 0..1 rolled out
	t0     float64
	joins  bool
	nextFx float64
}

// limoCarpetLen: how far the carpet reaches beyond the kerb: further on the far pavement (above the road), where the
// car itself hides the first part of it.
func limoCarpetLen(sd float64) float64 {
	if sd < 0 {
		return 26
	}
	return 12
}

func limoStart(g *Game, s *sscnRun) sscnPlay {
	r := s.r
	// a lane with an open pavement beyond it (the street at the edge of the map has only one): the end of the carpet
	ls := g.sscnLanes()
	r.Shuffle(len(ls), func(i, j int) { ls[i], ls[j] = ls[j], ls[i] })
	var xs []float64
	var l sscnLane
	for _, l = range ls {
		e := g.sscnEdge(l)
		for x := 200.0; x <= g.lvl.W-200; x += 20 {
			if !g.sscnXOK(x) {
				continue
			}
			q := Vec{x, e + l.sd*limoCarpetLen(l.sd)}
			if f := g.lvl.NearestFree(q); dist(f, q) < 4 && !g.lvl.InPool(f) && !g.lvl.SolidP(f.X, f.Y) {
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
	p := &limoPlay{stopX: xs[r.Intn(len(xs))]}
	p.v = g.sscnVehOf("limusina", l, 68, 140)
	p.spec = genericSpec(r)
	p.spec.Name, p.spec.DisplayName = "", ""
	p.spec.Top, p.spec.Bottom, p.spec.Shirt, p.spec.Pants = TopSuit, BotPants, hx(0xf4f4f0), hx(0x1c1c24)
	p.spec.Glasses, p.spec.Hat, p.spec.Weapon, p.spec.Carry, p.spec.Ride = GlassShades, 0, 0, 0, 0
	return p
}

func (p *limoPlay) update(g *Game, s *sscnRun, dt float64) bool {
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
			e := g.sscnEdge(v.l)
			p.door = Vec{v.a.x + v.l.dir*10, v.a.y + v.l.sd*6}
			p.end_ = Vec{p.door.X, e + v.l.sd*limoCarpetLen(v.l.sd)}
		}
	case 1:
		p.carpet = math.Min(1, age/1.2)
		if p.carpet >= 1 {
			p.phase, p.t0 = 2, g.time
			p.star = newPevPerf(p.spec, p.door, DirDown)
			if v.l.sd < 0 {
				p.star.dir = DirUp
			}
			p.star.path = []Vec{p.end_}
		}
	case 2:
		if sscnWalk(p.star, 16, dt) || age > 8 {
			p.phase, p.t0 = 3, g.time
			g.sscnSay(p.star.pos, pevPick(r, limoSay), 2.4)
		}
	case 3:
		if g.time >= p.nextFx { // the flashes of the cameras
			p.nextFx = g.time + 0.3
			f := Vec{p.star.pos.X + (r.Float64()*2-1)*30, p.star.pos.Y + v.l.sd*(14+r.Float64()*10)}
			g.burst(f, 4, 26, color.RGBA{0xff, 0xf8, 0xe0, 255}, 0.18, 2, 0)
		}
		if age > 3 {
			p.phase, p.t0 = 4, g.time
			p.joins = g.guestRoom() > 0
			if p.joins {
				before := len(g.guests)
				g.addGuestAt(p.end_)
				if len(g.guests) > before {
					gu := g.guests[len(g.guests)-1]
					spec := p.spec
					gu.cs = newCharSet(&spec)
					gu.dir = p.star.dir
				} else {
					p.joins = false
				}
			}
			if !p.joins {
				g.sscnSay(p.star.pos, limoFull[0], 2.2)
				p.star.path = []Vec{p.door}
			}
		}
	case 4:
		if p.joins || sscnWalk(p.star, 16, dt) || age > 8 {
			p.star = nil
			p.phase, p.t0 = 5, g.time
		}
	case 5:
		p.carpet = math.Max(0, 1-age/1.0)
		if p.carpet <= 0 && g.sscnVehGo(v, dt, false) {
			p.phase, p.t0 = 6, g.time
		}
	case 6:
		return v.left
	}
	return false
}

func (p *limoPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	v := p.v
	if !v.shown() {
		return items
	}
	a := v.a
	right := v.right()
	if p.carpet > 0 {
		d, e := p.door, p.end_
		k := p.carpet
		items = append(items, drawItem{math.Min(d.Y, e.Y) - 40, func() {
			y0, y1 := math.Min(d.Y, d.Y+(e.Y-d.Y)*k), math.Max(d.Y, d.Y+(e.Y-d.Y)*k)
			x0 := math.Round(g.wx(d.X - 7))
			top, bot := math.Round(g.wy(y0)), math.Round(g.wy(y1))
			fillRect(dst, x0, top, 14, bot-top+1, c(0xc8202a))
			fillRect(dst, x0, top, 1, bot-top+1, c(0xe8c040))
			fillRect(dst, x0+13, top, 1, bot-top+1, c(0xe8c040))
		}})
	}
	items = append(items, drawItem{a.y, func() {
		g.sscnBlit(dst, limoCentred(false), a.x, a.y, right)
	}})
	if st := p.star; st != nil {
		anim := AnimIdle
		if p.phase == 3 {
			anim = AnimWave
		}
		items = append(items, drawItem{st.pos.Y, func() { g.sscnDrawPerson(dst, st, anim, g.time*3, false) }})
	}
	return items
}

func (p *limoPlay) end(g *Game, s *sscnRun) {
	p.star, p.carpet = nil, 0
	g.sscnVehEnd(p.v)
}
