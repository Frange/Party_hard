package game

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Sea life of the two ships (CRUCERO NOCTURNO and BARCO PIRATA, twist_sway.go shipParty): jumping fish, dolphins, a
// seal's head, shark fins and, on the pirate ship only, a shark that breaches. It is only background (drawn every frame
// behind everybody by drawBackAnim, like the crests): not a guest, never counted, never seen by the police. Stateless:
// every 10 s slot has (maybe) one event, found from the slot number and the level (hash dice, so the same every time),
// kept in a one-entry cache. Over open water only (seaOpen), with splashes and soft colours.

const (
	slSlot = 10.0 // one slot (one event at most) every 10 s
	slFrom = 5.0  // nothing in the first 5 s
	slPct  = 50   // chance of an event in a slot, %
)

const (
	slFish = iota
	slDolphin
	slSeal
	slFin
	slShark
	slFlyFish // the cruise: a school of flying fish gliding low and far (v1.8.x)
	slWhale   // the cruise: a whale far from the ship, a spout and then its tail
)

type seaEvent struct {
	kind       int
	t0, dur    float64
	x0, y0     float64 // start (the waterline of the take-off); the seal's place
	x1, y1     float64 // end (the landing)
	arc        float64 // height of the leap
	n          int     // fish / fins
	k          int     // the slot
	seed       int
	ok         bool
	def        *LevelDef
	pirateOnly bool
}

var slCache seaEvent

// seaShape: the outline of the ship (the level that reaches the game may have lost its Shape func, so the cruise
// falls back to yachtShape).
func seaShape(def *LevelDef) func(x, y, g float64) bool {
	if def.Shape != nil {
		return def.Shape
	}
	if strings.HasPrefix(def.Title, "CRUCERO NOCTURNO") {
		return yachtShape
	}
	return nil
}

func shipSeaParty(def *LevelDef) bool {
	return def != nil && shipParty(def) && (pirateBay(def) || seaShape(def) != nil)
}

// seaOpen: is (x,y), grown by m, open water (not the ship, the dock, the island, the sky or the screen's border)?
func seaOpen(def *LevelDef, x, y, m float64) bool {
	if x < 20 || x > def.W-20 || y > def.H-20 {
		return false
	}
	if pirateBay(def) {
		return !pirateNotSea(x, y, m)
	}
	return y > 78 && !seaShape(def)(x, y, m)
}

func slPick(def *LevelDef, k int) seaEvent {
	e := seaEvent{k: k, def: def, t0: math.Inf(1)}
	if float64(k)*slSlot+slSlot < slFrom || phHash(k, 1)%100 >= slPct {
		return e
	}
	pir := pirateBay(def)
	// fish, dolphin, seal, fin, shark, flying fish, whale: the cruise sails the open sea (dolphins, flying fish and a
	// distant whale; a seal or a fin only now and then), the bay of the pirates has its seals, fins and the shark
	w := []int{18, 26, 8, 18, 0, 20, 10}
	if pir {
		w = []int{20, 20, 15, 20, 25, 0, 0}
	}
	r, kind := phHash(k, 2)%(w[0]+w[1]+w[2]+w[3]+w[4]+w[5]+w[6]), 0
	for r >= w[kind] {
		r -= w[kind]
		kind++
	}
	e.kind = kind
	e.t0 = float64(k)*slSlot + 0.5 + float64(phHash(k, 3)%20)*0.1
	e.seed = phHash(k, 4)
	span := 0.0
	switch kind {
	case slFish:
		e.dur, span, e.arc, e.n = 2.2, 44, 13, 2+phHash(k, 5)%3
	case slDolphin:
		e.dur, span, e.arc, e.n = 2.8, 72, 26, 1+phHash(k, 5)%2
	case slSeal:
		e.dur = 5.5
	case slFin:
		e.dur, span, e.n = 7, 150, 1+phHash(k, 5)%2
	case slShark:
		e.dur, span, e.arc = 2.6, 84, 30
	case slFlyFish:
		e.dur, span, e.arc, e.n = 2.4, 110, 9, 3+phHash(k, 5)%4
	case slWhale:
		e.dur = 7
	}
	for try := 0; try < 70; try++ {
		x := 40 + float64(phHash(k, 10+try)%1000)/1000*(def.W-80)
		y := 100 + float64(phHash(k, 90+try)%1000)/1000*(def.H-150)
		dx := span
		if phHash(k, 6)%2 == 0 {
			dx = -dx
		}
		good := true
		for u := 0.0; u <= 1.0 && good; u += 0.125 {
			px, py := x+dx*u, y
			good = seaOpen(def, px, py, 14) && seaOpen(def, px, py-e.arc*math.Sin(math.Pi*u), 14)
			if kind == slFin { // a fin wanders: also check the sides it may sway to
				good = good && seaOpen(def, px, py+6, 14)
			}
		}
		if kind == slSeal && !(seaOpen(def, x, y, 20) && seaOpen(def, x, y-14, 20)) {
			good = false
		}
		if kind == slWhale { // a whale is long: its back, its spout and its tail must all be over open water
			for _, d := range []float64{-24, -12, 0, 12, 24} {
				good = good && seaOpen(def, x+d, y, 14) && seaOpen(def, x+d, y-20, 14)
			}
		}
		if good {
			e.x0, e.y0, e.x1, e.y1, e.ok = x, y, x+dx, y, true
			return e
		}
	}
	return e
}

// slEvent: the event of slot k (cached).
func slEvent(def *LevelDef, k int) seaEvent {
	if slCache.def != def || slCache.k != k || (!slCache.ok && slCache.t0 == 0) {
		slCache = slPick(def, k)
	}
	return slCache
}

var (
	slBack   = rgba(0x56708c, 235)
	slBackD  = rgba(0x3e566f, 235)
	slBelly  = rgba(0xc2d2de, 225)
	slFishB  = rgba(0x88a4bc, 235)
	slFishW  = rgba(0xcddbe6, 225)
	slShkB   = rgba(0x4a5662, 240)
	slShkW   = rgba(0xb8c4cc, 230)
	slSealB  = rgba(0x6a5f58, 245)
	slSealL  = rgba(0x9a8c80, 245)
	slInk    = rgba(0x141c28, 255)
	slFinCol = rgba(0x2a3440, 240)
)

// slSplash: ripples and little droplets of a splash that happened age seconds ago at x, y.
func slSplash(dst *ebiten.Image, x, y, age float64, seed int, ox, oy float64) {
	if age < 0 || age > 1.3 {
		return
	}
	r := 3 + age*10
	a := 110 * (1 - age/1.3)
	bgRect(dst, math.Round(x-r)+ox, math.Round(y)+oy, math.Round(2*r), 1, bgWhite(a))
	bgRect(dst, math.Round(x-r*0.6)+ox, math.Round(y)+1+oy, math.Round(1.2*r), 1, bgWhite(a*0.55))
	if age < 0.6 {
		for i := 0; i < 6; i++ {
			vx := (float64((seed+i*37)%100)/100 - 0.5) * 22
			vy := -26 - float64((seed/7+i*53)%100)/100*16
			dx, dy := vx*age, vy*age+60*age*age
			bgRect(dst, math.Round(x+dx)+ox, math.Round(y+dy)+oy, 1, 1, bgWhite(190*(1-age/0.6)))
		}
	}
}

func (g *Game) drawSeaLife(dst *ebiten.Image) {
	def := g.lvl.Def
	if !shipSeaParty(def) {
		return
	}
	t := g.time
	ox, oy := g.camI.X, g.camI.Y
	n0 := bgCount
	for k := int(t/slSlot) - 1; k <= int(t/slSlot); k++ {
		if k < 0 {
			continue
		}
		e := slEvent(def, k)
		if !e.ok || t < e.t0 || t > e.t0+e.dur {
			continue
		}
		a := t - e.t0
		switch e.kind {
		case slFish:
			slDrawFish(dst, e, a, ox, oy)
		case slDolphin:
			slDrawDolphin(dst, e, a, ox, oy)
		case slSeal:
			slDrawSeal(dst, e, a, ox, oy)
		case slFin:
			slDrawFin(dst, e, a, ox, oy)
		case slShark:
			slDrawShark(dst, e, a, ox, oy)
		case slFlyFish:
			slDrawFlyFish(dst, e, a, ox, oy)
		case slWhale:
			slDrawWhale(dst, e, a, ox, oy)
		}
	}
	bgCount = n0
}

func slDir(e seaEvent) float64 {
	if e.x1 < e.x0 {
		return -1
	}
	return 1
}

// slArc: the point of a leap at u (0..1) for the body offset by d (in u).
func slArc(e seaEvent, u float64) (x, y float64) {
	return e.x0 + (e.x1-e.x0)*u, e.y0 - e.arc*math.Sin(math.Pi*u)
}

// slBody paints a chain of segments (head first) along a leap: segment i (w x h) sits at u-i*gap, back dark on top,
// belly light on the bottom row. Segments are skipped while still under water (u out of 0..1).
func slBody(dst *ebiten.Image, e seaEvent, u, gap float64, segs [][2]float64, back, belly color.RGBA, ox, oy float64) {
	for i, s := range segs {
		ui := u - float64(i)*gap
		if ui < 0 || ui > 1 {
			continue
		}
		x, y := slArc(e, ui)
		w, h := s[0], s[1]
		bx := math.Round(x - w/2)
		by := math.Round(y - h/2)
		bgRect(dst, bx+ox, by+oy, w, h, back)
		bgRect(dst, bx+ox, by+h-1+oy, w, 1, belly)
	}
}

// slLeap: the arc of a leap with splashes at both ends; u runs 0..1 over dur seconds, then the ripples die out.
func slLeap(dst *ebiten.Image, e seaEvent, a, start, dur float64, ox, oy float64, f func(u float64)) {
	if a < start {
		return
	}
	slSplash(dst, e.x0, e.y0, a-start-0.02, e.seed, ox, oy)
	u := (a - start) / dur
	if u <= 1 {
		f(u)
	}
	slSplash(dst, e.x1, e.y1, a-start-dur, e.seed+5, ox, oy)
}

func slDrawFish(dst *ebiten.Image, e seaEvent, a, ox, oy float64) {
	dir := slDir(e)
	for f := 0; f < e.n; f++ {
		fe := e
		fe.x0 += float64(f)*7*dir + float64(phHash(e.k, 20+f)%9) - 4
		fe.x1 = fe.x0 + (e.x1-e.x0)*0.8
		fe.y0 += float64(f%2)*5 - 3
		fe.y1 = fe.y0
		fe.arc = e.arc * (0.7 + 0.1*float64(f%4))
		fe.seed = e.seed + f*11
		slLeap(dst, fe, a, float64(f)*0.22, 1.1, ox, oy, func(u float64) {
			// a fish tilts: head, body, tail (3 px long, tapering)
			segs := [][2]float64{{2, 2}, {3, 2}, {2, 2}}
			slBody(dst, fe, u, 0.05, segs, slFishB, slFishW, ox, oy)
			if u > 0.1 {
				x, y := slArc(fe, u-0.17)
				bgRect(dst, math.Round(x-dir*1.5)+ox, math.Round(y)-1+oy, 1, 3, slFishB)
			}
		})
	}
}

func slDrawDolphin(dst *ebiten.Image, e seaEvent, a, ox, oy float64) {
	dir := slDir(e)
	for f := 0; f < e.n; f++ {
		fe := e
		off := float64(f) * 16
		fe.x0 += off * dir
		fe.x1 += off * dir
		fe.y0 += float64(f) * 7
		fe.y1 = fe.y0
		fe.arc = e.arc - float64(f)*5
		fe.seed += f * 13
		slLeap(dst, fe, a, float64(f)*0.4, 1.9, ox, oy, func(u float64) {
			segs := [][2]float64{{3, 2}, {4, 4}, {5, 5}, {5, 5}, {4, 4}, {3, 3}, {2, 2}}
			slBody(dst, fe, u, 0.034, segs, slBack, slBelly, ox, oy)
			if x, y := slArc(fe, u-3*0.034); u-3*0.034 >= 0 && u-3*0.034 <= 1 { // dorsal fin
				bgRect(dst, math.Round(x-dir)+ox, math.Round(y)-4+oy, 2, 2, slBackD)
			}
			if x, y := slArc(fe, u-7*0.034); u-7*0.034 >= 0 && u-7*0.034 <= 1 { // tail fluke
				bgRect(dst, math.Round(x-dir*2)+ox, math.Round(y)-2+oy, 2, 5, slBackD)
			}
			if u > 0.04 { // the eye
				x, y := slArc(fe, u-0.034)
				bgRect(dst, math.Round(x+dir)+ox, math.Round(y)-1+oy, 1, 1, slInk)
			}
		})
	}
}

func slDrawShark(dst *ebiten.Image, e seaEvent, a, ox, oy float64) {
	dir := slDir(e)
	slLeap(dst, e, a, 0, 2.0, ox, oy, func(u float64) {
		segs := [][2]float64{{4, 3}, {6, 6}, {8, 8}, {8, 8}, {7, 7}, {5, 5}, {4, 4}}
		slBody(dst, e, u, 0.045, segs, slShkB, slShkW, ox, oy)
		if x, y := slArc(e, u-3*0.045); u-3*0.045 >= 0 && u-3*0.045 <= 1 { // dorsal fin
			bgRect(dst, math.Round(x-dir*2)+ox, math.Round(y)-7+oy, 3, 3, slShkB)
		}
		if x, y := slArc(e, u-7*0.045); u-7*0.045 >= 0 && u-7*0.045 <= 1 { // tail
			bgRect(dst, math.Round(x-dir*3)+ox, math.Round(y)-4+oy, 2, 8, slShkB)
		}
		if x, y := slArc(e, u-0.045); u-0.045 >= 0 && u-0.045 <= 1 { // eye and gill
			bgRect(dst, math.Round(x+dir*2)+ox, math.Round(y)-2+oy, 1, 1, slInk)
			bgRect(dst, math.Round(x-dir)+ox, math.Round(y)+oy, 1, 2, slInk)
		}
	})
}

// slDrawSeal: a seal's head comes up, looks about (a little bob, whiskers, a flipper wave) and sinks again.
func slDrawSeal(dst *ebiten.Image, e seaEvent, a, ox, oy float64) {
	x, y := math.Round(e.x0), math.Round(e.y0)
	const rise = 0.7
	slSplash(dst, x, y, a-0.05, e.seed, ox, oy)
	var h float64 // how much of the head is out of the water
	switch {
	case a < rise:
		h = 7 * a / rise
	case a > e.dur-1.3-rise:
		h = 7 * (e.dur - 1.3 - a) / rise
	default:
		h = 7 + math.Round(math.Sin(a*2.4))
	}
	h = math.Round(h)
	if h <= 0 {
		if a > e.dur-1.3 {
			slSplash(dst, x, y, a-(e.dur-1.3-rise), e.seed+3, ox, oy)
		}
		return
	}
	dir := slDir(e)
	row := func(dy, dx, w float64, c color.RGBA) { // dy rows above the waterline (1 = just above)
		if dy > h {
			return
		}
		bgRect(dst, x+dx+ox, y-dy+oy, w, 1, c)
	}
	// round head 8 wide, 7 tall (from the water up): neck, face, crown
	row(1, -5, 10, slSealB)
	row(2, -5, 10, slSealB)
	row(3, -4, 8, slSealB)
	row(4, -4, 8, slSealB)
	row(5, -3, 6, slSealB)
	row(6, -2, 4, slSealB)
	row(7, -2, 4, slSealB)
	// lighter muzzle on the side it faces, then nose and eyes
	mx := 0.0 // left edge of the muzzle
	if dir < 0 {
		mx = -5
	}
	row(3, mx, 5, slSealL)
	row(4, mx+0.5*(1+dir), 4.5, slSealL)
	if h >= 5 {
		row(5, 0.5*dir-0.5+dir*1.5-0.5, 1, slInk) // eye near the face side
		row(5, -dir*1.5-0.5, 1, slInk)            // the other eye
		row(3, mx+(1+dir)*2, 1, slInk)            // nose at the tip
		row(2, mx, 5, slSealL)                    // whisker line
	}
	if h >= 6 && math.Mod(a, 3) < 1.5 { // a flipper waves
		fx := 6.0
		if dir < 0 {
			fx = -8
		}
		fy := 2 + math.Round(math.Sin(a*8))
		bgRect(dst, x+fx+ox, y-fy-2+oy, 2, 3, slSealB)
	}
	bgRect(dst, x-6+ox, y+oy, 12, 1, bgWhite(70)) // a ring where it meets the water
}

// slDrawFin: the dark fin of a shark (a pair now and then) cutting across, with its wake; it sways a little.
func slDrawFin(dst *ebiten.Image, e seaEvent, a, ox, oy float64) {
	u := a / e.dur
	rise := math.Min(1, math.Min(u*6, (1-u)*6)) // it surfaces and sinks again without a jump
	if rise <= 0 {
		return
	}
	dir := slDir(e)
	for f := 0; f < e.n; f++ {
		x := e.x0 + (e.x1-e.x0)*u - dir*float64(f)*34
		y := e.y0 + float64(f)*11 + math.Round(2*math.Sin(a*1.3+float64(f)*2))
		if !seaOpen(e.def, x, y, 20) || !seaOpen(e.def, x-dir*14, y, 20) {
			continue
		}
		x = math.Round(x)
		hgt := math.Round(7 * rise)
		for i := 0.0; i < hgt; i++ { // a triangle leaning back
			w := hgt - i
			bgRect(dst, x-dir*math.Floor(i*0.5)-boolSide(dir, w)+ox, y-i+oy, w, 1, slFinCol)
		}
		if hgt >= 4 {
			bgRect(dst, x+ox, y-hgt+oy, 1, 2, rgba(0x5a6878, 240))
		}
		for i := 0; i < 4; i++ { // the wake
			bgRect(dst, x-dir*float64(6+i*4)-1+ox, y+1+float64(i%2)+oy, 3, 1, bgWhite(100-float64(i)*22))
		}
		bgRect(dst, x-4+ox, y+1+oy, 9, 1, bgWhite(130))
	}
}

// slDrawFlyFish: a school of flying fish skims the water: long, low glides on wings that flutter, one tiny splash each
// time they touch the water again.
func slDrawFlyFish(dst *ebiten.Image, e seaEvent, a, ox, oy float64) {
	dir := slDir(e)
	for f := 0; f < e.n; f++ {
		fe := e
		fe.x0 += float64(f)*9*dir + float64(phHash(e.k, 30+f)%7) - 3
		fe.x1 = fe.x0 + (e.x1-e.x0)*(0.7+0.06*float64(f%4))
		fe.y0 += float64(f%3)*4 - 4
		fe.y1 = fe.y0
		fe.arc = e.arc * (0.6 + 0.12*float64(f%4))
		fe.seed = e.seed + f*17
		slLeap(dst, fe, a, float64(f)*0.17, 1.5, ox, oy, func(u float64) {
			x, y := slArc(fe, u)
			bx, by := math.Round(x), math.Round(y)
			bgRect(dst, bx-2+ox, by+oy, 4, 1, slFishB)       // the body
			bgRect(dst, bx-2+ox, by+1+oy, 4, 1, slFishW)     // the belly
			bgRect(dst, bx-dir*3+ox, by-1+oy, 1, 3, slFishB) // the tail
			wing := 3.0                                      // the wings flutter between up and flat
			if math.Mod(a*14+float64(f), 2) < 1 {
				wing = 1
			}
			bgRect(dst, bx-1+ox, by-wing+oy, 3, 1, slFishW)
		})
	}
}

// slDrawWhale: far from the ship a whale's grey back comes up, it blows a spout (three soft puffs that rise and fade),
// and sinks lifting its tail; ripples where it was.
func slDrawWhale(dst *ebiten.Image, e seaEvent, a, ox, oy float64) {
	x, y := math.Round(e.x0), math.Round(e.y0)
	dir := slDir(e)
	if e.k%2 == 0 {
		dir = -dir
	}
	const up = 0.9
	var h float64 // how much of the back is out of the water (0..5)
	switch {
	case a < up:
		h = 5 * a / up
	case a < e.dur-2.2:
		h = 5
	case a < e.dur-1.0:
		h = 5 * (e.dur - 1.0 - a) / 1.2
	}
	h = math.Round(h)
	slSplash(dst, x, y, a-0.1, e.seed, ox, oy)
	if h > 0 {
		for i := 0.0; i < h; i++ { // the back: wide at the waterline, rounded on top
			w := 26 - i*i*0.9 - i*2
			bgRect(dst, x-math.Round(w/2)+ox, y-i+oy, math.Round(w), 1, slShkB)
		}
		bgRect(dst, x-8+ox, y-h+oy, 14, 1, slBack) // a lighter sheen on the top
		bgRect(dst, x+dir*(-9)+ox, y-h+oy-1, 2, 1, slShkB)
		if h >= 4 { // the small hump of the fin behind the blowhole
			bgRect(dst, x-dir*9-1+ox, y-h-1+oy, 3, 2, slShkB)
		}
	}
	if a > up+0.3 && a < up+2.3 { // the spout: three puffs rising from the blowhole
		for i := 0; i < 3; i++ {
			age := a - up - 0.3 - float64(i)*0.35
			if age < 0 || age > 1.2 {
				continue
			}
			sx := x + dir*5
			sy := y - 5 - age*14
			wd := 2 + math.Round(age*4)
			bgRect(dst, math.Round(sx-wd/2)+ox, math.Round(sy)+oy, wd, 2, bgWhite(200*(1-age/1.2)))
		}
	}
	if a > e.dur-2.4 && a < e.dur-0.6 { // the tail goes up as it dives
		u := (a - (e.dur - 2.4)) / 1.8
		lift := math.Round(8 * math.Sin(math.Pi*u))
		tx := x - dir*14
		bgRect(dst, tx-1+ox, y-lift+oy, 3, math.Max(lift, 1), slShkB)
		bgRect(dst, tx-5+ox, y-lift+oy, 4, 2, slShkB)
		bgRect(dst, tx+2+ox, y-lift+oy, 4, 2, slShkB)
	}
}
