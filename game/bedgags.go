package game

import (
	"math"
	"os"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The random gags of the room (v1.9.1): small, quiet jokes, one at a time, one every 20-60 s, from the dice of the session
// (bedSeed: a pure schedule, no state but a cursor). They never overlap each other, never the balloon of the sleeper
// (the ones that use the bed zone wait for a slot in which he does not talk or dream) and their captions (<= 24 chars,
// readtime.go) sit inside the window. No sound, no crickets.
// ---------------------------------------------------------------------------

type bedGag struct {
	id    int
	name  string
	dur   float64
	text  string // the caption (Spanish; tr() translates), "" = none
	noisy bool   // it wakes the budgie
	bed1P bool   // uses the zone of the 1P alarm clock (waits for a quiet slot of the sleeper)
	tiers []int  // modes in which it can happen (nil = all)
}

const (
	gagUFO = iota
	gagBat
	gagPlane
	gagPan
	gagMeteor
	gagPizza
	gagGhost
	gagPicture
	gagPad
	gagLoading
	gagBudgie
	gagSock
	gagAlarm
	gagFirefly
	gagCount
)

var normalOnly = []int{tierNormal}

var bedGags = [gagCount]bedGag{
	gagUFO:     {gagUFO, "ovni", 7, "¿Un OVNI? Pues vale.", false, false, nil},
	gagBat:     {gagBat, "murcielago", 5, "", false, false, nil},
	gagPlane:   {gagPlane, "avion", 9, "", false, false, nil},
	gagPan:     {gagPan, "cacerola", 6, "¡CLANG, CLANG!", true, false, normalOnly},
	gagMeteor:  {gagMeteor, "meteorito", 4, "", false, false, nil},
	gagPizza:   {gagPizza, "pizza", 8, "¿Alguien pidió pizza?", false, false, nil},
	gagGhost:   {gagGhost, "fantasma", 6, "¡Buuu! ...perdón.", false, false, nil},
	gagPicture: {gagPicture, "cuadro torcido", 9, "¡Torcido! ...ya está.", false, false, nil},
	gagPad:     {gagPad, "mando", 6, "El mando va solo...", false, false, nil},
	gagLoading: {gagLoading, "pantalla de carga", 8, "", false, false, nil},
	gagBudgie:  {gagBudgie, "periquito imita", 5, "", false, false, nil},
	gagSock:    {gagSock, "calcetin", 7, "", false, false, nil},
	gagAlarm:   {gagAlarm, "despertador", 7, "¡RIIING!", true, true, nil},
	gagFirefly: {gagFirefly, "luciernaga", 8, "", false, false, nil},
}

// bedGagOK: can it happen in this mode / room?
func bedGagOK(id, tier int, two bool) bool {
	g := bedGags[id]
	if two && g.bed1P {
		return false
	}
	if g.tiers != nil {
		for _, t := range g.tiers {
			if t == tier {
				return true
			}
		}
		return false
	}
	return true
}

// the readtime of a caption (readtime.go: 0,9 s + 0,055 s a letter, at least 2,2 s)
func bedGagTextSeconds(g bedGag) float64 {
	if g.text == "" {
		return 0
	}
	return math.Max(2.2, 0.9+0.055*float64(len([]rune(g.text))))
}

// bedGagSlot is one planned gag
type bedGagSlot struct {
	id         int
	start, end float64
}

// bedGagPlan: the k-th gag: from the end of the one before it, 20-60 s later, never one of the same kind twice in a row.
func bedGagPlan(seed uint32, tier int, two bool, talkBlocked func(a, b float64) bool, k int, prev bedGagSlot) bedGagSlot {
	gap := 20 + float64(bedHash(seed, k, 41)%41)
	if k == 0 {
		gap = 12 + float64(bedHash(seed, 0, 40)%18)
	}
	start := prev.end + gap
	id := prev.id
	for try := 0; try < 40; try++ {
		c := int(bedHash(seed, k, 50+try) % gagCount)
		if c != prev.id && bedGagOK(c, tier, two) {
			id = c
			break
		}
	}
	d := bedGags[id].dur
	for try := 0; try < 60 && bedGags[id].bed1P && talkBlocked != nil && talkBlocked(start, start+d); try++ {
		start += sleepSlot
	}
	return bedGagSlot{id, start, start + d}
}

type bedGagCursor struct {
	seed  uint32
	tier  int
	two   bool
	loud  bool
	k     int
	cur   bedGagSlot
	valid bool
}

var gagCur bedGagCursor

// bedGagAt: the gag that is on at time t (id -1 = none) and how far it is (0..1).
// bedGagForce: PH_BEDGAG=n shows gag n all the time (a debug aid for the captures); -1 = the normal schedule.
var bedGagForce = func() int {
	if v, err := strconv.Atoi(os.Getenv("PH_BEDGAG")); err == nil && v >= 0 && v < gagCount {
		return v
	}
	return -1
}()

func (g *Game) bedGagAt(t float64) (id int, u float64) {
	if bedGagForce >= 0 {
		return bedGagForce, 0.5
	}
	ctx := g.sleepCtx1()
	tier := g.bedTier()
	c := &gagCur
	blocked := func(a, b float64) bool {
		for s := a - 0.5; s <= b+0.5; s += 0.25 {
			if _, k := sleeperTalkState(ctx, s); k == 2 || k == 4 {
				return true
			}
		}
		return false
	}
	if !c.valid || c.seed != bedSeed() || c.tier != tier || c.two != bedTwo || c.loud != ctx.loud || t < c.cur.start-200 {
		*c = bedGagCursor{seed: bedSeed(), tier: tier, two: bedTwo, loud: ctx.loud, valid: true}
		c.cur = bedGagPlan(c.seed, tier, bedTwo, blocked, 0, bedGagSlot{id: -1})
	}
	for n := 0; n < 400 && t >= c.cur.end; n++ {
		c.k++
		c.cur = bedGagPlan(c.seed, tier, bedTwo, blocked, c.k, c.cur)
	}
	if t >= c.cur.start && t < c.cur.end {
		return c.cur.id, (t - c.cur.start) / (c.cur.end - c.cur.start)
	}
	return -1, 0
}

// ---- the TV's screen, shared with the gag of the loading screen ----

type bedTVState struct{ loading float64 }

var tvGag bedTVState

func (s *bedTVState) screenOf(g *Game, tier int, t float64) func(dst *ebiten.Image, x, y, w, h float64) {
	if id, u := g.gagNow(); id == gagLoading {
		return func(dst *ebiten.Image, x, y, w, h float64) { tvLoading99(dst, x, y, w, h, t, u) }
	}
	return func(dst *ebiten.Image, x, y, w, h float64) {
		switch tier {
		case tierBronze: // a blue monitor that flickers
			c := mixc(rgb(0x1a3a8a), rgb(0x3a78ff), 0.5+0.5*math.Sin(t*7)*math.Sin(t*2.3))
			fillRect(dst, x, y, w, h, c)
			for i := 0.0; i < h; i += 5 {
				fillRect(dst, x+3, y+i+math.Mod(t*8, 5), w-6, 1, rgba(0xc8e0ff, 60))
			}
		case tierSilver: // a square bouncing about
			fillRect(dst, x, y, w, h, rgb(0x2a1a3a))
			bx := math.Abs(math.Mod(t*14, 2*(w-8))-(w-8)) + x
			by := math.Abs(math.Mod(t*9, 2*(h-6))-(h-6)) + y
			fillRect(dst, bx, by, 8, 6, rgb(0xe070c0))
		case tierGold: // stars
			fillRect(dst, x, y, w, h, rgb(0x3a2808))
			for i := 0; i < 7; i++ {
				sx := x + 3 + float64(bedHash(77, i, 1)%uint32(w-6))
				sy := y + 2 + float64(bedHash(77, i, 2)%uint32(h-4))
				if math.Sin(t*3+float64(i)) > -0.3 {
					fillRect(dst, sx, sy, 2, 2, rgb(0xffd040))
				}
			}
		default:
			tvNormalScreen(dst, x, y, w, h, t)
		}
	}
}

// the loading screen that gets stuck at 99 %: a bar and no letters (the number is made of bars)
func tvLoading99(dst *ebiten.Image, x, y, w, h, t, u float64) {
	fillRect(dst, x, y, w, h, rgb(0x101828))
	f := math.Min(0.99, u*1.6)
	fillRect(dst, x+4, y+h-9, w-8, 5, rgb(0x203a50))
	fillRect(dst, x+4, y+h-9, math.Floor((w-8)*f/2)*2, 5, rgb(0xe8c040))
	if u > 0.65 && int(t*3)%2 == 0 { // stuck: a blinking exclamation mark
		fillRect(dst, x+w/2-1, y+4, 3, 8, rgb(0xe83030))
		fillRect(dst, x+w/2-1, y+14, 3, 3, rgb(0xe83030))
	}
}

// the gag that is on right now (set by drawBedroom before the decor is painted)
var gagNowID, gagNowU = -1, 0.0

func (g *Game) gagNow() (int, float64) { return gagNowID, gagNowU }

// ---- the drawing of every gag ----

const (
	winX0, winY0, winX1, winY1 = 354.0, 36.0, 682.0, 198.0 // the glass
)

// drawGagWindow: the gags that happen in the sky behind the house (before the glass front, so the rain is over them)
func (g *Game) drawGagWindow(dst *ebiten.Image, id int, u, t float64, front bool) {
	if (id == gagGhost || id == gagFirefly || id == gagPizza || id == gagPan) != front {
		return // the ghost, the firefly, the pizza and the neighbour are in front of the house; the rest cross the sky behind it
	}
	switch id {
	case gagUFO:
		x := winX0 - 20 + (winX1-winX0+40)*u
		y := winY0 + 44 + 8*math.Sin(u*12)
		filledEllipse(dst, x, y, 16, 5, rgb(0x8a94a8))
		filledEllipse(dst, x, y-4, 8, 6, rgb(0xa8d8f0))
		for k := 0; k < 3; k++ {
			c := []uint32{0xf8e060, 0x58e0a0, 0xe060c0}[(k+int(t*6))%3]
			fillRect(dst, x-10+float64(k)*9, y+1, 3, 2, rgb(c))
		}
		if u > 0.4 && u < 0.6 { // it beams down for a second
			for k := 0.0; k < 40; k += 2 {
				fillRect(dst, x-k/4, y+6+k, 6+k/2, 2, rgba(0xc8ffd8, 40))
			}
		}
	case gagBat:
		x := winX0 - 10 + (winX1-winX0+20)*u
		y := winY0 + 60 + 14*math.Sin(u*14) - 10*math.Sin(u*3)
		up := int(t*12)%2 == 0
		fillRect(dst, x-1, y, 3, 3, rgb(0x14101c))
		if up {
			fillRect(dst, x-7, y-3, 6, 2, rgb(0x14101c))
			fillRect(dst, x+2, y-3, 6, 2, rgb(0x14101c))
		} else {
			fillRect(dst, x-7, y+1, 6, 2, rgb(0x14101c))
			fillRect(dst, x+2, y+1, 6, 2, rgb(0x14101c))
		}
	case gagPlane:
		x := winX1 + 20 - (winX1-winX0+40)*u
		y := winY0 + 36 + 6*u
		fillRect(dst, x-8, y, 16, 3, rgb(0xc8ccd8))
		fillRect(dst, x+4, y-4, 3, 4, rgb(0xc8ccd8))
		fillRect(dst, x-2, y+3, 5, 2, rgb(0xa8acb8))
		if int(t*2)%2 == 0 {
			fillRect(dst, x-9, y+1, 2, 2, rgb(0xff3030))
		} else {
			fillRect(dst, x+8, y+1, 2, 2, rgb(0x30ff60))
		}
	case gagMeteor:
		x := winX0 + 60 + 220*u
		y := winY0 + 8 + 50*u
		for k := 0.0; k < 26; k += 2 {
			fillRect(dst, x-k, y-k*0.5, 2, 2, rgba(0xf8f0d0, uint8(220-k*8)))
		}
		fillRect(dst, x, y, 3, 3, rgb(0xffffff))
	case gagPizza: // a drone brings a pizza box to the sill
		var x, y float64
		if u < 0.7 {
			x = winX1 + 20 - (winX1-winX0-120+20)*u/0.7
			y = winY0 + 60 + 30*u/0.7 + 3*math.Sin(t*6)
		} else {
			x = winX1 + 20 - (winX1 - winX0 - 120 + 20)
			y = winY0 + 90 - (u-0.7)/0.3*80
		}
		fillRect(dst, x-9, y-6, 18, 2, rgb(0x303038))
		fillRect(dst, x-10+math.Round(math.Sin(t*40))*2, y-8, 6, 1, rgb(0x90909c))
		fillRect(dst, x+4-math.Round(math.Sin(t*40))*2, y-8, 6, 1, rgb(0x90909c))
		fillRect(dst, x-8, y-2, 16, 12, rgb(0xe8d8b0))
		fillRect(dst, x-8, y-2, 16, 2, rgb(0xc8b888))
		fillRect(dst, x-3, y+3, 6, 4, rgb(0xd83a20))
	case gagGhost: // a pale ghost pressed to the glass
		a := math.Sin(math.Pi*u) * 200
		x, y := 540.0, winY0+80
		filledEllipse(dst, x, y, 20, 24, rgba(0xe8f0ff, uint8(a*0.6)))
		fillRect(dst, x-20, y, 40, 28, rgba(0xe8f0ff, uint8(a*0.6)))
		for k := 0.0; k < 40; k += 10 {
			fillRect(dst, x-20+k, y+28, 6, 6, rgba(0xe8f0ff, uint8(a*0.6)))
		}
		fillRect(dst, x-9, y-6, 5, 8, rgba(0x14142a, uint8(a)))
		fillRect(dst, x+4, y-6, 5, 8, rgba(0x14142a, uint8(a)))
		filledEllipse(dst, x, y+10, 5, 6, rgba(0x14142a, uint8(a)))
		fillRect(dst, x-26, y+12, 8, 3, rgba(0xf8fcff, uint8(a))) // a hand on the glass
	case gagFirefly:
		x := winX0 + 40 + (winX1-winX0-80)*u + 14*math.Sin(t*2.1)
		y := winY0 + 100 + 20*math.Sin(t*1.3+u*6)
		if math.Sin(t*5) > -0.2 {
			filledEllipse(dst, x, y, 8, 8, rgba(0xd8f860, 28))
			fillRect(dst, x-1, y-1, 3, 3, rgb(0xe8ff70))
		}
		fillRect(dst, x-3, y-2, 2, 1, rgba(0x8a9aa8, 140))
	case gagPan: // the neighbour across the street waves a pan in the first little window
		x, y := 388.0, 98.0
		fillRect(dst, x, y, 14, 10, rgb(0xe8c860))
		fillRect(dst, x+5, y+4, 4, 6, rgb(0x2a1e18))
		fillRect(dst, x+5, y+2, 4, 3, rgb(0xe0b088))
		sw := math.Sin(t*14) * 3
		fillRect(dst, x+9+sw, y, 5, 4, rgb(0x8a8a98))
		fillRect(dst, x+13+sw, y+2, 4, 1, rgb(0x6a6a78))
		for k := 0; k < 3; k++ {
			fillRect(dst, x-4-float64(k)*3, y-3+float64(k)*4, 2, 1, rgb(0xf8f0a0))
		}
	}
}

// drawGagRoom: the gags of the room itself (the pictures, the pad, the sock, the clock, the budgie's phrase), on top of the decor
func (g *Game) drawGagRoom(dst *ebiten.Image, id int, u, t float64) {
	switch id {
	case gagPad:
		// the pad is drawn displaced by padGagDX (drawShelfUnit); here only the rumble lines
		dx := padGagDX(id, u)
		fillRect(dst, decPad.x+dx-4, decPad.y-3, 2, 2, rgb(0xf8f0a0))
		fillRect(dst, decPad.x+dx+decPad.w+2, decPad.y-3, 2, 2, rgb(0xf8f0a0))
	case gagSock:
		x0 := 470.0
		if bedTwo {
			x0 = 360 + bedShiftX
		}
		var off float64
		switch {
		case u < 0.35:
			off = 30 * u / 0.35
		case u < 0.6:
			off = 30
		default:
			off = 30 * (1 - (u-0.6)/0.4)
		}
		y := 452.0 + bedShiftY
		fillRect(dst, x0+off-26, y, 26, 7, rgb(0xe8e8f0))
		fillRect(dst, x0+off-26, y+1, 4, 5, rgb(0xc83a3a))
		fillRect(dst, x0+off-26+10, y+2, 3, 2, rgb(0xb0b0bc)) // a hole
		fillRect(dst, x0+off-4, y+7, 6, 2, rgb(0xd8d8e0))
	case gagAlarm:
		x, y := 288.0, 306.0
		if u < 0.55 {
			sh := math.Round(math.Sin(t*60) * 2)
			fillRect(dst, x+sh-2, y-4, 4, 3, rgb(0xf8f0a0))
			fillRect(dst, x+sh+24, y-4, 4, 3, rgb(0xf8f0a0))
			fillRect(dst, x-6, y+4, 3, 2, rgb(0xf8f0a0))
		} else { // a cushion lands on it
			k := math.Min(1, (u-0.55)/0.15)
			fillRect(dst, x-6, y-30*(1-k)-4, 36, 26, rgb(0xd8dee8))
			fillRect(dst, x-6, y-30*(1-k)-4, 36, 3, rgb(0xf0f4fa))
		}
	case gagPicture: // a hand comes in from the right and straightens the picture
		if u > 0.55 && u < 0.85 {
			k := math.Sin(math.Pi * (u - 0.55) / 0.3)
			x := decPosterR.x + decPosterR.w + 6 - 24*k
			y := decPosterR.y + 6
			fillRect(dst, x, y, 14, 8, rgb(0xe0b088))
			fillRect(dst, x+14, y+2, 10, 4, rgb(0x5a6a9a)) // the sleeve
			fillRect(dst, x, y, 14, 2, rgb(0xf0c8a0))
		}
	case gagBudgie:
		if bedBud.st == bPerch || bedBud.st == bFly {
			x, y := bedBud.x, bedBud.y-16
			if bedBud.st == bFly {
				x, y, _ = bedBud.pos(t)
				y -= 10
			}
			x, y = budgieClamp(x, y)
			if g.mode != ModeIntro && g.mode != ModeEnding { // v1.9.208: no budgie talk over the animations (one text at a time)
				g.speechBubble(dst, x, y, budgiePhrase(g.bedTier(), int(bedSeed()%7)+int(t/60)))
			}
		}
	}
}

// picGagTilt: the angle of the crooked picture at progress u: it tips over, stays, is put straight at u 0.6-0.8
func picGagTilt(u float64) float64 {
	switch {
	case u < 0.2:
		return 0.14 * smooth01(u/0.2)
	case u < 0.6:
		return 0.14 + 0.01*math.Sin(u*40)
	case u < 0.8:
		return 0.14 * (1 - smooth01((u-0.6)/0.2))
	}
	return 0
}

// padGagDX: how far the pad has slid (the pad of the shelf moves by itself)
func padGagDX(id int, u float64) float64 {
	if id != gagPad {
		return 0
	}
	return math.Round(-14 * math.Sin(math.Pi*u))
}

var budgieLoud = []string{"¡Baja ese bajo!", "¡Que paren ya!", "¡Pío! ¿Y mi siesta?"}
var budgieQuiet = []string{"¡Buenas noches!", "¡Shhh! Pío.", "Un poco de paz."}

func budgiePhrase(tier, n int) string {
	l := budgieLoud
	if tier != tierNormal {
		l = budgieQuiet
	}
	return l[((n%len(l))+len(l))%len(l)]
}

// the caption of a gag, inside the window, with the readtime: the bubble stays while the gag runs (at least bedGagTextSeconds)
func (g *Game) drawGagCaption(dst *ebiten.Image, id int, u float64) {
	gg := bedGags[id]
	if gg.text == "" {
		return
	}
	if u < 0.05 || u > 0.95 { // the balloon stays 90 % of the gag: always longer than the readtime (bedGagTextSeconds)
		return
	}
	w := math.Round(g.textW(gg.text, 1.5)) + 16
	x := math.Round(518 - w/2)
	fillRect(dst, x-2, winY0+2, w+4, 20, rgb(0x14121c))
	fillRect(dst, x, winY0+4, w, 16, rgb(0xfffaf0))
	g.drawTextC(dst, gg.text, 518, winY0+7, rgb(0x14102a), 1.5)
}

func init() {
	for k, v := range map[string]string{
		"¿Un OVNI? Pues vale.":  "A UFO? Fine, whatever.",
		"¡Torcido! ...ya está.": "Crooked! ...there.",
		"¡CLANG, CLANG!":        "CLANG, CLANG!",
		"¿Alguien pidió pizza?": "Did anyone order pizza?",
		"¡Buuu! ...perdón.":     "Boo! ...sorry.",
		"El mando va solo...":   "The pad moves by itself...",
		"¡RIIING!":              "RIIING!",
		"¡Baja ese bajo!":       "Turn that bass down!",
		"¡Que paren ya!":        "Make it stop!",
		"¡Pío! ¿Y mi siesta?":   "Tweet! What about my nap?",
		"¡Buenas noches!":       "Good night!",
		"¡Shhh! Pío.":           "Shhh! Tweet.",
		"Un poco de paz.":       "A little peace.",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
