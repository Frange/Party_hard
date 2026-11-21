package game

import (
	"flag"
	"image/color"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// v1.9.1: the black van and the black sports car (owner's request), with their five famous guests.
//
//   - BLACK VAN ("blackvan"): a black van with a diagonal red stripe, red wheels, spotlights on the roof and a spoiler.
//     It is a rare vehicle of the street: in ~1 of 6 parties with a street it drives by once (ambient traffic, own dice),
//     and in ~1 of 6 it is the "late arrival" instead of the limousine: it parks at the door and the four members of the
//     team get out (one famous guest each; the ones already in the party do not repeat).
//   - BLACK CAR ("nightcar"): a low black sports car with a red light that sweeps from side to side on the nose. NOT a
//     guest: in ~1 of 8 parties with a street it is the late arrival instead of the limousine, it stops at the door,
//     Michael Night gets out and the car drives away (state 2, the way it came: to the right).
//   - The five characters are ordinary famous guests of the special pool (album cards, 3 kills win each one, one per
//     party). Names with one letter changed (owner's policy 2026-11-11); slugs without any original name.
// Arrivals share the limousine's rules (arrivals.go): at most 3 per party, guestRoom() (65-70 cap), no stealth, no
// editor, no secret parties (noRandomExtras). Own dice (ateamRng); the party's g.rng only moves when a vehicle arrives.
// Nothing new is saved: the state is per party (Game.ate), Progress is untouched. No new sound (ring / alert).
// ---------------------------------------------------------------------------

const (
	vkNightCar = 10 // Vehicle.kind of the black sports car
	vkBlackVan = 11 // Vehicle.kind of the black van

	ateamCarProp = "nightcar"
	ateamVanProp = "blackvan"

	ateamNight = "michael_night"

	ateamCarChance  = 1.0 / 8 // parties with a street where the car brings Michael Night
	ateamVanChance  = 1.0 / 6 // parties with a street where the van brings the team
	ateamPassChance = 1.0 / 6 // parties with a street where the van just drives by
	ateamHold       = 2.4     // seconds a vehicle waits at the door once the passengers are out
)

// ateamTeam: the four members of the team, in album order (slugs: no original names).
var ateamTeam = []string{"equipo_coronel", "equipo_galan", "equipo_mohicano", "equipo_piloto"}

// ateamAll: the five new famous characters.
var ateamAll = append([]string{ateamNight}, ateamTeam...)

// ateamNames: visible names, one letter changed, proper names (the same in Spanish and English).
var ateamNames = map[string]string{
	ateamNight:        "Michael Night",
	"equipo_coronel":  "Hannibal Smoth",
	"equipo_galan":    "Facemon",
	"equipo_mohicano": "B.A. Barakus",
	"equipo_piloto":   "Murdack",
}

var ateamRng = rand.New(rand.NewSource(time.Now().UnixNano()))

// -ateam car|van|pass: forces that event in every party with a street (debug; the DEBUG rows set the same switches).
var ateamFlag = flag.String("ateam", "", "force the black car (car), the black van team (van) or the van driving by (pass) in every street party (debug)")

// ateamForce: DEBUG switches (rows of FIESTAS).
var ateamForce struct{ car, van, pass bool }

func ateamForced(kind string) bool {
	switch kind {
	case "car":
		return ateamForce.car || *ateamFlag == "car"
	case "van":
		return ateamForce.van || *ateamFlag == "van"
	}
	return ateamForce.pass || *ateamFlag == "pass"
}

// ateamState: what one party has rolled (rebuilt when the level changes).
type ateamState struct {
	lvl               *Level
	car, van, pass    bool
	carDone, vanDone  bool
	passDone          bool
	passT             float64 // game time from which the van may drive by
	carsOut, teamsOut int     // how many came (tests)
}

// ateamOK: may this party have them at all (a street, a normal party)?
func (g *Game) ateamOK() bool {
	if g.lvl == nil || g.lvl.Def == nil || g.noRandomExtras() || g.stealth || g.fromEditor || g.testVictim != nil {
		return false
	}
	def := g.lvl.Def
	return def.Title != "" && def.Transit == "" && def.Police == "car"
}

// ateamSync rolls the three events of the party once (own dice, always the same number of rolls).
func (g *Game) ateamSync() *ateamState {
	s := &g.ate
	if s.lvl == g.lvl {
		return s
	}
	*s = ateamState{lvl: g.lvl}
	r1, r2, r3, r4 := ateamRng.Float64(), ateamRng.Float64(), ateamRng.Float64(), ateamRng.Float64()
	if !g.ateamOK() {
		return s
	}
	s.car = r1 < ateamCarChance || ateamForced("car")
	s.van = r2 < ateamVanChance || ateamForced("van")
	s.pass = r3 < ateamPassChance || ateamForced("pass")
	s.passT = 25 + r4*120
	if ateamForced("pass") {
		s.passT = 2
	}
	return s
}

// ateamMissing: the members of the team that are not in the party yet.
func (g *Game) ateamMissing() []string {
	var out []string
	for _, s := range ateamTeam {
		if !g.guestNamed(s) {
			out = append(out, s)
		}
	}
	return out
}

// ateamArrival: the vehicle of the next late arrival when this party rolled the car or the van; nil = the usual
// limousine. It is called by updateArrivals only when the arrival happens, so the 3-arrival rule and the guest cap apply.
func (g *Game) ateamArrival() *Vehicle {
	s := g.ateamSync()
	if !g.ateamOK() {
		return nil
	}
	kind := 0
	switch {
	case s.car && !s.carDone && !g.guestNamed(ateamNight):
		kind, s.carDone = vkNightCar, true
	case s.van && !s.vanDone && len(g.ateamMissing()) > 0:
		kind, s.vanDone = vkBlackVan, true
	default:
		return nil
	}
	def := g.lvl.Def
	cnt := 0
	for _, o := range g.veh {
		if o.state != 2 {
			cnt++
		}
	}
	v := &Vehicle{kind: kind, x: def.CarFrom.X + 60, y: def.CarFrom.Y, tx: def.CarTo.X - 40 - float64(cnt)*110, ty: def.CarFrom.Y}
	if kind == vkNightCar {
		g.say("Un coche negro se para en la puerta")
	} else {
		g.say("Una furgoneta negra llega a la fiesta")
	}
	g.snd.Play("ring")
	return v
}

// ateamVehicle: the stop of the black car / van (state 1): the passengers step out once, the vehicle waits a moment
// and leaves. It reports whether v was one of them (updateVehicles then skips the rest of the stop).
func (g *Game) ateamVehicle(v *Vehicle, dt float64) bool {
	if v.kind != vkNightCar && v.kind != vkBlackVan {
		return false
	}
	if !v.spawned {
		v.spawned = true
		g.ateamUnload(v)
		v.hold = ateamHold
	}
	if v.hold -= dt; v.hold <= 0 {
		v.state = 2
	}
	return true
}

func (g *Game) ateamUnload(v *Vehicle) {
	s := g.ateamSync()
	switch v.kind {
	case vkNightCar:
		if g.ateamExit(ateamNight, Vec{v.x - 6, v.y - 24}) != nil {
			s.carsOut++
			g.say("Michael Night baja del coche negro")
		}
	case vkBlackVan:
		n := 0
		for k, slug := range g.ateamMissing() {
			if g.ateamExit(slug, Vec{v.x - 24 + float64(k)*14, v.y - 24 + float64(k%2)*8}) != nil {
				n++
			}
		}
		s.teamsOut += n
		if n > 0 {
			g.say("Baja el equipo de la furgoneta: +" + itoa(n))
		}
	}
	g.snd.Play("alert")
}

// ateamExit: a famous guest steps out of the vehicle and walks into the party (never over the cap, never twice).
func (g *Game) ateamExit(slug string, pos Vec) *Guest {
	f := presetByName(slug)
	if f == nil || g.guestRoom() < 1 || g.guestNamed(slug) {
		return nil
	}
	spec := f(g.rng)
	gu := &Guest{pos: g.lvl.NearestFree(pos), dir: DirDown, cs: newCharSet(&spec), name: nameFromSpec(&spec), style: g.rng.Intn(4), off: g.rng.Float64() * 6, state: gIdle, timer: 0.5, role: g.rng.Intn(2), keep: true}
	g.guests = append(g.guests, gu)
	g.total++
	gu.path = g.lvl.PathG(gu.pos, g.lvl.RandomRoam(g.rng))
	gu.state, gu.next, gu.dur, gu.hurry = gGoto, gIdle, 2, true
	return gu
}

// ateamRare: the vehicles that never join the ordinary traffic list (they have their own dice).
func ateamRare(name string) bool { return name == ateamVanProp }

// ateamPassPick: the ordinary traffic spawns a car: now and then (once per party that rolled it) it is the black van.
func (g *Game) ateamPassPick(a *Ambient) {
	s := g.ateamSync()
	if !s.pass || s.passDone || g.time < s.passT || a.kind == ambTank || !g.ateamOK() || raceTrack(g.lvl.Def) {
		return
	}
	s.passDone = true
	a.kind, a.name = ambObj, ateamVanProp
}

// ---- the sprites ---------------------------------------------------------------------------------------------

var (
	atBlack  = c(0x2e2e38)
	atBlackH = c(0x585866)
	atRed    = c(0xd8282e)
	atRedH   = c(0xff6a60)
	atLamp   = c(0xf4efc4)
)

// vaBlackVanSide: the black van, nose on the RIGHT: red stripe slanting from the roof down to the door and then
// running along the flank, red wheels, four spotlights on the roof, a spoiler over the rear doors, a bull bar.
func vaBlackVanSide(b *pixBuf) {
	vaBuild(b, 80, func(t *pixBuf) {
		vaVanShape(t, 80, atBlack, vaGlassC, atRed)
		front := 77
		// the stripe: a slant over the rear half, then along the side to the nose
		for i := 0; i < 24; i++ {
			x, y := 6+i, 11+i/2
			t.rect(x, y, 3, 2, atRed)
		}
		t.rect(30, 22, front-32, 2, atRed)
		t.rect(30, 22, front-32, 1, atRedH)
		t.rect(front-4, 11, 4, 1, atBlackH) // hood line
		// roof spotlights and the spoiler
		for _, x := range []int{46, 52, 58, 64} {
			t.rect(x, 4, 4, 3, atBlackH)
			t.rect(x, 3, 4, 1, atLamp)
		}
		t.rect(2, 5, 14, 2, atRed)
		t.rect(2, 4, 14, 1, atRedH)
		t.rect(4, 7, 2, 2, atBlackH)
		// bull bar on the nose
		t.rect(front-2, 14, 3, 11, atBlackH)
		t.rect(front-2, 18, 3, 1, atBlack)
		t.rect(front-2, 22, 3, 1, atBlack)
	}, nil)
}

// nightScannerBox: the window of the red scanner on the nose of the black car, in design pixels (nose on the LEFT).
const nightScanX, nightScanY, nightScanW = 3, 20, 8

// vaNightCarSide: the black sports car, nose on the LEFT (wheels at 14 and 51): low wedge, tinted canopy, silver trim,
// a dark housing on the nose that holds the scanner (the red bar that sweeps is painted over it every frame).
func vaNightCarSide(b *pixBuf) {
	vaBuild(b, 66, func(t *pixBuf) {
		// canopy
		for y := 11; y <= 18; y++ {
			fx := 16 + (18-y)*10/8
			rx := 50 - (18-y)*5/8
			vaRow(t, y, fx, rx, atBlack)
		}
		vaRow(t, 11, 24, 44, atBlackH)
		for y := 13; y <= 17; y++ {
			fx := 16 + (18-y)*10/8
			vaRow(t, y, fx+2, 31, c(0x5a7aa6))
			vaRow(t, y, 34, 50-(18-y)*5/8-2, c(0x4a6690))
		}
		for k := 0; k < 3; k++ {
			t.set(24+k, 16-k*2, vaShineC)
		}
		// the body: a long low hood, a short tail with a spoiler
		vaRow(t, 18, 6, 61, atBlackH)
		for y := 19; y <= 22; y++ {
			vaRow(t, y, 2, 63, atBlack)
		}
		vaRow(t, 23, 2, 63, shade(atBlack, 0.8))
		vaRow(t, 24, 3, 62, c(0xb8bcc6)) // silver sill
		vaRow(t, 25, 3, 62, shade(atBlack, 0.8))
		vaRow(t, 26, 4, 61, vaSkirtC)
		t.rect(58, 15, 7, 2, atBlackH) // spoiler
		t.rect(60, 17, 2, 2, atBlack)
		t.rect(nightScanX, nightScanY, nightScanW, 2, c(0x9a1c20)) // the scanner housing, lit red
		t.rect(nightScanX, nightScanY+2, nightScanW, 1, vaSkirtC)
		t.rect(2, 23, 3, 1, vaHeadC)
		t.rect(61, 19, 2, 3, vaTailC)
		t.rect(34, 19, 1, 5, shade(atBlack, 0.5)) // door cut
		t.rect(30, 20, 3, 1, c(0xe0e4ea))
		for _, x := range []float64{14, 51} {
			vaArch(t, x, 29, 5.5)
			vaWheel(t, x, 29, 5.5, c(0xd6dae4))
		}
	}, nil)
}

func init() {
	propKinds[ateamVanProp] = &PropKind{W: 80, H: 38, FW: 76, FH: 12, NoSolid: true, Vars: 1, Ambient: 105, Category: "vehicle", Draw: func(b *pixBuf, v int) { vaBlackVanSide(b) }}
	propKinds[ateamCarProp] = &PropKind{W: 66, H: 36, FW: 62, FH: 12, NoSolid: true, Vars: 1, Category: "vehicle", Draw: func(b *pixBuf, v int) { vaNightCarSide(b) }}
	vehNoseLeft[ateamCarProp] = true
	vehViewDefs[ateamVanProp] = &vehViewDef{w: 32, h: 36, draw: func(b *pixBuf, v int, front bool) { // the van seen from the front / the back
		boxView(b, front, boxP{w: 32, top: 6, bodyBot: 31, glassTop: 10, glassBot: 19, body: atBlack, stripe: atRed})
		vaBuild(b, 0, func(t *pixBuf) {
			for _, x := range []int{8, 12, 16, 20} { // the roof spotlights
				t.rect(x, 3, 3, 2, atLamp)
			}
		}, nil)
	}}
}

// drawAteamVeh draws the arriving black car / van (nose left while it arrives, nose right once it leaves) and, for the
// car, the red scanner sweeping on its nose.
func (g *Game) drawAteamVeh(dst *ebiten.Image, v *Vehicle) {
	name := ateamCarProp
	if v.kind == vkBlackVan {
		name = ateamVanProp
	}
	if g.as == nil || len(g.as.props[name]) == 0 {
		return
	}
	pi := g.as.props[name][0]
	right := v.state == 2
	mirror := vehMirror(name, right)
	x, y := g.wx(v.x), g.wy(v.y)
	w := float64(pi.img.Bounds().Dx())
	op := &ebiten.DrawImageOptions{}
	if mirror {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(w, 0)
		op.GeoM.Translate(math.Round(x-(w-pi.ox)), math.Round(y-pi.oy))
	} else {
		op.GeoM.Translate(math.Round(x-pi.ox), math.Round(y-pi.oy))
	}
	dst.DrawImage(pi.img, op)
	if v.kind == vkNightCar {
		g.drawNightScanner(dst, pi, x, y, mirror, g.time)
	}
}

// nightScanPos: the lit segment of the scanner at time t: a column 0..nightScanW-2 that goes and comes back.
func nightScanPos(t float64) int {
	p := (math.Sin(t*5) + 1) / 2 * float64(nightScanW-2)
	return int(math.Round(p))
}

func (g *Game) drawNightScanner(dst *ebiten.Image, pi PropImg, x, y float64, mirror bool, t float64) {
	w := float64(pi.img.Bounds().Dx())
	sx := nightScanPos(t)
	px := func(col int, col8 color.RGBA, h float64) {
		ix := float64(nightScanX + 1 + col) // image column of the design pixel (the sprite has a 1 px border)
		iy := float64(nightScanY + 1)
		var scrX float64
		if mirror {
			scrX = math.Round(x-(w-pi.ox)) + (w - ix - 1)
		} else {
			scrX = math.Round(x-pi.ox) + ix
		}
		fillRect(dst, scrX, math.Round(y-pi.oy)+iy, 1, h, col8)
	}
	for i := 0; i < nightScanW; i++ {
		d := i - sx
		switch {
		case d == 0 || d == 1:
			px(i, color.RGBA{255, 64, 56, 255}, 2)
		case d == -1 || d == 2:
			px(i, color.RGBA{190, 30, 30, 255}, 2)
		}
	}
}

// ---- the five characters -------------------------------------------------------------------------------------

func presetNight(*rand.Rand) CharSpec { // black jacket, blue shirt, dark hair
	return def(ateamNight, skinc(0xe2b48c), hairc(0x1e1510, HairComb), hatc(HatNone, 0), glass(GlassNone), beardc(BeardNone),
		tops(TopSuit, 0x16161c, 0x3a6ac8), accentc(0x3a6ac8), pantsc(0x1c1c24), shoesc(0x101014), bodyc(BodyNormal), stat(0), carryc(HoldNone)).F(rand.New(rand.NewSource(1982)))
}

func presetEqCoronel(*rand.Rand) CharSpec { // grey hair, light suit, cigar (ateamHead)
	return def("equipo_coronel", skinc(0xe0b090), hairc(0xe4e4ea, HairComb), hatc(HatNone, 0), glass(GlassNone), beardc(BeardNone),
		tops(TopSuit, 0xcfc7a4, 0x7a8aa4), pantsc(0xb8b08c), shoesc(0x6a5030), bodyc(BodyNormal), stat(-1), carryc(HoldNone)).F(rand.New(rand.NewSource(1983)))
}

func presetEqGalan(*rand.Rand) CharSpec { // light blonde hair, light blue blazer
	return def("equipo_galan", skinc(0xeabf98), hairc(0xd8b868, HairSide), hatc(HatNone, 0), glass(GlassNone), beardc(BeardNone),
		tops(TopSuit, 0x8fb2dc, 0xf4f2ea), pantsc(0xd6c8a0), shoesc(0x7a5a38), bodyc(BodyNormal), stat(1), carryc(HoldNone)).F(rand.New(rand.NewSource(1984)))
}

func presetEqMohicano(*rand.Rand) CharSpec { // mohawk, beard, bare chest with gold chains (ateamTorso)
	return def("equipo_mohicano", skinc(0x6a4228), hairc(0x14100c, HairMohawk), hatc(HatNone, 0), glass(GlassNone), beardc(BeardFull),
		tops(TopBare, 0x6a4228, 0x6a4228), pantsc(0x3a5a98), shoesc(0x1c1c22), bodyc(BodyGiant), stat(-3), carryc(HoldNone)).F(rand.New(rand.NewSource(1985)))
}

func presetEqPiloto(*rand.Rand) CharSpec { // dark cap, brown jacket over a red check shirt
	return def("equipo_piloto", skinc(0xe6b894), hairc(0x5a3a22, HairShort), hatc(HatCap, 0x26262c), glass(GlassNone), beardc(BeardStubble),
		tops(TopSuit, 0x7a5a3c, 0xb04a3c), pantsc(0x4a4a56), shoesc(0x3a2a1a), bodyc(BodyNormal), stat(2), carryc(HoldNone)).F(rand.New(rand.NewSource(1986)))
}

var ateamGold = hx(0xf0c840)
var ateamGoldD = hx(0xb88a20)

// ateamTorso: the gold chains of the mohawk (front: two chains and a cross; side and back: the chain at the neck).
func ateamTorso(b *pixBuf, s *CharSpec, vw, x0, x1, y0, y1, mid int, p Pose) {
	if s == nil || s.Name != "equipo_mohicano" {
		return
	}
	b.cur = 2
	switch vw {
	case vFront:
		b.rect(mid-3, y0, 7, 1, ateamGold)
		b.rect(mid-2, y0+1, 5, 1, ateamGold)
		b.rect(mid-1, y0+2, 3, 1, ateamGoldD)
		b.rect(mid-3, y0+2, 1, 1, ateamGold) // the second, longer chain
		b.rect(mid+3, y0+2, 1, 1, ateamGold)
		b.rect(mid-2, y0+3, 5, 1, ateamGold)
		b.set(mid, y0+4, ateamGold) // the cross
		b.set(mid, y0+5, ateamGold)
		b.set(mid-1, y0+4, ateamGoldD)
		b.set(mid+1, y0+4, ateamGoldD)
	case vSide:
		b.rect(x1-2, y0, 2, 3, ateamGold)
		b.set(x1-1, y0+3, ateamGoldD)
	case vBack:
		b.rect(mid-3, y0, 7, 1, ateamGold)
	}
}

// ateamHead: the colonel's cigar, held in the corner of the mouth.
func ateamHead(b *pixBuf, s *CharSpec, vw int, p Pose, hxp, hyp, rx, ry float64, ey int) {
	if s == nil || s.Name != "equipo_coronel" {
		return
	}
	b.cur = 1
	ihx := int(math.Floor(hxp))
	rxi := int(math.Floor(rx))
	my := ey + 3
	switch vw {
	case vFront:
		b.rect(ihx+1, my, 3, 1, hx(0x7a4a24))
		b.set(ihx+4, my, hx(0xff8a2a))
		b.set(ihx+4, my-1, hx(0xc8c8d0))
	case vSide:
		b.rect(ihx+rxi, my, 3, 1, hx(0x7a4a24))
		b.set(ihx+rxi+3, my, hx(0xff8a2a))
		b.set(ihx+rxi+3, my-1, hx(0xc8c8d0))
	}
}

func init() {
	famousPresets = append(famousPresets, presetNight, presetEqCoronel, presetEqGalan, presetEqMohicano, presetEqPiloto)
	specialPool = append(specialPool, ateamAll...) // their cards in OBJETIVOS / PERSONAJES and their ordinary visits
	for slug, name := range ateamNames {
		displayNameOverrides[slug] = name
		properNameSlugs = append(properNameSlugs, slug)
	}
	if _, ok := gaitSlugs["equipo_coronel"]; !ok {
		gaitSlugs["equipo_coronel"] = "march"
	}
	add := func(es, en string) {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	descs := map[string][2]string{
		ateamNight:        {"Baja de un coche negro y todos miran su luz roja", "Steps out of a black car and everyone eyes its red light"},
		"equipo_coronel":  {"Siempre tiene un plan, y casi siempre sale", "Always has a plan, and it mostly works"},
		"equipo_galan":    {"Rubio, encantador y experto en conseguir de todo", "Blond, charming and a master at getting anything"},
		"equipo_mohicano": {"Cadenas de oro, cresta y cero ganas de volar", "Gold chains, a mohawk and no wish to fly"},
		"equipo_piloto":   {"Piloto de gorra que habla con su sombrero", "A cap-wearing pilot who talks to his cap"},
	}
	funny := map[string][2]string{
		ateamNight:        {"Su coche conduce solo y no pide propina.", "His car drives itself and asks for no tip."},
		"equipo_coronel":  {"Un plan, un puro y buen humor.", "A plan, a cigar and good humour."},
		"equipo_galan":    {"Si lo necesitas, él lo consigue (y sonríe).", "If you need it, he gets it (and smiles)."},
		"equipo_mohicano": {"Duro por fuera, gatito por dentro.", "Tough outside, a big softie inside."},
		"equipo_piloto":   {"Vuela lo que sea; el aterrizaje es otra historia.", "Flies anything; landing is another story."},
	}
	lines := map[string][][2]string{
		ateamNight: {
			{"¡Mi coche conduce mejor que yo!", "My car drives better than me!"},
			{"Una misión, un coche, un amigo.", "One mission, one car, one friend."},
			{"Aparco en la puerta, ¿vale?", "I'll park at the door, OK?"},
			{"¿Quién tiene un cargador?", "Anyone got a charger?"},
		},
		"equipo_coronel": {
			{"Cuando todo sale bien, me río.", "When everything works out, I laugh."},
			{"Pásame un puro, ¡y rápido!", "Pass me a cigar, and quick!"},
			{"Tengo un plan para la pista.", "I have a plan for the dance floor."},
		},
		"equipo_galan": {
			{"Déjamelo a mí, lo consigo.", "Leave it to me, I'll get it."},
			{"¿Una copa? Invito yo, creo.", "A drink? My treat, I think."},
			{"Soy encantador, ¿lo sabías?", "I'm charming, did you know?"},
		},
		"equipo_mohicano": {
			{"¡Yo prefiero ir en tren!", "I prefer to go by train!"},
			{"Más duro que el pan de ayer.", "Tougher than yesterday's bread."},
			{"Mis cadenas pesan, ¡pero brillan!", "My chains are heavy, but they shine!"},
		},
		"equipo_piloto": {
			{"¡Puedo pilotar la pista de baile!", "I can fly the dance floor!"},
			{"Mi gorra me dice cosas raras.", "My cap tells me odd things."},
			{"¡Aterrizo donde haga falta!", "I'll land wherever needed!"},
		},
	}
	for _, slug := range ateamAll {
		d := descs[slug]
		if _, ok := charDescs[slug]; !ok {
			charDescs[slug] = d
		}
		add(d[0], d[1])
		f := funny[slug]
		if _, ok := funnyDesc["skin:"+slug]; !ok {
			funnyDesc["skin:"+slug] = f[0]
		}
		add(f[0], f[1])
		if _, ok := catchphrases[slug]; !ok {
			for _, l := range lines[slug] {
				catchphrases[slug] = append(catchphrases[slug], l[0])
				add(l[0], l[1])
			}
		}
	}
	for es, en := range map[string]string{
		"Un coche negro se para en la puerta":    "A black car pulls up at the door",
		"Una furgoneta negra llega a la fiesta":  "A black van arrives at the party",
		"Michael Night baja del coche negro":     "Michael Night steps out of the black car",
		"Baja el equipo de la furgoneta: +":      "The van team steps out: +",
		"Coche negro: Michael Night llega en él": "Black car: Michael Night arrives in it",
		"Furgoneta negra: llega el equipo":       "Black van: the team arrives",
		"Furgoneta negra: pasa por la calle":     "Black van: drives down the street",
	} {
		add(es, en)
	}
}
