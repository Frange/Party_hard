package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// Pedestrian street scenes, second part (scenes_ped.go): 49 the skater, 50 the paint truck, 51 the accordionist,
// 55 the postman and his dog.

var (
	skaterGo    = pevTexts("¡Mirad este truco!", "¡Grabadme!", "¡Un kickflip!")
	skaterOk    = pevTexts("¡Estoy bien!", "Era parte del truco", "El cono se ha movido solo")
	skaterFlee  = pevTexts("¡Ni de broma!", "¡Me piro!")
	pinturaWet  = pevTexts("¡Pintura fresca!", "¡No piséis la raya!")
	pinturaStep = pevTexts("¡Uy! ¡Pintura fresca!", "¿Ahora tengo pies de colores?")
	acordTune   = pevTexts("¡Una monedita!", "¡Esta es de mi pueblo!", "¡Música para los novios!")
	acordCop    = pevTexts("Yo solo pasaba por aquí...", "*silba*", "¿Música? ¿Qué música?")
	acordBack   = pevTexts("Y seguimos...", "¡Otra de las mías!")
	carteroMail = pevTexts("¡Correo!", "¡Carta para usted!", "¡Otra factura!")
	carteroRun  = pevTexts("¡Otra vez no!", "¡Perro malo!", "¡Socorro, el perro!")
	carteroSafe = pevTexts("Uf... de buena me libro")
)

const (
	pedLblPasser = "Peatón"
	pedLblAccord = "Acordeonista"
	pedLblPost   = "Cartero"
)

func init() {
	registerStreetScene(&sscnDef{ID: "skater", Name: "Skater que se estrella contra un cono", start: skaterStart})
	registerStreetScene(&sscnDef{ID: "pintura", Name: "Camión que pinta la raya", start: pinturaStart})
	registerStreetScene(&sscnDef{ID: "acordeon", Name: "Acordeonista en la esquina", start: acordStart})
	registerStreetScene(&sscnDef{ID: "cartero", Name: "Cartero perseguido por un perro", start: carteroStart})
	for es, en := range map[string]string{
		"¡Mirad este truco!": "Watch this trick!", "¡Grabadme!": "Film me!", "¡Un kickflip!": "A kickflip!",
		"¡Estoy bien!": "I'm fine!", "Era parte del truco": "That was part of the trick", "El cono se ha movido solo": "The cone moved by itself",
		"¡Ni de broma!": "No way!", "¡Me piro!": "I'm out!",
		"¡Pintura fresca!": "Wet paint!", "¡No piséis la raya!": "Don't step on the line!",
		"¡Uy! ¡Pintura fresca!": "Oops! Wet paint!", "¿Ahora tengo pies de colores?": "Now I've got colourful feet?",
		"¡Una monedita!": "Spare a coin!", "¡Esta es de mi pueblo!": "This one's from my village!", "¡Música para los novios!": "Music for the lovebirds!",
		"Yo solo pasaba por aquí...": "I was just passing by...", "*silba*": "*whistles*", "¿Música? ¿Qué música?": "Music? What music?",
		"Y seguimos...": "And on we go...", "¡Otra de las mías!": "Another one of mine!",
		"¡Correo!": "Mail!", "¡Carta para usted!": "A letter for you!", "¡Otra factura!": "Another bill!",
		"¡Otra vez no!": "Not again!", "¡Perro malo!": "Bad dog!", "¡Socorro, el perro!": "Help, the dog!",
		"Uf... de buena me libro": "Phew... that was close",
		pedLblPasser:              "Pedestrian", pedLblAccord: "Accordionist", pedLblPost: "Postman",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// pedPlayerNear: a living player within d of p.
func (g *Game) pedPlayerNear(p Vec, d float64) bool {
	for _, pl := range g.players() {
		if pl != nil && !pl.dead && dist(pl.pos, p) < d {
			return true
		}
	}
	return false
}

// ---- 49: the skater ------------------------------------------------------------------------------------------------

type skaterPlay struct {
	w       pedWay
	dir     float64
	strip   float64 // the asphalt by the kerb
	pf      *pevPerf
	csRide  *CharSet
	csWalk  *CharSet
	trickX  float64
	coneX   float64
	cone    bool // the cone stands (false: knocked over)
	board   Vec  // the board on its own (after the fall)
	boardV  float64
	hasBrd  bool
	phase   int // 0 riding, 1 the trick, 2 the tumble, 3 lying, 4 to his board, 5 walking off, 6 fleeing, 7 over
	t0      float64
	jumpH   float64
	r       *rand.Rand
	fledOut bool
}

const (
	skaterSpeed = 84.0
	skaterJump  = 0.55
)

func skaterStart(g *Game, s *sscnRun) sscnPlay {
	w, ok := g.pedWayOf()
	if !ok {
		return nil
	}
	r := s.r
	dir := pedRandDir(r)
	p := &skaterPlay{w: w, dir: dir, r: r, cone: true, hasBrd: true}
	p.strip = g.sscnStrip(w.l)
	p.trickX = g.pedFrom(dir) + dir*(280+r.Float64()*240)
	p.coneX = p.trickX + dir*62
	if !g.sscnXOK(p.coneX) && !g.sscnXOK(p.trickX) {
		p.trickX = g.lvl.W/2 - dir*60
		p.coneX = p.trickX + dir*62
	}
	dress := func(sp *CharSpec) {
		sp.Top, sp.Shirt, sp.Shirt2, sp.Pants = TopHoodie, hx(0xe86a20), hx(0xe86a20), hx(0x2a3a5a)
		sp.Hat, sp.HatCol, sp.Mask, sp.MaskKind, sp.Stature = HatBeanie, hx(0x2a2a34), color.RGBA{}, 0, 0
		sp.RideCol = hx(0x40c0a0)
	}
	spec := genericSpec(r)
	spec.Name, spec.DisplayName = "", ""
	spec.Weapon, spec.Carry = 0, 0
	dress(&spec)
	ride := spec
	ride.Ride = 2
	p.pf = newPevPerf(ride, Vec{g.pedFrom(dir), p.strip}, sscnDirOf(dir))
	p.csRide = p.pf.cs
	walk := spec
	walk.Ride, walk.noOverride = 0, true
	p.csWalk = newCharSet(&walk)
	return p
}

func (p *skaterPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := p.r
	pf := p.pf
	// he never lets a player come close: he runs away (he cannot be stabbed)
	if p.phase < 6 && pf.pos.X > -10 && pf.pos.X < g.lvl.W+10 && g.pedPlayerNear(pf.pos, 46) {
		p.phase, p.t0, p.jumpH = 6, g.time, 0
		g.sscnSay(pf.pos, pevPick(r, skaterFlee), 1.8)
		if p.hasBrd || dist(pf.pos, p.board) < 30 {
			p.hasBrd = true
			pf.cs = p.csRide
		} else {
			pf.cs = p.csWalk
		}
	}
	if !p.hasBrd && p.boardV != 0 { // the board rolls on alone and stops
		p.board.X += p.boardV * dt
		p.boardV *= math.Pow(0.3, dt)
		if math.Abs(p.boardV) < 4 {
			p.boardV = 0
		}
	}
	switch p.phase {
	case 0:
		if pf.pos.X > 0 && pf.pos.X < g.lvl.W && p.t0 == 0 {
			p.t0 = 1
			g.sscnSay(pf.pos, pevPick(r, skaterGo), 1.8)
		}
		if pedGo(pf, Vec{p.trickX, p.strip}, skaterSpeed, dt) {
			p.phase, p.t0 = 1, g.time
			pf.cs = p.csWalk
			p.hasBrd = false
			p.board = pf.pos
		}
	case 1: // in the air: the board spins under him
		u := (g.time - p.t0) / skaterJump
		p.jumpH = math.Sin(math.Min(1, u)*math.Pi) * 14
		pf.pos.X += p.dir * skaterSpeed * dt
		p.board = Vec{pf.pos.X, p.strip}
		pf.moving = false
		if u >= 1 {
			p.phase, p.t0, p.jumpH = 2, g.time, 0
			p.boardV = p.dir * 90 // the board shoots off, he does not land on it
			p.board.X += p.dir * 6
		}
	case 2: // he tumbles on into the cone
		pf.pos.X += p.dir * 70 * dt
		pf.moving = false
		if (pf.pos.X-p.coneX)*p.dir >= -4 || g.time-p.t0 > 0.6 {
			p.cone = false
			p.phase, p.t0 = 3, g.time
			g.snd.Play("thud")
			g.sscnLog("skater: crashed at %.0f,%.0f", pf.pos.X, pf.pos.Y)
		}
	case 3: // lying, with stars
		if g.time-p.t0 > 2.4 {
			p.phase, p.t0 = 4, g.time
			g.sscnSay(pf.pos, pevPick(r, skaterOk), 2.4)
		}
	case 4: // limps to his board and picks it up
		if pedGo(pf, Vec{p.board.X, p.strip}, 24, dt) && p.boardV == 0 {
			p.phase = 5
		}
	case 5:
		if pedGo(pf, Vec{g.pedTo(p.dir), p.strip}, 24, dt) || pedOut(g, pf) {
			p.phase = 7
		}
	case 6: // away to the nearest edge, on the board if he has it
		sp := 64.0
		if p.hasBrd {
			sp = 120
		}
		pedGo(pf, Vec{sscnNearEdgeX(g, pf.pos.X), p.strip}, sp, dt)
		if pedOut(g, pf) {
			p.phase = 7
		}
	case 7:
		return true
	}
	return false
}

func (p *skaterPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	plot := g.plotter(dst)
	pf := p.pf
	// the cone (standing, or knocked over after the crash)
	cy := p.strip + 1
	items = append(items, drawItem{cy, func() {
		x, y := g.pevXY(Vec{p.coneX, cy})
		or, wh, dk := color.RGBA{0xf0, 0x6a, 0x1a, 255}, color.RGBA{0xf4, 0xf4, 0xf0, 255}, color.RGBA{0x2a, 0x2a, 0x30, 255}
		if p.cone {
			plot(x-4, y-1, 9, 2, dk)
			plot(x-3, y-5, 7, 4, or)
			plot(x-2, y-9, 5, 4, or)
			plot(x-1, y-12, 3, 3, or)
			plot(x-2, y-7, 5, 1, wh)
			plot(x, y-11, 1, 1, wh)
			return
		}
		k := int(p.dir)
		plot(x-5*k-1, y-4, 3, 4, dk) // the base on its side
		for i := 0; i < 9; i++ {
			h := 3 - i/3
			plot(x-3*k+i*k, y-2-h/2, 1, h, or)
		}
		plot(x+k, y-3, 1, 2, wh)
	}})
	// the board on its own
	if !p.hasBrd && p.phase >= 1 && p.phase <= 6 {
		items = append(items, drawItem{p.board.Y - 0.1, func() {
			x, y := g.pevXY(p.board)
			if p.phase == 1 { // spinning in the air
				y -= int(p.jumpH * 0.4)
				switch int(g.time*16) % 3 {
				case 0:
					plot(x-6, y-3, 12, 2, color.RGBA{0x40, 0xc0, 0xa0, 255})
				case 1:
					plot(x-6, y-3, 12, 1, color.RGBA{0x22, 0x22, 0x28, 255})
				default:
					plot(x-1, y-7, 2, 7, color.RGBA{0x40, 0xc0, 0xa0, 255})
				}
				return
			}
			plot(x-6, y-3, 12, 2, color.RGBA{0x40, 0xc0, 0xa0, 255})
			plot(x-5, y-1, 2, 1, color.RGBA{0x22, 0x22, 0x28, 255})
			plot(x+3, y-1, 2, 1, color.RGBA{0x22, 0x22, 0x28, 255})
		}})
	}
	if pf.dead || pedOut(g, pf) && p.phase > 0 {
		return items
	}
	items = append(items, drawItem{pf.pos.Y, func() {
		switch p.phase {
		case 1:
			g.drawActor(dst, pf.cs, AnimCheer, g.time*6, pf.pos, pf.dir, -p.jumpH, false)
		case 2:
			g.drawActor(dst, pf.cs, AnimFall, math.Min(2.9, (g.time-p.t0)*5), pf.pos, pf.dir, 0, false)
		case 3:
			g.drawLying(dst, pf.cs, false, pf.pos)
			cx, cy := g.pevXY(pf.pos)
			drawStarsPix(plot, cx, cy-10, 1, g.time)
		default:
			anim := AnimIdle
			if p.phase == 6 && !p.hasBrd {
				g.sscnDrawPerson(dst, pf, AnimRun, 0, true)
				return
			}
			if pf.cs == p.csRide {
				pf.moving = false // on the board he glides: no steps
				g.drawActor(dst, pf.cs, anim, g.time*3, pf.pos, pf.dir, 0, false)
				return
			}
			g.sscnDrawPerson(dst, pf, anim, g.time*3, false)
			if p.phase == 5 { // the board under his arm
				x, y := g.pevXY(pf.pos)
				plot(x-5, y-12, 10, 2, color.RGBA{0x40, 0xc0, 0xa0, 255})
			}
		}
	}})
	return items
}

func (p *skaterPlay) end(g *Game, s *sscnRun) {}

// ---- 50: the paint truck and the wet line --------------------------------------------------------------------------

type pinturaPrint struct {
	pos Vec
	col color.RGBA
	t0  float64
}

type pinturaFeet struct {
	until float64
	last  Vec
	left  bool
}

type pinturaPlay struct {
	w        pedWay
	v        *sscnVeh
	lineY    float64
	lo, hi   float64 // painted from lo to hi
	painting bool
	col      color.RGBA
	feet     map[any]*pinturaFeet
	prints   []pinturaPrint
	passer   *pevPerf
	passPh   int // 0 not yet, 1 walking to the line, 2 stepping on it, 3 walking off, 4 gone
	passX    float64
	passDir  float64
	dryAt    float64 // the line is dry and goes (the end of the scene)
	phase    int     // 0 truck painting, 1 truck gone, 2 over
	t0       float64
	r        *rand.Rand
	saidWet  bool
}

const (
	pinturaLen    = 64.0
	pinturaFeetT  = 8.0 // seconds of painted feet after stepping on the line
	pinturaPrintT = 9.0 // a footprint fades in this time
	pinturaMax    = 260
	pinturaDry    = 22.0 // the line stays wet this long after the truck left
)

var pinturaCols = []color.RGBA{{0xf4, 0xd0, 0x20, 255}, {0xf0, 0x50, 0xa8, 255}, {0x30, 0xc8, 0xe8, 255}, {0x50, 0xd0, 0x50, 255}}

func pinturaStart(g *Game, s *sscnRun) sscnPlay {
	w, ok := g.pedWayOf()
	if !ok {
		return nil
	}
	r := s.r
	p := &pinturaPlay{w: w, r: r, col: pinturaCols[r.Intn(len(pinturaCols))], feet: map[any]*pinturaFeet{}, lo: 1e9, hi: -1e9}
	p.v = g.sscnVehOf("pintura", w.l, 34, pinturaLen)
	p.lineY = math.Round(w.edge - w.l.sd*4)
	p.passDir = w.l.dir
	return p
}

// nozzle: where the paint comes out (behind the truck, on the kerb side).
func (p *pinturaPlay) nozzle() float64 { return p.v.a.x - p.v.l.dir*(pinturaLen/2+2) }

func (p *pinturaPlay) wet(g *Game) bool { return p.hi > p.lo && (p.dryAt == 0 || g.time < p.dryAt) }

// onLine: a foot at pos is on the wet paint.
func (p *pinturaPlay) onLine(g *Game, pos Vec) bool {
	return p.wet(g) && math.Abs(pos.Y-p.lineY) <= 3 && pos.X >= p.lo && pos.X <= p.hi
}

// step: whoever walks on the line gets painted feet and leaves footprints for a while.
func (p *pinturaPlay) step(g *Game, key any, pos Vec) {
	f := p.feet[key]
	if p.onLine(g, pos) {
		if f == nil {
			f = &pinturaFeet{last: pos}
			p.feet[key] = f
		}
		f.until = g.time + pinturaFeetT
	}
	if f == nil || g.time > f.until {
		return
	}
	if dist(f.last, pos) < 6 {
		return
	}
	f.left = !f.left
	off := 2.0
	if f.left {
		off = -2
	}
	d := Vec{pos.X - f.last.X, pos.Y - f.last.Y}
	l := math.Max(0.01, math.Hypot(d.X, d.Y))
	f.last = pos
	if len(p.prints) >= pinturaMax {
		p.prints = p.prints[1:]
	}
	p.prints = append(p.prints, pinturaPrint{pos: Vec{pos.X - d.Y/l*off, pos.Y + d.X/l*off}, col: p.col, t0: g.time})
}

func (p *pinturaPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := p.r
	v := p.v
	g.sscnVehTick(v, r)
	if v.shown() && !v.a.dead {
		nx := p.nozzle()
		if nx > 0 && nx < g.lvl.W {
			p.lo, p.hi = math.Min(p.lo, nx), math.Max(p.hi, nx)
			if !p.saidWet && p.hi-p.lo > 120 {
				p.saidWet = true
				g.sscnSay(Vec{v.a.x, v.a.y - 30}, pevPick(r, pinturaWet), 2.2)
			}
		}
	}
	// the feet of everybody on foot
	for _, gu := range g.guests {
		if !gu.out() {
			p.step(g, gu, gu.pos)
		}
	}
	for _, pl := range g.players() {
		if pl != nil && !pl.dead {
			p.step(g, pl, pl.pos)
		}
	}
	for _, c := range g.cops {
		if c != nil {
			p.step(g, c, c.pos)
		}
	}
	p.passerUpdate(g, dt)
	if p.passer != nil && !p.passer.dead {
		p.step(g, p.passer, p.passer.pos)
	}
	switch p.phase {
	case 0:
		if v.left || v.entered && g.sscnGone(v.a) {
			p.phase = 1
			p.dryAt = g.time + pinturaDry
		}
	case 1:
		if g.time >= p.dryAt && (p.passPh == 0 || p.passPh == 4) {
			p.phase = 2
		}
	case 2:
		return true
	}
	return false
}

// passerUpdate: a passer-by on the pavement steps on the fresh line (so somebody always gets coloured feet).
func (p *pinturaPlay) passerUpdate(g *Game, dt float64) {
	r := p.r
	switch p.passPh {
	case 0:
		if p.phase > 0 || p.hi-p.lo < 260 {
			return
		}
		// he comes from the side the truck came from and steps on the line in the middle of the painted part
		p.passX = math.Max(p.lo+60, math.Min(p.hi-60, (p.lo+p.hi)/2))
		p.passer = sscnPerson(r, Vec{g.pedFrom(p.passDir), p.w.row}, sscnDirOf(p.passDir), nil)
		p.passPh = 1
	case 1:
		if pedGo(p.passer, Vec{p.passX, p.w.row}, 30, dt) {
			p.passPh = 2
		}
	case 2:
		if pedGo(p.passer, Vec{p.passX + p.passDir*12, p.lineY}, 26, dt) {
			p.passPh = 3
			g.sscnSay(p.passer.pos, pevPick(r, pinturaStep), 2.2)
			g.sscnLog("pintura: the passer-by on the line at %.0f,%.0f (painted %.0f..%.0f)", p.passer.pos.X, p.passer.pos.Y, p.lo, p.hi)
		}
	case 3:
		to := Vec{g.pedTo(p.passDir), p.w.row}
		if math.Abs(p.passer.pos.Y-p.w.row) > 1 {
			to = Vec{p.passer.pos.X + p.passDir*16, p.w.row}
		}
		pedGo(p.passer, to, 30, dt)
		if pedOut(g, p.passer) {
			p.passPh = 4
		}
	}
	if p.passer != nil && p.passer.dead && p.passPh < 4 {
		p.passPh = 4
	}
}

func (p *pinturaPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	plot := g.plotter(dst)
	// the line and the footprints lie on the ground (under everybody)
	items = append(items, drawItem{-1e6 + 1, func() {
		if p.hi > p.lo {
			a := 1.0
			if p.dryAt > 0 {
				a = math.Max(0, math.Min(1, (p.dryAt-g.time)/4))
			}
			col := p.col
			col.A = uint8(255 * a)
			col.R, col.G, col.B = uint8(float64(col.R)*a), uint8(float64(col.G)*a), uint8(float64(col.B)*a)
			x0, y := g.pevXY(Vec{p.lo, p.lineY})
			x1, _ := g.pevXY(Vec{p.hi, p.lineY})
			plot(x0, y-1, x1-x0, 2, col)
		}
		for _, f := range p.prints {
			age := (g.time - f.t0) / pinturaPrintT
			if age >= 1 {
				continue
			}
			a := 1 - age
			col := f.col
			col.A = uint8(230 * a)
			col.R, col.G, col.B = uint8(float64(col.R)*a), uint8(float64(col.G)*a), uint8(float64(col.B)*a)
			x, y := g.pevXY(f.pos)
			plot(x-1, y, 2, 1, col)
		}
	}})
	v := p.v
	if v.shown() {
		a := v.a
		items = append(items, drawItem{a.y, func() {
			g.sscnBlit(dst, sscnPaintTruckImg(p.col), a.x, a.y, v.l.dir < 0)
			if !v.standing && p.nozzle() > -10 && p.nozzle() < g.lvl.W+10 { // the drops of the nozzle
				x, y := g.pevXY(Vec{p.nozzle(), p.lineY})
				if int(g.time*10)%2 == 0 {
					plot(x, y-3, 1, 2, p.col)
				}
			}
		}})
	}
	if pf := p.passer; pf != nil && p.passPh >= 1 && p.passPh < 4 && !pf.dead {
		items = append(items, drawItem{pf.pos.Y, func() {
			anim := AnimIdle
			if p.passPh == 3 && math.Abs(pf.pos.Y-p.lineY) < 2 {
				anim = AnimPanic
			}
			g.sscnDrawPerson(dst, pf, anim, g.time*3, false)
		}})
	}
	return items
}

func (p *pinturaPlay) pevStab(g *Game, pl *Player, maxD float64) bool {
	if p.passer == nil || p.passPh == 0 || p.passPh >= 4 {
		return false
	}
	if g.pevStabPerf(pl, maxD, pedLblPasser, p.passer) {
		p.passPh = 4
		return true
	}
	return false
}

func (p *pinturaPlay) end(g *Game, s *sscnRun) {
	g.sscnVehEnd(p.v)
	p.prints, p.feet = nil, nil
}

// sscnPaintTruckImg: the small white road-marking truck with its paint tank and the nozzle at the back (nose RIGHT).
func sscnPaintTruckImg(col color.RGBA) PropImg {
	key := "painttruck" + string(rune('a'+int(col.R)%23))
	return sscnSprite(key, 62, 34, func(b *pixBuf) {
		vaBuild(b, 62, func(t *pixBuf) {
			body, stripe := c(0xf4f4ec), c(0xf0a020)
			t.rect(4, 14, 34, 14, c(0xb8bcc4)) // the flat bed
			t.rect(4, 14, 34, 1, c(0xd8dce4))
			t.ellipse(20, 14, 11, 6, col) // the paint tank
			t.rect(10, 8, 20, 6, col)
			t.rect(12, 8, 6, 2, shade(col, 1.25))
			t.rect(2, 22, 4, 8, c(0x3a3a46)) // the nozzle arm at the back
			t.rect(1, 29, 4, 2, col)
			t.rect(38, 6, 20, 22, body) // the cab
			t.rect(38, 6, 20, 1, shade(body, 1.1))
			t.rect(42, 8, 13, 9, vaGlassC)
			t.set(44, 14, vaShineC)
			t.set(45, 13, vaShineC)
			t.rect(38, 20, 20, 3, stripe)
			for x := 6; x < 38; x += 8 { // diagonal warning stripes on the bed
				t.rect(x, 24, 4, 3, stripe)
			}
			t.rect(57, 21, 2, 2, vaHeadC)
			t.rect(45, 2, 5, 4, vaAmberC) // the beacon
			t.rect(4, 22, 2, 3, vaTailC)
			vaWheel(t, 14, 29, 4.5, vaRimC)
			vaWheel(t, 48, 29, 4.5, vaRimC)
		}, nil)
	})
}

// ---- 51: the accordionist on the corner ----------------------------------------------------------------------------

type acordPlay struct {
	w       pedWay
	pf      *pevPerf
	spot    Vec
	inDir   float64 // the way he walks in (+1 right)
	phase   int     // 0 walking in, 1 playing, 2 quiet (a policeman), 3 walking off, 4 over, 5 dead
	t0      float64
	playFor float64
	quietT  float64 // the policeman is gone since this time
	nextSay float64
	coins   int
	r       *rand.Rand
}

func acordStart(g *Game, s *sscnRun) sscnPlay {
	w, ok := g.pedWayOf()
	if !ok {
		return nil
	}
	r := s.r
	p := &acordPlay{w: w, r: r, playFor: 40 + r.Float64()*12}
	// a corner: by one edge of the screen (a margin for the sprite and the hat)
	side := pedRandDir(r)
	p.spot = Vec{46, w.row}
	p.inDir = 1
	if side > 0 {
		p.spot.X, p.inDir = g.lvl.W-46, -1
	}
	if run := g.rwActive(); run != nil && math.Abs(p.spot.X-run.site.hole.X) < 120 {
		p.spot.X, p.inDir = g.lvl.W-p.spot.X, -p.inDir
	}
	p.pf = sscnPerson(r, Vec{g.pedFrom(p.inDir), w.row}, sscnDirOf(p.inDir), func(sp *CharSpec) {
		sp.Top, sp.Shirt, sp.Shirt2, sp.Pants = TopVest, hx(0x8a2a3a), hx(0xf0e8d8), hx(0x2a2a34)
		sp.Hat, sp.HatCol, sp.Beard, sp.Mask, sp.MaskKind = HatFedora, hx(0x3a3a46), BeardMustache, color.RGBA{}, 0
	})
	return p
}

// copNear: a policeman (alive) within d.
func (g *Game) pedCopNear(p Vec, d float64) bool {
	for _, c := range g.cops {
		if c != nil && dist(c.pos, p) < d {
			return true
		}
	}
	return false
}

func (p *acordPlay) hat() Vec { return Vec{p.spot.X + p.inDir*14, p.spot.Y + 2} }

func (p *acordPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := p.r
	pf := p.pf
	if pf.dead && p.phase != 5 {
		p.phase, p.t0 = 5, g.time // his music stops with him
	}
	switch p.phase {
	case 0:
		if pedGo(pf, p.spot, 26, dt) {
			p.phase, p.t0 = 1, g.time
			g.sscnLog("acordeon: playing at %.0f,%.0f", pf.pos.X, pf.pos.Y)
			pf.dir = DirDown
		}
	case 1:
		pf.dir = DirDown
		if g.pedCopNear(pf.pos, 170) {
			p.phase, p.quietT = 2, 0
			g.sscnLog("acordeon: a policeman, quiet")
			g.sscnSay(pf.pos, pevPick(r, acordCop), 2.4)
			break
		}
		if g.time >= p.nextSay {
			p.nextSay = g.time + 8 + r.Float64()*4
			if r.Intn(2) == 0 {
				g.sscnSay(pf.pos, pevPick(r, acordTune), 2)
			}
			if r.Intn(2) == 0 && p.coins < 9 {
				p.coins++
			}
		}
		if g.time-p.t0 > p.playFor {
			p.phase = 3
		}
	case 2: // quiet, whistling, the accordion behind his back
		p.t0 += dt // the time hiding does not count
		if g.pedCopNear(pf.pos, 200) {
			p.quietT = 0
			break
		}
		if p.quietT == 0 {
			p.quietT = g.time
		}
		if g.time-p.quietT > 1.5 {
			p.phase = 1
			g.sscnSay(pf.pos, pevPick(r, acordBack), 2)
		}
		if g.time-s.t0 > sscnMaxDur-12 {
			p.phase = 3
		}
	case 3:
		if pedGo(pf, Vec{g.pedFrom(p.inDir), p.w.row}, 26, dt) || pedOut(g, pf) {
			p.phase = 4
		}
	case 4:
		return true
	case 5:
		return g.time-p.t0 > 3
	}
	return false
}

// playing: his music sounds (the notes); never while quiet or dead.
func (p *acordPlay) playing() bool { return p.phase == 1 && !p.pf.dead }

func (p *acordPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	plot := g.plotter(dst)
	pf := p.pf
	if p.phase >= 1 && p.phase <= 2 {
		h := p.hat()
		items = append(items, drawItem{h.Y - 2, func() {
			x, y := g.pevXY(h)
			drawGroundHatPix(plot, x, y, 1, p.coins)
		}})
	}
	if pf.dead || pedOut(g, pf) && p.phase != 0 {
		return items
	}
	items = append(items, drawItem{pf.pos.Y, func() {
		anim := AnimIdle
		if p.phase == 2 {
			anim = AnimTired
		}
		g.sscnDrawPerson(dst, pf, anim, g.time*2, false)
		x, y := g.pevXY(pf.pos)
		red, rd, wh, bel := color.RGBA{0xc8, 0x28, 0x30, 255}, color.RGBA{0x80, 0x18, 0x20, 255}, color.RGBA{0xf4, 0xf0, 0xe8, 255}, color.RGBA{0x2a, 0x2a, 0x34, 255}
		switch {
		case p.playing() || pf.moving:
			// the accordion on his chest: two red boxes with buttons and the bellows between them opening and closing
			open := 3
			if p.playing() {
				open = 3 + int(math.Round((math.Sin(g.time*5)+1)*2.5))
			}
			l := x - 3 - open/2 - 3
			plot(l, y-20, 4, 9, red)
			plot(l, y-20, 4, 1, rd)
			plot(l+1, y-18, 1, 1, wh)
			plot(l+1, y-15, 1, 1, wh)
			for i := 0; i < open+2; i++ {
				cc := bel
				if i%2 == 0 {
					cc = wh
				}
				plot(l+4+i, y-19, 1, 7, cc)
			}
			rr := l + 4 + open + 2
			plot(rr, y-20, 4, 9, red)
			plot(rr, y-20, 4, 1, rd)
			plot(rr+2, y-18, 1, 1, wh)
			plot(rr+1, y-16, 1, 1, wh)
			plot(rr+2, y-14, 1, 1, wh)
			if p.playing() {
				drawNotesPix(plot, x, y-40, 1, g.time, 3)
			}
		case p.phase == 2: // whistling: a little note and the accordion peeking out behind him
			plot(x+6, y-17, 3, 7, red)
			if int(g.time*2)%2 == 0 {
				drawNotePix(plot, x+4, y-40, 1, wh, false)
			}
		}
	}})
	return items
}

func (p *acordPlay) pevStab(g *Game, pl *Player, maxD float64) bool {
	if p.phase >= 4 {
		return false
	}
	return g.pevStabPerf(pl, maxD, pedLblAccord, p.pf)
}

func (p *acordPlay) end(g *Game, s *sscnRun) { p.coins = 0 }

// ---- 55: the postman and the dog -----------------------------------------------------------------------------------

type carteroLetter struct {
	from, to Vec
	t0       float64
	fall     bool // dropped while running: it flutters down and lies there
}

type carteroPlay struct {
	w       pedWay
	dir     float64
	pf      *pevPerf
	dog     *Animal
	stops   []float64
	phase   int // 0 walking to a door, 1 delivering, 2 chased, 3 safe (the dog died), 4 over, 5 dead
	t0      float64
	letters []carteroLetter
	nextSay float64
	nextDrp float64
	dogOut  bool
	r       *rand.Rand
}

func carteroStart(g *Game, s *sscnRun) sscnPlay {
	w, ok := g.pedWayOf()
	if !ok {
		return nil
	}
	r := s.r
	dir := pedRandDir(r)
	p := &carteroPlay{w: w, dir: dir, r: r}
	x0 := g.pedFrom(dir)
	for k := 1; k <= 2; k++ {
		p.stops = append(p.stops, x0+dir*(float64(k)*150+r.Float64()*60))
	}
	p.pf = sscnPerson(r, Vec{x0, w.row}, sscnDirOf(dir), func(sp *CharSpec) {
		sp.Top, sp.Shirt, sp.Shirt2, sp.Pants = TopUniform, hx(0x2a5ab8), hx(0x2a5ab8), hx(0x2a3a6a)
		sp.Hat, sp.HatCol, sp.Mask, sp.MaskKind = HatCap, hx(0xf0c020), color.RGBA{}, 0
	})
	return p
}

func (p *carteroPlay) door(x float64) Vec { return Vec{x, p.w.edge + p.w.l.sd*(p.w.room+12)} }

func (p *carteroPlay) update(g *Game, s *sscnRun, dt float64) bool {
	r := p.r
	pf := p.pf
	if pf.dead && p.phase < 4 {
		p.phase, p.t0 = 5, g.time
	}
	if p.dog != nil && !p.dog.dead && p.dog.iconT > 0 {
		p.dog.iconT -= dt
	}
	switch p.phase {
	case 0:
		if len(p.stops) == 0 { // the dog comes out behind him
			p.phase, p.t0 = 2, g.time
			p.dog = &Animal{kind: animDog, pos: Vec{g.pedFrom(p.dir), p.w.row}, face: p.dir, coat: r.Intn(3), seed: r.Float64() * 10}
			g.sscnSay(pf.pos, pevPick(r, carteroRun), 2.2)
			g.sscnLog("cartero: the dog comes, postman at %.0f,%.0f", pf.pos.X, pf.pos.Y)
			break
		}
		if pedGo(pf, Vec{p.stops[0], p.w.row}, 26, dt) {
			p.phase, p.t0 = 1, g.time
			p.letters = append(p.letters, carteroLetter{from: Vec{pf.pos.X, pf.pos.Y - 12}, to: p.door(pf.pos.X), t0: g.time})
			g.sscnSay(pf.pos, pevPick(r, carteroMail), 1.8)
			g.sscnLog("cartero: a letter at %.0f,%.0f", pf.pos.X, pf.pos.Y)
		}
	case 1:
		pf.moving = false
		if g.time-p.t0 > 1.4 {
			p.stops = p.stops[1:]
			p.phase = 0
		}
	case 2: // the chase: he runs, the dog barks after him, letters fly
		pedGo(pf, Vec{g.pedTo(p.dir), p.w.row}, 58, dt)
		if !p.dog.dead {
			to := Vec{pf.pos.X - p.dir*12, pf.pos.Y + math.Sin(g.time*7)*2}
			pedDogStep(p.dog, to, 60, dt, func(v Vec) bool { return g.pedFree(p.w, v) })
			if g.time >= p.nextSay {
				p.nextSay = g.time + 1.6
				p.dog.icon, p.dog.iconT = pevPick(r, dogBarks), 1.2
			}
		}
		if g.time >= p.nextDrp && pf.pos.X > 10 && pf.pos.X < g.lvl.W-10 {
			p.nextDrp = g.time + 0.9
			p.letters = append(p.letters, carteroLetter{from: Vec{pf.pos.X, pf.pos.Y - 14},
				to: Vec{pf.pos.X - p.dir*(10+r.Float64()*20), p.w.row + (r.Float64()-0.5)*p.w.room*0.6}, t0: g.time, fall: true})
		}
		if pedOut(g, pf) {
			p.phase, p.t0 = 6, g.time
		}
	case 3: // the dog is dead: he walks on, relieved
		if pedGo(pf, Vec{g.pedTo(p.dir), p.w.row}, 26, dt) || pedOut(g, pf) {
			p.phase = 4
		}
	case 4:
		return true
	case 5: // the postman died: the dog sniffs and trots off the way it came
		if p.dog == nil || p.dog.dead {
			return g.time-p.t0 > 3
		}
		if g.time-p.t0 > 1.5 && pedDogStep(p.dog, Vec{g.pedFrom(p.dir), p.w.row}, 40, dt, nil) || p.dog.pos.X < -30 || p.dog.pos.X > g.lvl.W+30 {
			return true
		}
	case 6: // he is gone: the dog runs out after him
		if p.dog == nil || p.dog.dead || pedDogStep(p.dog, Vec{g.pedTo(p.dir) + p.dir*20, p.w.row}, 60, dt, nil) ||
			p.dog.pos.X < -30 || p.dog.pos.X > g.lvl.W+30 {
			return true
		}
	}
	return false
}

func (p *carteroPlay) items(g *Game, dst *ebiten.Image, s *sscnRun, items []drawItem) []drawItem {
	plot := g.plotter(dst)
	for _, l := range p.letters {
		l := l
		u := (g.time - l.t0) / 0.7
		if !l.fall && u >= 1 { // it went through the letterbox
			continue
		}
		if l.fall && g.time-l.t0 > 7 { // the dropped ones lie a while
			continue
		}
		u = math.Min(1, u)
		pos := Vec{l.from.X + (l.to.X-l.from.X)*u, l.from.Y + (l.to.Y-l.from.Y)*u - math.Sin(u*math.Pi)*12}
		items = append(items, drawItem{math.Max(pos.Y, l.to.Y) - 0.3, func() {
			x, y := g.pevXY(pos)
			w, h := 5, 3
			if u < 1 && int(g.time*10)%2 == 0 {
				w, h = 3, 4 // fluttering
			}
			plot(x-w/2, y-h, w, h, color.RGBA{0xf8, 0xf4, 0xea, 255})
			plot(x-w/2, y-h, w, 1, color.RGBA{0xc8, 0x40, 0x38, 255})
		}})
	}
	if d := p.dog; d != nil && d.pos.X > -30 && d.pos.X < g.lvl.W+30 {
		items = append(items, drawItem{d.pos.Y, func() { g.pedDrawDog(dst, d) }})
	}
	pf := p.pf
	if !pf.dead && !pedOut(g, pf) {
		items = append(items, drawItem{pf.pos.Y, func() {
			anim := AnimIdle
			if p.phase == 1 {
				anim = AnimWave
			}
			g.sscnDrawPerson(dst, pf, anim, g.time*4, p.phase == 2)
			x, y := g.pevXY(pf.pos)
			bx := x - int(dirSign(pf.dir))*5 // the yellow bag on his hip
			plot(bx-2, y-12, 5, 5, color.RGBA{0xf0, 0xc0, 0x20, 255})
			plot(bx-2, y-12, 5, 1, color.RGBA{0xb8, 0x88, 0x10, 255})
		}})
	}
	return items
}

func (p *carteroPlay) pevStab(g *Game, pl *Player, maxD float64) bool {
	if p.phase == 4 {
		return false
	}
	if p.phase < 4 && g.pevStabPerf(pl, maxD, pedLblPost, p.pf) {
		return true
	}
	if p.dog != nil && g.pedDogStab(pl, maxD, p.r, p.dog) != nil {
		if p.phase == 2 && !p.pf.dead {
			p.phase = 3
			g.sscnSay(p.pf.pos, carteroSafe[0], 2.2)
		}
		return true
	}
	return false
}

func (p *carteroPlay) end(g *Game, s *sscnRun) { p.letters, p.dog = nil, nil }
