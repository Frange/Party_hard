package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The 30 titles (v1.9.2; 16..30 are in title_variants2.go and title_variants3.go). Every one keeps the timeline of title.go (the slam of ROCK! at tiSlam, the subtitle, the credits,
// the dip of the anthem and the fade to black), so the menu music still lines up; what changes is the world behind the logo
// (bg), what is drawn over it (fg), the way PARTY and ROCK! come in (party / rock) and, sometimes, their colours (pal).
// Number 1 is the title of always. Everything is drawn from the time t alone (no state), so a capture at tick N is the same
// on every run. Which one opens the program is decided in titlepick.go.
// ---------------------------------------------------------------------------

const titleVariantN = 30

// how PARTY and ROCK! come in
const (
	entLeft    = iota // slides in from the left
	entRight          // ...from the right
	entTop            // falls from above
	entBottom         // rises from below
	entFlicker        // is already there and the neon lights up with a flicker
)

type titlePal struct{ party, rockA, rockB, outline color.RGBA }

type titleVariant struct {
	es, en      string // the name in the DEBUG list (short: it has to fit the value column)
	bg, fg      func(g *Game, dst *ebiten.Image, ti *titleState)
	party, rock int
	pal         *titlePal
}

// titleVars: index 0 is title number 1.
var titleVars = [titleVariantN]titleVariant{
	{es: "Foco", en: "Spotlight", party: entLeft, rock: entTop},
	{es: "Confeti", en: "Confetti", bg: titleBgConfetti, party: entTop, rock: entTop},
	{es: "Disco", en: "Disco", bg: titleBgDisco, party: entRight, rock: entTop},
	{es: "Fuegos", en: "Fireworks", bg: titleBgFireworks, party: entLeft, rock: entTop},
	{es: "Ecualiz.", en: "Equalizer", bg: titleBgEqualizer, party: entBottom, rock: entRight},
	{es: "Láseres", en: "Lasers", bg: titleBgLasers, party: entLeft, rock: entRight},
	{es: "3, 2, 1", en: "3, 2, 1", bg: titleBgCountdown, party: entTop, rock: entTop},
	{es: "Globos", en: "Balloons", bg: titleBgBalloons, party: entBottom, rock: entBottom},
	{es: "Neón", en: "Neon", bg: titleBgBricks, fg: titleFgNeonFrame, party: entFlicker, rock: entFlicker,
		pal: &titlePal{rgb(0xff5ab4), rgb(0x40e0ff), rgb(0xff5ab4), rgb(0x30083a)}},
	{es: "Vinilo", en: "Vinyl", bg: titleBgVinyl, party: entLeft, rock: entTop},
	{es: "Tormenta", en: "Storm", bg: titleBgStorm, party: entRight, rock: entTop},
	{es: "Retro", en: "Retro", bg: titleBgSynth, party: entBottom, rock: entLeft},
	{es: "Cohete", en: "Rocket", bg: titleBgRocket, party: entLeft, rock: entFlicker},
	{es: "Llamas", en: "Flames", bg: titleBgFlames, party: entBottom, rock: entBottom,
		pal: &titlePal{rgb(0xffd030), rgb(0xff7a10), rgb(0xc01020), rgb(0x300808)}},
	{es: "Telón", en: "Curtain", bg: titleBgCurtain, party: entTop, rock: entTop},
	{es: "Piñata", en: "Piñata", bg: titleBgPinata, fg: titleFgPinata, party: entTop, rock: entLeft},
	{es: "Tarta", en: "Cake", bg: titleBgCake, fg: titleFgCake, party: entRight, rock: entTop},
	{es: "Ovni", en: "UFO", bg: titleBgUFO, fg: titleFgUFO, party: entBottom, rock: entTop,
		pal: &titlePal{rgb(0x7dff9a), rgb(0x40e0ff), rgb(0x30ff90), rgb(0x062018)}},
	{es: "Premio", en: "Jackpot", bg: titleBgSlot, fg: titleFgSlot, party: entFlicker, rock: entTop},
	{es: "Malabar.", en: "Juggler", bg: titleBgJuggler, fg: titleFgJuggler, party: entLeft, rock: entBottom},
	{es: "DJ", en: "DJ", bg: titleBgDJ, fg: titleFgDJ, party: entTop, rock: entRight},
	{es: "Resbalón", en: "Banana", bg: titleBgPeel, fg: titleFgPeel, party: entRight, rock: entLeft},
	{es: "Cañón", en: "Cannon", bg: titleBgCannon, fg: titleFgCannon, party: entLeft, rock: entTop},
	{es: "Pizza", en: "Pizza", bg: titleBgPizza, fg: titleFgPizza, party: entBottom, rock: entRight},
	{es: "Público", en: "Crowd", bg: titleBgCrowd, fg: titleFgCrowd, party: entTop, rock: entBottom},
	{es: "Conga", en: "Conga", bg: titleBgConga, fg: titleFgConga, party: entLeft, rock: entFlicker},
	{es: "Robot", en: "Robot", bg: titleBgRobot, fg: titleFgRobot, party: entRight, rock: entRight},
	{es: "Tartazos", en: "Pie war", bg: titleBgPies, fg: titleFgPies, party: entBottom, rock: entTop},
	{es: "Champán", en: "Bubbly", bg: titleBgBubbly, fg: titleFgBubbly, party: entFlicker, rock: entFlicker},
	{es: "Fantasmas", en: "Ghosts", bg: titleBgGhosts, fg: titleFgGhosts, party: entTop, rock: entTop,
		pal: &titlePal{rgb(0xd8b8ff), rgb(0xff5ab4), rgb(0x9040e0), rgb(0x1c0838)}},
}

func titleVarOf(v int) *titleVariant { return &titleVars[clampI(v, 1, titleVariantN)-1] }

func init() {
	for _, tv := range titleVars {
		if _, ok := langDataEN[tv.es]; !ok {
			langDataEN[tv.es] = tv.en
		}
	}
	for k, v := range map[string]string{
		"TÍTULOS": "TITLES",
		"Título de arranque (◄ ► elige, Enter lo ve)": "Opening title (◄ ► chooses, Enter plays it)",
		"Ver uno al azar (sin guardar)":               "Play a random one (not saved)",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// ---- how the logo comes in -------------------------------------------------------------------------------------------

// titleFlickerOn: the tube of a neon sign lighting up: erratic for a moment, then steady. d = seconds since it started.
func titleFlickerOn(d float64) bool {
	switch {
	case d < 0:
		return false
	case d >= 0.6:
		return true
	}
	return thf(int(d*30), 77) > 0.42
}

// titlePartyAt: where PARTY is at time t (centre x, top y) and whether it is lit.
func titlePartyAt(kind int, t, cx float64) (x, y float64, on bool) {
	k := titleEase((t - tiParty) / 0.45)
	x, y, on = cx, titleY-66, true
	switch kind {
	case entLeft:
		x = lerp(-200, cx, k)
	case entRight:
		x = lerp(screenW+200, cx, k)
	case entTop:
		y = lerp(-90, y, k)
	case entBottom:
		y = lerp(screenH+60, y, k)
	case entFlicker:
		on = titleFlickerOn(t - tiParty)
	}
	return
}

// titleRockAt: where ROCK! is at time t (centre x, top y) and whether it is lit. After the slam it bounces on its y.
func titleRockAt(kind int, t, cx float64) (x, y float64, on bool) {
	x, y, on = cx, titleY, true
	if t >= tiSlam {
		d := t - tiSlam
		y = titleY - 16*math.Abs(math.Sin(d*11))*math.Exp(-d*5.5)
		return
	}
	k := (t - (tiSlam - 0.34)) / 0.34
	switch kind {
	case entTop:
		y = lerp(-170, titleY, k*k)
	case entBottom:
		y = lerp(screenH+80, titleY, k*k)
	case entLeft:
		x = lerp(-300, cx, k*k)
	case entRight:
		x = lerp(screenW+300, cx, k*k)
	case entFlicker:
		on = titleFlickerOn(t - (tiSlam - 0.34))
	}
	return
}

// ---- small tools -----------------------------------------------------------------------------------------------------

// thf: a repeatable "random" number in [0,1) from two small integers.
func thf(i, k int) float64 {
	h := uint32(i)*2654435761 ^ uint32(k)*40503 ^ 0x9e3779b9
	h ^= h >> 15
	h *= 2246822519
	h ^= h >> 13
	h *= 3266489917
	h ^= h >> 16
	return float64(h%100000) / 100000
}

// titleGrad: a vertical gradient of the whole screen, in bands of 6 px.
func titleGrad(dst *ebiten.Image, top, bot uint32) {
	for y := 0; y < screenH; y += 6 {
		fillRect(dst, 0, float64(y), screenW, 6, mixc(rgb(top), rgb(bot), float64(y)/screenH))
	}
}

// titleLine: a straight line of square dots (th px), on whole pixels.
func titleLine(dst *ebiten.Image, x0, y0, x1, y1, th float64, c color.RGBA) {
	titleLineKeep(dst, x0, y0, x1, y1, th, c, false)
}

// titleLineKeep: the same line; with keep, the dots that would touch the zone of the subtitle are not drawn.
func titleLineKeep(dst *ebiten.Image, x0, y0, x1, y1, th float64, c color.RGBA, keep bool) {
	dx, dy := x1-x0, y1-y0
	n := int(math.Hypot(dx, dy)/math.Max(th, 1)) + 1
	for i := 0; i <= n; i++ {
		k := float64(i) / float64(n)
		px, py := math.Round(x0+dx*k-th/2), math.Round(y0+dy*k-th/2)
		if keep && titleKeepOut(px, py, th) {
			continue
		}
		fillRect(dst, px, py, th, th, c)
	}
}

// titleEllipse: a filled ellipse, row by row.
func titleEllipse(dst *ebiten.Image, cx, cy, rx, ry float64, c color.RGBA) {
	for dy := -ry; dy <= ry; dy++ {
		w := rx * math.Sqrt(math.Max(0, 1-dy*dy/(ry*ry)))
		fillRect(dst, math.Round(cx-w), math.Round(cy+dy), math.Round(2*w), 1, c)
	}
}

// fadeC: the colour hex at strength k (0..1) as a see-through one.
func fadeC(hex uint32, k float64) color.RGBA { return rgba(hex, uint8(255*clampF(k, 0, 1))) }

// titleBeat: 1 on the beat of the 124 BPM of the anthem, falling off fast.
func titleBeat(t float64) float64 {
	f := math.Mod(t*124/60, 1)
	return math.Exp(-5 * f)
}

var titleRainbow = []uint32{0xff2a3a, 0xffd030, 0x40e070, 0x30c8ff, 0x9040e0, 0xff5ab4}

// ---- 2: confetti -----------------------------------------------------------------------------------------------------

func titleBgConfetti(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x120824, 0x32103e)
	a := smooth01((t - 0.2) / 0.6)
	for i := 0; i < 150; i++ {
		sp := 70 + thf(i, 1)*130
		x := thf(i, 2)*screenW + math.Sin(t*2+thf(i, 3)*6)*14
		y := math.Mod(t*sp+thf(i, 4)*600, 600) - 30
		w := 3 + math.Abs(math.Sin(t*5+float64(i)))*5
		fillRect(dst, math.Round(x), math.Round(y), math.Round(w), 5, fadeC(titleRainbow[i%len(titleRainbow)], a))
	}
}

// ---- 3: disco ball ---------------------------------------------------------------------------------------------------

func titleBgDisco(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x080818, 0x180a30)
	lights := smooth01((t - 0.3) / 0.8)
	// the spots of light the ball throws, turning around the room
	for i := 0; i < 44; i++ {
		ang := t*0.55 + float64(i)*0.62
		rad := 90 + float64(i%7)*58
		x := 150 + math.Cos(ang)*rad*1.7
		y := 130 + math.Sin(ang*1.1)*rad*0.9
		if x < 8 || x > screenW-8 || y < 8 || y > screenH-8 {
			continue
		}
		fillDisc(dst, math.Round(x), math.Round(y), 5+float64(i%3)*2, fadeC(titleRainbow[i%len(titleRainbow)], 0.30*lights))
	}
	// the ball: string, mirror tiles that glint
	bx, by, r := 150.0, 126.0, 46.0
	fillRect(dst, bx-1, 0, 2, by-r, rgb(0x6a6a88))
	fillDisc(dst, bx, by, r, rgb(0x2c2c48))
	for yy := -r; yy < r; yy += 6 {
		for xx := -r; xx < r; xx += 6 {
			if math.Hypot(xx+3, yy+3) > r-2 {
				continue
			}
			gl := math.Sin(t*3 + xx*0.31 + yy*0.47)
			c := rgb(0x50507a)
			if gl > 0.55 {
				c = rgb(0xa0a0d8)
			} else if gl < -0.5 {
				c = rgb(0x383858)
			}
			fillRect(dst, bx+xx+1, by+yy+1, 5, 5, c)
		}
	}
}

// ---- 4: fireworks ----------------------------------------------------------------------------------------------------

func titleBgFireworks(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x03030c, 0x0c0a28)
	for i := 0; i < 12; i++ {
		t0 := 0.5 + float64(i)*0.62
		cx := 120 + thf(i, 6)*720
		cy := 70 + thf(i, 7)*170
		c := titleRainbow[i%len(titleRainbow)]
		if dt := t - t0; dt >= -0.55 && dt < 0 { // the rocket climbing
			y := lerp(520, cy, titleEase((dt+0.55)/0.55))
			fillRect(dst, math.Round(cx)-1, math.Round(y), 3, 12, rgb(0xff9030))
			fillRect(dst, math.Round(cx)-1, math.Round(y)+12, 3, 8, fadeC(0xff9030, 0.4))
		} else if dt >= 0 && dt < 1.5 { // the burst
			size := 0.7 + thf(i, 8)*0.5
			rr := 110 * size * (1 - math.Exp(-dt*3.5))
			for j := 0; j < 36; j++ {
				a := 2 * math.Pi * float64(j) / 36
				fillRect(dst, math.Round(cx+math.Cos(a)*rr), math.Round(cy+math.Sin(a)*rr+36*dt*dt), 5, 5, fadeC(c, 1.3*(1-dt/1.5)))
				if j%2 == 0 {
					fillRect(dst, math.Round(cx+math.Cos(a)*rr*0.55), math.Round(cy+math.Sin(a)*rr*0.55+30*dt*dt), 3, 3, fadeC(0xffd030, 1-dt/1.2))
				}
			}
		}
	}
	// the skyline
	for i := 0; i < 32; i++ {
		h := 36 + thf(i, 5)*70
		x, y := float64(i*30), screenH-h
		fillRect(dst, x, y, 30, h, rgb(0x07070f))
		for wy := y + 8; wy < screenH-6; wy += 10 {
			for wx := x + 5; wx < x+26; wx += 9 {
				if thf(i*100+int(wy), int(wx)) > 0.6 {
					fillRect(dst, wx, wy, 3, 4, rgb(0xb89030))
				}
			}
		}
	}
}

// the box of the subtitle, its thin line and the tribute line (title.go), with 8 px of air around: no decoration of the
// background may enter it (titleKeepOut), so nothing covers or touches the subtitle or the logo.
func titleSubZone() (x0, y0, x1, y1 float64) {
	cx := screenW / 2.0
	return cx - 338, titleY + 182 - 8, cx + 338, titleY + 236 + 12 + 8
}

// titleKeepOut: whether a square dot of the background at (x, y) with side s would touch the zone of the subtitle.
func titleKeepOut(x, y, s float64) bool {
	x0, y0, x1, y1 := titleSubZone()
	if x+s > x0 && x < x1 && y+s > y0 && y < y1 {
		return true
	}
	// the logo too (PARTY and ROCK! with the bounce of the slam and 12 px of air): the lasers do not cross it
	lx0, ly0, lx1, ly1 := screenW/2.0-176, titleY-86, screenW/2.0+176, titleY+140
	return x+s > lx0 && x < lx1 && y+s > ly0 && y < ly1
}

// ---- 5: equalizer ----------------------------------------------------------------------------------------------------

// titleEqHeight: the height of the bar i of the equalizer; low enough for the bar to stay under the zone of the subtitle.
func titleEqHeight(i int, t, kick, in float64) float64 {
	base := 40 + 80*(0.5+0.5*math.Sin(t*(2+float64(i)*0.13)+float64(i)))
	return base * 0.7 * (0.65 + 0.55*kick) * in * (1 - 0.25*math.Abs(float64(i-20))/20)
}

func titleBgEqualizer(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x06060e, 0x12102a)
	in := smooth01((t - 0.2) / 0.7)
	kick := titleBeat(t)
	for i := 0; i < 40; i++ {
		h := titleEqHeight(i, t, kick, in)
		for b := 0; float64(b)*10 < h; b++ {
			c := rgb(0x30c860)
			if b > 8 {
				c = rgb(0xe03040)
			} else if b > 5 {
				c = rgb(0xe0b830)
			}
			fillRect(dst, float64(i*24+2), screenH-float64(b+1)*10, 20, 8, shade(c, 0.5))
		}
	}
}

// ---- 6: lasers -------------------------------------------------------------------------------------------------------

func titleBgLasers(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x02040a, 0x0a0820)
	in := smooth01((t - 0.3) / 0.6)
	cols := []uint32{0x30ff70, 0xff30c8, 0x30d0ff}
	for k := 0; k < 8; k++ {
		ox := []float64{0, screenW, 240, 720}[k%4]
		oy := []float64{screenH, screenH, screenH + 30, screenH + 30}[k%4]
		sgn := 1.0
		if k%4 == 1 {
			sgn = -1
		}
		a := sgn*(-0.55+0.4*float64(k/4)) + 0.45*math.Sin(t*1.3+float64(k)*1.1)
		ex, ey := ox+math.Sin(a)*1100, oy-math.Cos(a)*1100
		c := cols[k%3]
		titleLineKeep(dst, ox, oy, ex, ey, 7, fadeC(c, 0.10*in), true)
		titleLineKeep(dst, ox, oy, ex, ey, 3, fadeC(c, 0.75*in), true)
	}
}

// ---- 7: countdown ----------------------------------------------------------------------------------------------------

func titleBgCountdown(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x08040f, 0x1e0a34)
	for k := 0; k < 3; k++ {
		start := 0.2 + float64(k)*0.35
		u := (t - start) / 0.35
		if u < 0 || u >= 1 {
			continue
		}
		ringAt(dst, screenW/2, 250, 40+u*320, 4, fadeC(0xff2a3a, 0.8*(1-u)))
		ringAt(dst, screenW/2, 250, 20+u*220, 2, fadeC(0xffd030, 0.6*(1-u)))
		g.drawTextC(dst, string(rune('3'-k)), screenW/2, 170, mixc(rgb(0xffd030), rgb(0x05030a), u*u), 12)
	}
}

// ---- 8: balloons -----------------------------------------------------------------------------------------------------

// titleBalloonX: the centre of the balloon i at time t: only down the two sides, clear of the zone of the subtitle (titleSubZone).
func titleBalloonX(i int, t float64) float64 {
	x := 34 + thf(i, 1)*56 + math.Sin(t*1.3+float64(i))*10
	if i%2 == 1 {
		x = screenW - x
	}
	return x
}

func titleBgBalloons(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x2a1040, 0x8a3050)
	for i := 0; i < 20; i++ {
		x := titleBalloonX(i, t)
		y := 600 + thf(i, 2)*220 - t*(55+thf(i, 3)*70)
		c := rgb(titleRainbow[i%len(titleRainbow)])
		for yy := 0.0; yy < 44; yy += 4 { // the string wobbles
			fillRect(dst, math.Round(x+math.Sin(yy*0.2+t*3+float64(i))*3), math.Round(y+28+yy), 1, 4, rgb(0x9a90b0))
		}
		titleEllipse(dst, x, y, 22, 28, shade(c, 0.8))
		titleEllipse(dst, x-3, y-3, 17, 22, c)
		fillRect(dst, math.Round(x-12), math.Round(y-16), 6, 8, shade(c, 1.35))
		fillRect(dst, math.Round(x-3), math.Round(y+28), 6, 5, shade(c, 0.7))
	}
}

// ---- 9: neon on a brick wall -----------------------------------------------------------------------------------------

func titleBgBricks(g *Game, dst *ebiten.Image, ti *titleState) {
	fillRect(dst, 0, 0, screenW, screenH, rgb(0x0c0508))
	for r := 0; r < screenH/18+1; r++ {
		off := float64(r%2) * 28
		for x := -56.0 + off; x < screenW; x += 56 {
			v := 0.75 + thf(r, int(x))*0.5
			fillRect(dst, x+2, float64(r*18)+2, 52, 14, shade(rgb(0x2a1218), v))
		}
	}
	for i := 0; i < 8; i++ { // dark edges: the light falls off
		a := uint8(120 - i*14)
		fillRect(dst, float64(i*22), 0, 22, screenH, color.RGBA{0, 0, 0, a})
		fillRect(dst, screenW-float64(i*22)-22, 0, 22, screenH, color.RGBA{0, 0, 0, a})
	}
}

func titleFgNeonFrame(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	if !titleFlickerOn(t-tiSub) || t < tiSub {
		return
	}
	x0, y0, x1, y1 := screenW/2-318.0, 74.0, screenW/2+318.0, 326.0
	c := rgb(0xff5ab4)
	for _, th := range []float64{10, 6} {
		a := 0.12
		if th == 6 {
			a = 0.3
		}
		gc := fadeC(0xff5ab4, a)
		fillRect(dst, x0-th/2, y0-th/2, x1-x0+th, th, gc)
		fillRect(dst, x0-th/2, y1-th/2, x1-x0+th, th, gc)
		fillRect(dst, x0-th/2, y0-th/2, th, y1-y0+th, gc)
		fillRect(dst, x1-th/2, y0-th/2, th, y1-y0+th, gc)
	}
	fillRect(dst, x0-1, y0-1, x1-x0+2, 3, c)
	fillRect(dst, x0-1, y1-1, x1-x0+2, 3, c)
	fillRect(dst, x0-1, y0-1, 3, y1-y0+2, c)
	fillRect(dst, x1-1, y0-1, 3, y1-y0+2, c)
}

// ---- 10: vinyl -------------------------------------------------------------------------------------------------------

func titleBgVinyl(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x0c0610, 0x20100c)
	in := smooth01((t - 0.2) / 0.6)
	cx, cy, R := screenW/2.0, 250.0, 236.0
	fillDisc(dst, cx, cy, R, mixc(rgb(0x0c0610), rgb(0x16121e), in))
	for r := 84.0; r < R-4; r += 7 {
		ringAt(dst, cx, cy, r, 1, fadeC(0x241c30, in))
	}
	for k := 0; k < 2; k++ { // the glint of the light that turns with the record
		a := t*3.4 + float64(k)*math.Pi
		titleLine(dst, cx+math.Cos(a)*84, cy+math.Sin(a)*84, cx+math.Cos(a)*(R-6), cy+math.Sin(a)*(R-6), 3, fadeC(0x4a3a6a, 0.35*in))
	}
	fillDisc(dst, cx, cy, 74, mixc(rgb(0x0c0610), rgb(0x8a2038), in))
	fillDisc(dst, cx, cy, 8, rgb(0x0c0610))
	// the arm of the pick-up lands on the record
	k := titleEase((t - 0.5) / 1.1)
	px, py := 890.0, 56.0
	ex, ey := lerp(870, cx+170, k), lerp(330, 212, k)
	fillDisc(dst, px, py, 14, rgb(0x5a5470))
	titleLine(dst, px, py, ex, ey, 4, rgb(0x8a86a0))
	fillRect(dst, ex-6, ey-3, 12, 10, rgb(0xa09ab8))
}

// ---- 11: storm -------------------------------------------------------------------------------------------------------

func titleBgStorm(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x070a14, 0x16202e)
	for i := 0; i < 14; i++ { // the clouds
		titleEllipse(dst, float64(i)*80+math.Sin(t*0.4+float64(i))*8, 26+thf(i, 1)*16, 96, 38, rgb(0x0c1018))
	}
	flash := 0.0
	for _, t0 := range []float64{0.8, 1.15, tiSlam - 0.06} {
		if t > t0 {
			flash = math.Max(flash, math.Exp(-(t-t0)*9))
		}
	}
	// bolts
	bolt := func(x0, y1 float64, seed int) {
		px, py := x0, 0.0
		for py < y1 {
			nx, ny := px+(thf(seed, int(py))-0.5)*56, py+34
			titleLine(dst, px, py, nx, ny, 9, fadeC(0xa0b8ff, 0.18))
			titleLine(dst, px, py, nx, ny, 3, rgb(0xfff0a0))
			px, py = nx, ny
		}
	}
	if t > 0.8 && t < 0.98 {
		bolt(210, 400, 1)
	}
	if t > tiSlam-0.06 && t < tiSlam+0.16 {
		bolt(screenW/2+30, titleY+70, 2)
	}
	if flash > 0.02 {
		fillRect(dst, 0, 0, screenW, screenH, fadeC(0x8aa0ff, 0.14*flash))
	}
	for i := 0; i < 150; i++ { // the rain
		sp := 600 + thf(i, 1)*300
		x := math.Mod(thf(i, 2)*1100+t*140, 1100) - 100
		y := math.Mod(t*sp+thf(i, 3)*600, 600) - 40
		titleLine(dst, x, y, x-5, y+20, 1, fadeC(0x7a98c8, 0.55))
	}
}

// ---- 12: synthwave ---------------------------------------------------------------------------------------------------

// titleSynthRowY: the y of the row j of the grid of the floor of the title 12 at time t.
func titleSynthRowY(j int, t float64) float64 {
	d := math.Mod(float64(j)+t*1.4, 12) / 12
	return math.Round(330 + 4 + d*d*200)
}

func titleBgSynth(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	hor := 330.0
	for y := 0.0; y < hor; y += 6 {
		fillRect(dst, 0, y, screenW, 6, mixc(rgb(0x14042a), rgb(0x6a1050), y/hor))
	}
	fillRect(dst, 0, hor, screenW, screenH-hor, rgb(0x10041c))
	for i := 0; i < 60; i++ {
		if i%3 == 0 && math.Sin(t*4+float64(i)) > 0.8 {
			continue
		}
		fillRect(dst, math.Round(thf(i, 1)*screenW), math.Round(thf(i, 2)*220), 2, 2, rgb(0xb8a0e8))
	}
	// the sun, cut by stripes that grow towards the horizon
	for y := 140.0; y < hor; y++ {
		k := (y - 140) / (hor - 140)
		if y > 215 && math.Mod(y, 14) > 14-k*9 {
			continue
		}
		w := math.Sqrt(math.Max(0, 110*110-(y-250)*(y-250)))
		fillRect(dst, math.Round(screenW/2-w), y, math.Round(2*w), 1, shade(mixc(rgb(0xffd030), rgb(0xff2a7a), k), 0.6))
	}
	fillRect(dst, 0, hor, screenW, 2, rgb(0xff5ab4))
	// the grid of the floor, coming towards you
	lc := fadeC(0xe030c0, 0.6)
	for j := 0; j < 12; j++ {
		gy := titleSynthRowY(j, t)
		if titleKeepOut(screenW/2, gy, 1) {
			// the line does not cross the subtitle nor the tribute: only the two sides outside the zone
			zx0, _, zx1, _ := titleSubZone()
			fillRect(dst, 0, gy, zx0, 1, lc)
			fillRect(dst, zx1, gy, screenW-zx1, 1, lc)
			continue
		}
		fillRect(dst, 0, gy, screenW, 1, lc)
	}
	for i := -10; i <= 10; i++ {
		titleLineKeep(dst, screenW/2+float64(i)*26, hor+2, screenW/2+float64(i)*190, screenH, 1, lc, true)
	}
}

// ---- 13: rocket ------------------------------------------------------------------------------------------------------

func titleBgRocket(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x02020a, 0x0a0820)
	for i := 0; i < 70; i++ {
		if math.Sin(t*3+float64(i)*1.7) > 0.7 {
			continue
		}
		fillRect(dst, math.Round(thf(i, 1)*screenW), math.Round(thf(i, 2)*screenH), 2, 2, rgb(0xb8b0e0))
	}
	fillDisc(dst, 110, 470, 80, rgb(0x2a2848)) // a moon
	fillDisc(dst, 80, 440, 12, rgb(0x201e3a))
	fillDisc(dst, 150, 480, 9, rgb(0x201e3a))
	cx := screenW / 2.0
	tb := tiSlam - 0.34 // the blast
	if t < tb {
		k := titleEase((t - 0.15) / (tb - 0.15))
		y := lerp(620, 190, k)
		for s := 0; s < 26; s++ { // smoke
			sy := y + 40 + float64(s)*16
			r := 5 + float64(s)*0.9
			fillDisc(dst, math.Round(cx+math.Sin(float64(s)+t*5)*4), math.Round(sy), r, fadeC(0x9a90b0, 0.32*(1-float64(s)/26)))
		}
		fillRect(dst, cx-10, y-20, 20, 56, rgb(0xd0c8e0)) // body, nose, fins, window, flame
		fillRect(dst, cx-6, y-34, 12, 14, rgb(0xd0c8e0))
		fillRect(dst, cx-3, y-44, 6, 10, rgb(0xff2a3a))
		fillRect(dst, cx-22, y+20, 12, 22, rgb(0xff2a3a))
		fillRect(dst, cx+10, y+20, 12, 22, rgb(0xff2a3a))
		fillDisc(dst, cx, y-2, 6, rgb(0x30a0e0))
		fl := 22 + thf(int(t*40), 3)*16
		fillRect(dst, cx-7, y+36, 14, fl, rgb(0xff9030))
		fillRect(dst, cx-3, y+36, 6, fl*0.6, rgb(0xffd030))
	} else if dt := t - tb; dt < 1.3 {
		ex, ey := cx, 190.0
		ringAt(dst, ex, ey, dt*620, 5, fadeC(0xffd030, 0.9*(1-dt/1.3)))
		ringAt(dst, ex, ey, dt*430, 3, fadeC(0xff2a3a, 0.8*(1-dt/1.3)))
		for j := 0; j < 36; j++ {
			a := 2 * math.Pi * float64(j) / 36
			rr := 300 * (1 - math.Exp(-dt*3)) * (0.6 + thf(j, 4)*0.5)
			fillRect(dst, math.Round(ex+math.Cos(a)*rr), math.Round(ey+math.Sin(a)*rr+60*dt*dt), 4, 4, fadeC(titleRainbow[j%len(titleRainbow)], 1-dt/1.3))
		}
	}
}

// ---- 14: flames ------------------------------------------------------------------------------------------------------

func titleBgFlames(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x14040a, 0x4a1408)
	in := smooth01((t - 0.2) / 0.7)
	layers := []struct {
		col  uint32
		h, s float64
	}{{0xa01808, 96, 1}, {0xff6a10, 74, 1.4}, {0xffd030, 46, 1.9}}
	for li, L := range layers {
		for x := 0.0; x < screenW; x += 8 {
			n := 0.5 + 0.5*math.Sin(t*6*L.s+x*0.045+float64(li)*2) + 0.4*math.Sin(t*9+x*0.11+float64(li))
			h := (L.h*0.55 + L.h*0.45*clampF(n, 0, 1.4)) * in
			fillRect(dst, x, math.Round(screenH-h), 8, h, rgb(L.col))
		}
	}
	for i := 0; i < 60; i++ { // the embers going up
		sp := 40 + thf(i, 1)*90
		y := screenH - math.Mod(t*sp+thf(i, 2)*500, 520)
		x := thf(i, 3)*screenW + math.Sin(t*2+float64(i))*14
		c := rgb(0xff9030)
		if i%3 == 0 {
			c = rgb(0xffd030)
		}
		fillRect(dst, math.Round(x), math.Round(y), 3, 3, fadeC(uint32(c.R)<<16|uint32(c.G)<<8|uint32(c.B), 1-(screenH-y)/520))
	}
}

// ---- 15: curtain -----------------------------------------------------------------------------------------------------

func titleBgCurtain(g *Game, dst *ebiten.Image, ti *titleState) {
	t := ti.t
	titleGrad(dst, 0x0a0612, 0x1c0c22)
	lights := smooth01((t - 0.5) / 0.8)
	drawCone(dst, screenW/2, 0, 0.8*lights, 0.3)
	fillRect(dst, 0, 440, screenW, 100, rgb(0x2a1428)) // the boards of the stage
	for x := -400.0; x <= 1360; x += 70 {
		titleLine(dst, screenW/2+(x-screenW/2)*0.25, 440, x, screenH, 1, rgb(0x180a18))
	}
	w := lerp(480, 96, titleEase((t-0.35)/1.1))
	for x := 0.0; x < w; x += 4 { // the two curtains, with their folds
		f := 0.7 + 0.3*math.Sin(x*0.33)
		c := shade(rgb(0xa01830), f)
		fillRect(dst, x, 0, 4, screenH, c)
		fillRect(dst, screenW-x-4, 0, 4, screenH, c)
	}
	fillRect(dst, w-3, 0, 3, screenH, rgb(0x5a0c1c))
	fillRect(dst, screenW-w, 0, 3, screenH, rgb(0x5a0c1c))
	fillRect(dst, 0, 0, screenW, 40, rgb(0x7a0e22)) // the valance
	for x := 30.0; x < screenW+30; x += 60 {
		fillDisc(dst, x, 40, 30, rgb(0x7a0e22))
		fillRect(dst, x-30, 66, 60, 3, rgb(0xe0b030))
	}
}
