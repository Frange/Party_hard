package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE FALL INTO HELL (v1.9.1, about 7.6 s): what comes after the blood of the main menu (menu_blood.go) and before the party
// of EL INFIERNO. The screen is still red from the blood; it clears and the player falls head over heels down a shaft of
// hot rock, between walls glowing with lava and tongues of fire that rush upwards; the floor of hell rises to meet him
// (a pentagram, the dais and the throne with Satan asleep on it) and he lands in the middle of the star with a blast of
// flames. Then the screen goes black and the party starts. Any key or click skips it (after a moment, so that the key that
// opened it does not skip it).
//   - It is a mode of its own (ModeHellFall): hellFallUpdate / drawHellFall. The blood calls it through bloodStartHell
//     (replaced in init: menu_blood.go is not touched) and the party list through startHellFall as well.
//   - Seen again from ESCENAS or DEBUG it is a replay (hellFall.replay): when it ends it goes back to where it came from and
//     starts nothing.
//   - Everything is drawn with rectangles and ellipses, a pure function of the time (no random state).
// ---------------------------------------------------------------------------

const (
	hellFallLen    = 9.0  // seconds in all (the captions need their reading time: readtime.go)
	hellFallLand   = 7.6  // the instant he hits the pentagram
	hellFallRise   = 4.4  // the floor of hell starts to come up here...
	hellFallSkipAt = 0.8  // ...and a key skips the scene after this
	hellFallFade   = 0.55 // fade to black at the end
)

type hellFall struct {
	t       float64
	replay  bool
	did     map[string]bool
	mt      float64 // when the metal started
	musicOn bool    // the metal of the fall plays (hell_music.go)
	done    bool
}

func init() {
	bloodStartHell = func(g *Game) { g.startHellFall(false) } // the end of the blood: the fall, then the party (menu_blood.go keeps its variable)
}

// startHellFall: begin the animation. replay: seen again from ESCENAS / DEBUG (nothing starts at the end).
func (g *Game) startHellFall(replay bool) {
	g.hfall = &hellFall{replay: replay, did: map[string]bool{}}
	g.mode = ModeHellFall
	g.snd.StopMusic()
	g.hfall.musicOn = false
	hellFallWarm() // the metal of the fall renders in the background (hell_music.go)
	if !replay {
		g.markSeen("seen_hellfall")
	}
	g.snd.Play("splash")
}

// hellFallDepth: how far the shaft has gone by (pixels): it speeds up all the time.
func hellFallDepth(t float64) float64 { return 360*t + 26*t*t }

func (g *Game) updateHellFall() {
	f := g.hfall
	if f == nil {
		g.leaveScene()
		return
	}
	const dt = 1.0 / 60
	f.t += dt
	g.time = f.t
	once := func(key string, at float64, name string) {
		if f.t >= at && !f.did[key] {
			f.did[key] = true
			g.snd.Play(name)
		}
	}
	if !f.musicOn && f.t < hellFallLand { // metal while he falls (it joins the hell's own song when he lands: startHell -> syncMusic)
		f.musicOn = g.hellFallMusic(f.t)
		if f.musicOn {
			f.mt = f.t
		}
	} else if f.musicOn {
		g.hellFallMusic(f.t - f.mt)
	}
	once("a", 1.6, "crackle")
	once("b", 3.2, "thunder")
	once("c", 4.9, "crackle")
	once("land", hellFallLand, "boom")
	once("roar", hellFallLand+0.35, "rex_roar")
	if !f.done && (actBack.just() || f.t > hellFallSkipAt && (actConfirm.just() || ebitenClick())) { // ESC leaves at once; ENTER / click after a moment
		f.t = math.Max(f.t, hellFallLen) // skipped
	}
	if f.t >= hellFallLen && !f.done {
		f.done = true
		g.hfall = nil
		if f.replay {
			g.leaveScene()
		} else {
			g.startHell()
		}
	}
}

// ---- drawing -------------------------------------------------------------------------------------------

func hfSmooth(x float64) float64 {
	x = math.Max(0, math.Min(1, x))
	return x * x * (3 - 2*x)
}

// the colours of the shaft at a depth: dark red above, orange-yellow glow below
func hfSky(y, t float64) color.RGBA {
	k := hfSmooth(t / hellFallLen)
	top := mixc(rgb(0x1c0306), rgb(0x3a0808), k)
	bot := mixc(rgb(0x8a1808), rgb(0xe85a10), k)
	return mixc(top, bot, y/screenH)
}

func (g *Game) drawHellFall(dst *ebiten.Image) {
	f := g.hfall
	if f == nil {
		dst.Fill(rgb(0x000000))
		return
	}
	t := f.t
	depth := hellFallDepth(t)
	// the shaft: bands of colour
	for y := 0.0; y < screenH; y += 6 {
		fillRect(dst, 0, y, screenW, 6, hfSky(y, t))
	}
	// glowing fog rising from the bottom
	for i := 0; i < 8; i++ {
		fillRect(dst, 0, screenH-float64(i)*10-10, screenW, 10, alphaCol(rgb(0xffa030), uint8(30-i*3)))
	}
	hfWalls(dst, t, depth)
	hfFlames(dst, t, depth, false)
	// the floor of hell comes up to meet him
	rise := 640 * (1 - hfSmooth((t-hellFallRise)/(hellFallLand-hellFallRise)))
	if t >= hellFallRise-0.2 {
		hfFloor(dst, t, rise)
	}
	// the player
	g.hfPlayer(dst, t)
	if hellTwo() { // two players fall together (hell_2p.go): the second one beside the first
		g.hfPlayerN(dst, t, 1)
	}
	hfFlames(dst, t, depth, true)
	hfEmbers(dst, t, depth)
	// the landing: blast, shock ring and the shake
	if t >= hellFallLand {
		u := (t - hellFallLand) / 1.0
		if u < 1 {
			fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0xfff0c0), uint8(210*math.Pow(1-u, 2))))
		}
		cx, cy := 480.0, 470.0
		for r := 0; r < 3; r++ {
			rr := (u*1.2 - float64(r)*0.18) * 420
			if rr > 0 && rr < 520 {
				a := uint8(180 * math.Max(0, 1-rr/520))
				ringAt(dst, cx, cy, rr, 5, alphaCol(rgb(0xffb040), a))
			}
		}
	}
	// the blood of the menu still on the screen at the very start
	if t < 0.9 && !bloodOn() { // SANGRE: NO (blood_switch.go): the menu did not turn red; the fall opens from black
		fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0x000000), uint8(255*(1-hfSmooth(t/0.9)))))
	} else if t < 0.9 {
		a := uint8(255 * (1 - hfSmooth(t/0.9)))
		fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0x6a0a10), a))
		for x := 0.0; x < screenW; x += 24 { // the last drips
			l := 40 + 120*jpHash(int(x), 3, 66)
			fillRect(dst, x, 0, 10, l*hfSmooth(t/0.6)*(1-t/0.9)*2, alphaCol(rgb(0x8a1018), a))
		}
	}
	// the captions (top of the screen) and the hint to skip
	g.hfCaption(dst, t)
	hint := tr("ESC / ENTER: saltar")
	hw := g.textW(hint, 1)
	fillRect(dst, 944-hw-8, 8, hw+16, 20, rgba(0x000000, 150))
	g.drawText(dst, hint, 944-hw, 12, rgb(0xd8b8a0), 1)
	// fade to black at the end
	if t > hellFallLen-hellFallFade {
		fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0x000000), uint8(255*math.Min(1, (t-(hellFallLen-hellFallFade))/hellFallFade))))
	}
	if g.shot != "" && g.tick == g.shotTick {
		g.saveShot(dst)
	}
}

var hellFallCaptions = [][2]string{
	{"La sangre sólo era la entrada.", "The blood was only the entrance."},
	{"Bienvenido al Infierno. Se ruega no tocar al jefe.", "Welcome to Hell. Please do not touch the boss."},
}

// hellFallCaptionAt: which caption of hellFallCaptions is on at second t (-1 = none).
func hellFallCaptionAt(t float64) int {
	switch {
	case t >= 1.0 && t < 3.7:
		return 0
	case t >= 3.8 && t < hellFallLand-0.05:
		return 1
	}
	return -1
}

func (g *Game) hfCaption(dst *ebiten.Image, t float64) {
	i := hellFallCaptionAt(t)
	if i < 0 {
		return
	}
	s := tr(hellFallCaptions[i][0])
	g.drawTextC(dst, s, 480, 38, rgb(0x000000), 2)
	g.drawTextC(dst, s, 480, 36, rgb(0xffe0a0), 2)
}

// hfWalls: the two walls of rock of the shaft, with the lava glowing at their inner edge; they scroll up as he falls.
func hfWalls(dst *ebiten.Image, t, depth float64) {
	for y := -12.0; y < screenH; y += 12 {
		wy := y + math.Mod(depth, 12)
		row := int(math.Floor((wy + depth - math.Mod(depth, 12)) / 12))
		for side := 0; side < 2; side++ {
			w := 78 + 34*math.Sin(float64(row)*0.31+float64(side)*2) + 22*jpHash(row, side, 9)
			w = math.Round(w/4) * 4
			x := 0.0
			if side == 1 {
				x = screenW - w
			}
			fillRect(dst, x, y, w, 12, rgb(0x1a0a0c))
			fillRect(dst, x+boolF(side == 1)*8, y, w-8, 12, rgb(0x2a1010))
			edge := x + w - 6
			if side == 1 {
				edge = x
			}
			glow := 0.5 + 0.5*math.Sin(t*5+float64(row)*0.7)
			fillRect(dst, edge, y, 6, 12, mixc(rgb(0xc83010), rgb(0xffa020), glow))
			if jpHash(row, side, 4) > 0.7 { // a vein of lava in the rock
				vx := x + 14 + float64(int(jpHash(row, side, 5)*(w-40))/4*4)
				fillRect(dst, vx, y+3, 12, 4, rgb(0xff6a18))
			}
		}
	}
}

// hfFlames: tongues of fire that shoot upwards past him (front = the ones drawn over the player).
func hfFlames(dst *ebiten.Image, t, depth float64, front bool) {
	n := 22
	for i := 0; i < n; i++ {
		if (i%3 == 0) != front {
			continue
		}
		x0 := 40 + 880*jpHash(i, 1, 21)
		if front { // the foreground ones hug the walls
			x0 = 30 + 160*jpHash(i, 2, 22)
			if i%2 == 1 {
				x0 = screenW - x0
			}
		}
		speed := 0.8 + 0.8*jpHash(i, 3, 23)
		y := math.Mod(640+depth*speed*0.9-jpHash(i, 4, 24)*900, 760) // from the bottom upwards... it rises as the depth grows
		y = screenH + 100 - y
		h := 46 + 70*jpHash(i, 5, 25)
		sc := 1.0
		if front {
			sc = 1.5
		}
		hfTongue(dst, x0, y, h*sc, t*9+float64(i))
	}
}

// hfTongue: one flame (a stack of widening / narrowing rectangles), tip up, base at y.
func hfTongue(dst *ebiten.Image, x, y, h, ph float64) {
	cols := []color.RGBA{rgb(0xb02808), rgb(0xe8481c), rgb(0xff9a28), rgb(0xfff0a0)}
	for ci, c := range cols {
		k := 1 - float64(ci)*0.24
		for j := 0; j < 8; j++ {
			u := float64(j) / 8
			w := (1 - math.Abs(u*2-0.55)) * 16 * k
			sway := math.Round(math.Sin(ph*0.6+u*5) * 3 * u)
			w = math.Max(2, math.Round(w/2)*2)
			fillRect(dst, math.Round(x+sway-w/2), math.Round(y-h*u*k-h/8), w, math.Ceil(h/8*k)+1, c)
		}
	}
}

// hfEmbers: sparks flying up (two sizes, a few yellow).
func hfEmbers(dst *ebiten.Image, t, depth float64) {
	for i := 0; i < 70; i++ {
		x := 20 + 920*jpHash(i, 7, 31) + 10*math.Sin(t*2+float64(i))
		sp := 0.9 + 1.4*jpHash(i, 8, 32)
		y := screenH + 20 - math.Mod(depth*sp+jpHash(i, 9, 33)*screenH, screenH+40)
		c := rgb(0xffb030)
		if i%4 == 0 {
			c = rgb(0xfff0a0)
		}
		sz := 2.0 + float64(i%3)
		fillRect(dst, math.Round(x), math.Round(y), sz, sz, c)
	}
}

// hfFloor: the floor of hell rising: the glow of the pentagram, its star, the dais with the throne and Satan asleep on it.
// rise = how many pixels lower than its final place it still is.
func hfFloor(dst *ebiten.Image, t, rise float64) {
	cx, cy := 480.0, 468.0+rise
	rx, ry := 250.0, 66.0
	// the rock round the pentagram
	filledEllipse(dst, cx, cy+8, rx+60, ry+24, rgb(0x2a0c0e))
	filledEllipse(dst, cx, cy+4, rx+36, ry+14, rgb(0x4a1812))
	// the circle of fire and the dark floor inside
	filledEllipse(dst, cx, cy, rx+8, ry+4, rgb(0xff8a20))
	filledEllipse(dst, cx, cy, rx, ry, rgb(0x240a0c))
	filledEllipse(dst, cx, cy, rx-10, ry-3, rgb(0x34100e))
	// the star: five points on the ellipse
	var px, py [5]float64
	for i := 0; i < 5; i++ {
		a := -math.Pi/2 + float64(i)*2*math.Pi/5
		px[i], py[i] = cx+math.Cos(a)*(rx-14), cy+math.Sin(a)*(ry-6)
	}
	glow := 0.6 + 0.4*math.Sin(t*6)
	col := mixc(rgb(0xd02810), rgb(0xffb838), glow)
	for i := 0; i < 5; i++ {
		hfLine(dst, px[i], py[i], px[(i+2)%5], py[(i+2)%5], 3, col)
	}
	// the dais and the throne, farther away
	ty := cy - 128
	fillRect(dst, cx-150, ty+40, 300, 22, rgb(0x2a1214))
	fillRect(dst, cx-150, ty+40, 300, 4, rgb(0x5a2418))
	fillRect(dst, cx-110, ty+18, 220, 26, rgb(0x34161a))
	fillRect(dst, cx-110, ty+18, 220, 4, rgb(0x6a2a1c))
	// the throne: tall back with two horns
	fillRect(dst, cx-52, ty-70, 104, 92, rgb(0x1c0a10))
	fillRect(dst, cx-44, ty-62, 88, 80, rgb(0x2e1018))
	for _, sg := range []float64{-1, 1} {
		for i := 0; i < 5; i++ {
			fillRect(dst, cx+sg*(46+float64(i)*3)-2, ty-70-float64(i)*10, 6, 12, rgb(0xe8dcb4))
		}
		fillRect(dst, cx+sg*60-3, ty-30, 6, 40, rgb(0x6a2a1c))
	}
	// Satan asleep on it (his sitting picture, twice as big)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-satCX, -satFeetY-2)
	op.GeoM.Scale(1.6, 1.6)
	op.GeoM.Translate(cx, ty+22)
	dst.DrawImage(satanImg(satPoseSit), op)
	// braziers on both sides of the dais
	for _, sg := range []float64{-1, 1} {
		bx := cx + sg*210
		fillRect(dst, bx-8, ty+34, 16, 26, rgb(0x2a1a18))
		hfTongue(dst, bx, ty+36, 44, t*9+sg)
	}
}

// hfLine: a staircase line w pixels thick between two points.
func hfLine(dst *ebiten.Image, x0, y0, x1, y1 float64, w float64, col color.RGBA) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0)))
	for i := 0; i <= steps; i++ {
		u := float64(i) / math.Max(1, float64(steps))
		fillRect(dst, math.Round(x0+(x1-x0)*u), math.Round(y0+(y1-y0)*u), w, w, col)
	}
}

// hfPlayer: the player tumbling down the shaft (arms and legs flailing), then on the floor after the landing.
func (g *Game) hfPlayer(dst *ebiten.Image, t float64) {
	if hellTwo() {
		g.hfPlayerN(dst, t, 0)
		return
	}
	g.hfPlayerN(dst, t, -1)
}

// hfPlayersDrawn: tests count the players the fall painted (reset by the test).
var hfPlayersDrawn int

// hfPlayerN: player i falls (-1 = the only one, in the middle); with two they fall side by side with the same timings.
func (g *Game) hfPlayerN(dst *ebiten.Image, t float64, i int) {
	cs := g.sceneHero(maxI(i, 0), false)
	if cs == nil {
		return
	}
	dx, tt := 0.0, t
	if i >= 0 {
		dx = -40 + 80*float64(i)
		tt = t + 0.35*float64(i) // a slightly different tumble
	}
	// path: drops in from above, sways from side to side, then goes down the last stretch onto the pentagram
	x := 480 + dx + 70*math.Sin(tt*1.7)*(1-hfSmooth((t-4.4)/1.6))*(1-0.4*math.Abs(dx)/40)
	y := -90 + 330*hfSmooth(t/1.5)
	s := 3.0
	if t > 4.4 {
		u := hfSmooth((t - 4.4) / (hellFallLand - 4.4))
		y = lerp(240, 424, u)
		s = lerp(3, 2, u)
	}
	ang := 0.5 * math.Sin(tt*2.4)
	anim, ph := AnimPanic, tt*9
	if t < 1.0 {
		ang = (1 - t) * 3 * math.Sin(t*5)
	}
	if t >= hellFallLand {
		anim, ph, ang, s = AnimCrouch, 0, 0, 2
		if t > hellFallLand+0.9 {
			anim = AnimIdle
		}
		y = 468
	}
	img, flip := cs.img(anim, DirDown, ph)
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(charW, 0)
	}
	op.GeoM.Translate(-charCX, -(charBase - 22)) // the pivot is his chest
	op.GeoM.Scale(s, s)
	op.GeoM.Rotate(ang)
	// a red glow on him as he falls into the fire
	k := float32(0.25 * math.Min(1, t/4))
	op.ColorScale.Scale(1+k, 1-k*0.5, 1-k*0.8, 1)
	pivotY := y - (22 * s) // so that, standing, his feet are at y
	if t < hellFallLand {
		pivotY = y
	}
	op.GeoM.Translate(math.Round(x), math.Round(pivotY))
	dst.DrawImage(img, op)
	hfPlayersDrawn++
}
