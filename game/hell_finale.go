package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE COMIC FINALE OF EL INFIERNO (v1.9.1, 30 s): after the new Satan on the throne has faded to black (hell_end.go) the light comes
// back on the throne room and Murrey floats in pushing a golden chest with a sign "Big Whoop", the prize that "is not the Big
// Whoop" (menu_murray.go). With a solemn air he opens it and out pops a beach ball and a card "NO ES ESTO": "Oops. Wrong one."
// He pulls a tiny glowing game pad out of himself ("DEBUG mode, with all my love"), floats it to the new Satan's hand and a
// conga of imps begins, with the two Satan outfits (red and purple) dancing on the dais and a wave of arms. At the end he winks
// at the camera, a flash, black. If the two skins were won just now a card tells so (hesCard).
//   - Everything is a pure function of the time t (no random state), drawn with rectangles and ellipses over a background that is
//     painted once. No dead bodies: only imps, the demon outfits and Murrey.
//   - ESC leaves at once (anim_escape.go, the progress was granted before); ENTER jumps to the next beat (hellFinaleBeats) and, in
//     the last one, ends it.
//   - Every phrase stays on screen at least its reading time (readtime.go; TestReadTimeAnimations).
// ---------------------------------------------------------------------------

const (
	hellFinaleLen   = 30.0 // the body of the finale (seconds)
	hellFinaleIn    = 1.0  // the light comes back
	hellFinaleOut   = 1.2  // the last fade to black
	hellFinaleCard  = 4.0  // the card of the new skins (only the first time)
	hellFinaleGuard = 0.4  // ENTER does nothing this long after a beat starts
)

// the moments of the story
const (
	hfChestOpen = 11.3 // the lid pops
	hfPadTake   = 16.6 // he starts to float the pad to Satan
	hfPadGive   = 18.8 // Satan takes it
	hfCongaFrom = 19.0 // the conga and the dancers come in
	hfWaveFrom  = 23.0 // the wave of arms
	hfWink      = 27.2 // he winks at the camera
	hfFlashAt   = 28.6
)

// hellFinaleCaps: what Murrey says (the speech bubble over him): from, to (seconds of the finale), Spanish / English.
var hellFinaleCaps = []struct {
	a, b float64
	s    [2]string
}{
	{2.0, 6.6, [2]string{"Disculpe, Majestad. Traigo el premio gordo.", "Pardon me, Majesty. I bring the grand prize."}},
	{7.0, 11.0, [2]string{"Ante usted... ¡el legendario \"Big Whoop\"!", "Before you... the legendary \"Big Whoop\"!"}},
	{12.2, 15.8, [2]string{"...Ups. Ese no era. Perdone.", "...Oops. Wrong one. Sorry."}},
	{16.2, 20.4, [2]string{"Toma: el modo DEBUG. Con todo mi cariño.", "Here: DEBUG mode. With all my love."}},
	{21.0, 25.6, [2]string{"¡Y ahora, conga infernal!", "And now, an infernal conga!"}},
	{26.0, 29.4, [2]string{"Shhh. No se lo cuentes a nadie.", "Shhh. Don't tell anybody."}},
}

// hellFinaleBeats: where ENTER jumps to (the start of every phrase); after the last one ENTER ends the finale.
func hellFinaleBeats() []float64 {
	var b []float64
	for _, c := range hellFinaleCaps {
		b = append(b, c.a)
	}
	return b
}

// hellFinaleCapAt: the phrase on screen at t (-1 none).
func hellFinaleCapAt(t float64) int {
	for i, c := range hellFinaleCaps {
		if t >= c.a && t < c.b {
			return i
		}
	}
	return -1
}

func init() {
	for _, c := range hellFinaleCaps {
		if _, ok := langDataEN[c.s[0]]; !ok {
			langDataEN[c.s[0]] = c.s[1]
		}
	}
	langDataEN["NO ES ESTO"] = "NOT THIS ONE"
}

// hellFinaleNext: ENTER in the finale: the time of the next beat (or the end when there is none).
func hellFinaleNext(t float64) float64 {
	for _, b := range hellFinaleBeats() {
		if b > t+0.05 {
			return b
		}
	}
	return hellFinaleLen
}

// the floor line of Murrey and the chest, the line of the conga, the throne
const (
	hfFloorY  = 470.0
	hfCongaY  = 268.0 // the feet of the imps of the conga (their heads stay clear of the dais)
	hfThroneY = 226.0 // the feet of the new Satan
	hfSatanSc = 1.4
	hfMurSc   = 2.0
	hfMurX    = 580.0 // where Murrey stays (the chest is 120 px to his left, his bubble opens to his right)
	hfBubbleB = 354.0 // the bottom of his bubble's paper (the tail hangs under it)
)

// hfMurrey: where he is at t: x of his centre and the y of his feet (a little hover).
func hfMurrey(t float64) (x, y float64) {
	x = hfMurX
	switch {
	case t < 1.6:
		x = 1060 // off the screen on the right
	case t < 5.6:
		x = 1060 + (hfMurX-1060)*hfSmooth((t-1.6)/4.0) // floats in pushing the chest
	}
	return x, hfFloorY - 6 + math.Round(math.Sin(t*2.6)*4)
}

// hfChestX: the chest goes in front of him while he pushes it, then it stays.
func hfChestX(t float64) float64 {
	mx, _ := hfMurrey(math.Min(t, 5.6))
	return mx - 120
}

// the pad: hidden in the chest until it comes out (it floats up, over to Murrey and then to the hand of Satan)
const hfPadOut = 14.6

// hfPadPos: where the pad is and whether it exists yet.
func hfPadPos(t float64) (x, y float64, ok bool) {
	cx := hfChestX(t)
	hx, hy := 480.0-40, hfThroneY-46 // Satan's hand (the sword hand, left of the picture)
	switch {
	case t < hfPadOut:
		return 0, 0, false
	case t < hfPadTake: // out of the chest and up in front of Murrey
		u := hfSmooth((t - hfPadOut) / (hfPadTake - hfPadOut))
		return cx + (hfMurX-70-cx)*u, hfFloorY - 46 - 70*u, true
	case t < hfPadGive: // to the hand of Satan, in an arc
		u := hfSmooth((t - hfPadTake) / (hfPadGive - hfPadTake))
		return (hfMurX-70)*(1-u) + hx*u, (hfFloorY-116)*(1-u) + hy*u - 34*math.Sin(u*math.Pi), true
	}
	return hx, hy + math.Round(math.Sin(t*5)*2), true
}

// hfHash: a repeatable number 0..1 for particle k.
func hfHash(k int, salt float64) float64 {
	v := math.Sin(float64(k)*12.9898+salt*78.233) * 43758.5453
	return v - math.Floor(v)
}

// ---- the picture --------------------------------------------------------------------------------------

var hfBGImg *ebiten.Image

// hfHall: the throne room, painted once: the back wall with its columns and the glowing window, the floor with its carpet.
func hfHall() *ebiten.Image {
	if hfBGImg != nil {
		return hfBGImg
	}
	img := ebiten.NewImage(screenW, screenH)
	// the back wall: dark purple-red going darker to the sides; bricks
	for y := 0.0; y < 236; y += 4 {
		k := y / 236
		fillRect(img, 0, y, screenW, 4, mixc(rgb(0x1a0510), rgb(0x3c0e14), k))
	}
	for r := 0; r < 14; r++ {
		y := float64(r) * 17
		fillRect(img, 0, y, screenW, 1, rgba(0x000000, 60))
		for x := float64(r%2) * 22; x < screenW; x += 44 {
			fillRect(img, x, y, 1, 17, rgba(0x000000, 50))
		}
	}
	// the glowing window behind the throne: a pentagram in a ring
	cx, cy := 480.0, 120.0
	for i := 0; i < 6; i++ {
		ringAt(img, cx, cy, 96-float64(i)*3, 3, alphaCol(rgb(0xff5a1c), uint8(20+i*10)))
	}
	ringAt(img, cx, cy, 90, 3, rgb(0xf06a28))
	ringAt(img, cx, cy, 70, 2, rgb(0xb83018))
	var pts [5][2]float64
	for i := range pts {
		a := -math.Pi/2 + float64(i)*2*math.Pi/5
		pts[i] = [2]float64{cx + math.Cos(a)*70, cy + math.Sin(a)*70}
	}
	for i := 0; i < 5; i++ {
		hfLine(img, pts[i][0], pts[i][1], pts[(i+2)%5][0], pts[(i+2)%5][1], 2, rgb(0xd04a20))
	}
	// the columns
	for _, x := range []float64{96, 250, 710, 864} {
		fillRect(img, x-22, 18, 44, 218, rgb(0x4a2a34))
		fillRect(img, x-22, 18, 8, 218, rgb(0x6a4450))
		fillRect(img, x+14, 18, 8, 218, rgb(0x2c1620))
		fillRect(img, x-30, 18, 60, 12, rgb(0x6a4450))
		fillRect(img, x-30, 224, 60, 12, rgb(0x6a4450))
		fillRect(img, x-22, 90, 44, 2, rgba(0x000000, 90))
		fillRect(img, x-22, 150, 44, 2, rgba(0x000000, 90))
	}
	// the floor: dark tiles in perspective bands
	for y := 236.0; y < screenH; y += 4 {
		k := (y - 236) / (screenH - 236)
		fillRect(img, 0, y, screenW, 4, mixc(rgb(0x2a0a10), rgb(0x16050a), k))
	}
	for r := 0; r < 9; r++ {
		y := 236 + math.Pow(float64(r)/9, 1.5)*304
		fillRect(img, 0, y, screenW, 1, rgba(0xff6a30, 40))
	}
	for c := -8; c <= 8; c++ {
		x0 := 480 + float64(c)*70
		for y := 236.0; y < screenH; y += 4 {
			k := (y - 236) / (screenH - 236)
			fillRect(img, 480+(x0-480)*(0.45+0.9*k), y, 1, 4, rgba(0xff6a30, 28))
		}
	}
	// the carpet from the dais to the front, with a gold border
	for y := 236.0; y < screenH; y += 4 {
		k := (y - 236) / (screenH - 236)
		hw := 54 + 120*k
		fillRect(img, 480-hw-4, y, hw*2+8, 4, rgb(0xc89a2c))
		fillRect(img, 480-hw, y, hw*2, 4, rgb(0x8a1420))
	}
	// the dais and the throne
	fillRect(img, 330, 232, 300, 16, rgb(0x5a3a44))
	fillRect(img, 330, 232, 300, 3, rgb(0x8a6470))
	fillRect(img, 354, 216, 252, 16, rgb(0x6a4450))
	fillRect(img, 354, 216, 252, 3, rgb(0x9a7480))
	fillRect(img, 438, 96, 84, 124, rgb(0x2a0c14)) // the back of the throne
	fillRect(img, 438, 96, 84, 4, rgb(0x6a2a34))
	for _, sx := range []float64{440, 462, 484, 506} { // spikes
		fillRect(img, sx, 82, 10, 14, rgb(0x2a0c14))
		fillRect(img, sx+3, 74, 4, 8, rgb(0x2a0c14))
	}
	fillRect(img, 426, 150, 14, 70, rgb(0x3a1420)) // the arms
	fillRect(img, 520, 150, 14, 70, rgb(0x3a1420))
	hfBGImg = img
	return img
}

// ---- the actors ---------------------------------------------------------------------------------------

var hfConfetti = []color.RGBA{rgb(0xff4060), rgb(0xffd040), rgb(0x40d0ff), rgb(0x60e060), rgb(0xff80f0), rgb(0xffffff)}

// hfChest: the golden chest with its lid (k: how far the lid is open, 0..1) centred at cx, standing on y.
func hfChest(dst *ebiten.Image, cx, y, k float64) {
	wood, woodD, gold, goldD := rgb(0x8a521e), rgb(0x5a3410), rgb(0xf0c840), rgb(0xa8801c)
	x := math.Round(cx)
	fillRect(dst, x-30, y+1, 60, 3, rgba(0x000000, 90)) // the shadow
	fillRect(dst, x-32, y-30, 64, 30, wood)
	fillRect(dst, x-32, y-6, 64, 6, woodD)
	for _, bx := range []float64{-32, -12, 8, 28} { // the gold bands
		fillRect(dst, x+bx, y-30, 4, 30, gold)
		fillRect(dst, x+bx+3, y-30, 1, 30, goldD)
	}
	fillRect(dst, x-5, y-26, 10, 12, gold) // the lock
	fillRect(dst, x-2, y-22, 4, 5, goldD)
	if k > 0 { // the open mouth: dark inside, the lid up and thin (seen from the front)
		fillRect(dst, x-30, y-34, 60, 6, rgb(0x1a0a06))
	}
	lh := 14 - 8*k
	ly := y - 44 - 24*k
	fillRect(dst, x-34, ly, 68, lh, wood)
	fillRect(dst, x-34, ly, 68, 3, gold)
	fillRect(dst, x-34, ly+lh-2, 68, 2, woodD)
	for _, bx := range []float64{-32, -12, 8, 28} {
		fillRect(dst, x+bx, ly, 4, lh, gold)
	}
}

// hfBall: the beach ball (squash: 1 inflated ... 0.15 flat) centred at x, with its centre y.
func hfBall(dst *ebiten.Image, x, y, r, squash float64) {
	pal := []color.RGBA{rgb(0xff4060), rgb(0xffffff), rgb(0xffd040), rgb(0xffffff), rgb(0x40a0ff)}
	for dx := -r; dx <= r; dx++ {
		h := math.Sqrt(r*r-dx*dx) * squash
		c := pal[int((dx+r)/(2*r+0.01)*float64(len(pal)))%len(pal)]
		fillRect(dst, math.Round(x+dx), math.Round(y-h), 1, math.Max(1, math.Round(2*h)), c)
	}
	fillRect(dst, math.Round(x-r*0.5), math.Round(y-r*0.6*squash), 4, 2, rgba(0xffffff, 200)) // the glint
}

// hfPad: the tiny game pad with its glow.
func hfPad(dst *ebiten.Image, x, y, t float64) {
	x, y = math.Round(x), math.Round(y)
	pulse := 0.5 + 0.5*math.Sin(t*7)
	for i := 0; i < 4; i++ {
		filledEllipse(dst, x, y, 34-float64(i)*6+pulse*4, 24-float64(i)*4+pulse*3, alphaCol(rgb(0xffe070), uint8(24+i*14)))
	}
	fillRect(dst, x-20, y-9, 40, 18, rgb(0x2a2c3a))
	fillRect(dst, x-20, y-9, 40, 2, rgb(0x5a5e78))
	fillRect(dst, x-18, y-7, 4, 12, rgb(0x2a2c3a))
	fillRect(dst, x-13, y-3, 12, 4, rgb(0xe8e8f0)) // the D-pad
	fillRect(dst, x-9, y-7, 4, 12, rgb(0xe8e8f0))
	fillRect(dst, x+6, y-5, 5, 5, rgb(0xff4060)) // the buttons
	fillRect(dst, x+13, y-1, 5, 5, rgb(0x60e060))
	fillRect(dst, x+9, y+3, 5, 5, rgb(0x40a0ff))
}

// hfImp: a small imp (the demons of the conga). feet at (x, y); u = 3 px per unit; ph: the step; up: arms raised (the wave).
func hfImp(dst *ebiten.Image, x, y float64, ph float64, up bool, body color.RGBA) {
	const u = 3.0
	x, y = math.Round(x), math.Round(y)
	dark := shade(body, 0.6)
	step := math.Floor(math.Sin(ph*2) * 1.5)
	fillRect(dst, x-3*u, y+1, 6*u, 2, rgba(0x000000, 80))
	fillRect(dst, x-2*u, y-3*u+step, 2*u, 3*u-step, dark) // legs
	fillRect(dst, x, y-3*u-step, 2*u, 3*u+step, dark)
	fillRect(dst, x-3*u, y-9*u, 6*u, 6*u, body) // body
	fillRect(dst, x-3*u, y-5*u, 6*u, u, dark)   // belt
	fillRect(dst, x+3*u, y-4*u, 2*u, u, dark)   // tail...
	fillRect(dst, x+4*u, y-5*u, u, u, dark)     // ...with its point
	if up {                                     // the arms up for the wave
		fillRect(dst, x-5*u, y-13*u, 2*u, 6*u, body)
		fillRect(dst, x+3*u, y-13*u, 2*u, 6*u, body)
	} else { // the arms out to the shoulders of the neighbours (the conga)
		fillRect(dst, x-6*u, y-8*u, 4*u, 2*u, body)
		fillRect(dst, x+2*u, y-8*u, 4*u, 2*u, body)
	}
	fillRect(dst, x-3*u, y-14*u, 6*u, 5*u, body)        // head
	fillRect(dst, x-3*u, y-16*u, u, 2*u, rgb(0xf4e8c0)) // horns
	fillRect(dst, x+2*u, y-16*u, u, 2*u, rgb(0xf4e8c0))
	fillRect(dst, x-2*u, y-12*u, u, u, rgb(0xfff060)) // eyes
	fillRect(dst, x+u, y-12*u, u, u, rgb(0xfff060))
	fillRect(dst, x-u, y-10*u, 2*u, u, rgb(0x2a0a08)) // mouth
}

// hfSparkle: a four-point star.
func hfSparkle(dst *ebiten.Image, x, y, r float64) {
	x, y = math.Round(x), math.Round(y)
	fillRect(dst, x-r, y-1, 2*r, 2, rgb(0xffffff))
	fillRect(dst, x-1, y-r, 2, 2*r, rgb(0xffffff))
	fillRect(dst, x-r/2, y-r/2, r, r, alphaCol(rgb(0xfff0a0), 200))
}

// hfBubble: the paper with the tail at tx (the tail points down at his head).
func hfBubble(dst *ebiten.Image, bx, by, bw, bh, tx float64) {
	ink, paper := rgb(0x0a0a0c), rgb(0xf6f2e6)
	fillRect(dst, bx-2, by-2, bw+4, bh+4, ink)
	fillRect(dst, bx, by, bw, bh, paper)
	for r := 0.0; r < finBubTail; r++ {
		w := finBubTail - r
		x0 := tx - math.Floor(r/2)
		fillRect(dst, x0-2, by+bh+r, w+4, 1, ink)
		fillRect(dst, x0, by+bh+r, w, 1, paper)
	}
}

// drawHellFinale: the whole picture at time t of the finale (0..hellFinaleLen). Pure but for the flames' own flicker.
func (g *Game) drawHellFinale(dst *ebiten.Image, t float64) {
	dst.DrawImage(hfHall(), nil)
	for _, x := range []float64{96, 250, 710, 864} { // the torches of the columns
		g.hellFlame(dst, x, 100, 12, x*0.013)
	}
	// glow of the window behind the throne
	k := 0.5 + 0.5*math.Sin(t*2)
	filledEllipse(dst, 480, 150, 120, 80, alphaCol(rgb(0xff5a1c), uint8(18+14*k)))
	// the new Satan on the throne
	flap := int(t*2.4)%2 == 0
	satX, satY := 480.0, hfThroneY+math.Round(math.Sin(t*4)*boolF(t >= hfCongaFrom)*2)
	sc := hfSatanSc
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-satCX, -satFeetY-2)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(satX, satY)
	dst.DrawImage(newSatanImg(0, satPoseSit, flap), op)
	g.hellFlame(dst, math.Round(satX+15.5*sc), satY-66*sc, 12, 0.4)
	for _, sg := range []float64{-1, 1} {
		g.hellFlame(dst, math.Round(satX+sg*13*sc), satY-69*sc, 6, 1.1+sg)
	}
	// the two outfits dance on the dais: the red one (player 1) and the purple one (player 2), mirrored
	if t >= hfCongaFrom {
		u := hfSmooth((t - hfCongaFrom) / 0.5)
		beat := (t - hfCongaFrom) / 0.5
		for i, v := range []int{0, 1} {
			sg := float64(1 - 2*i)
			bx := 480 - sg*128
			pose := satPoseIdle
			if int(beat)%2 == 1 {
				pose = satPoseRoar
			}
			hop := math.Abs(math.Sin(beat*math.Pi)) * 14
			s := 1.2 * u
			o := &ebiten.DrawImageOptions{}
			o.GeoM.Translate(-satCX, -satFeetY-2)
			flip := sg
			if int(beat/2)%2 == 1 {
				flip = -sg
			}
			o.GeoM.Scale(s*flip, s)
			o.GeoM.Translate(bx, hfThroneY+4-hop)
			dst.DrawImage(newSatanImg(v, pose, int(beat)%2 == 0), o)
		}
	}
	// the conga: a line of imps going round, hopping, with the wave of arms later
	if t >= hfCongaFrom {
		pal := []color.RGBA{rgb(0xd8381c), rgb(0xa82418), rgb(0xe86a20), rgb(0x8a2a5a), rgb(0xc02a30)}
		for i := 0; i < 9; i++ {
			x := math.Mod((t-hfCongaFrom)*120-float64(i)*54+1300*4, 1300) - 170
			y := hfCongaY + math.Round(math.Sin(x*0.03+t*3)*8) - math.Round(math.Abs(math.Sin(t*8+float64(i)))*6)
			up := t >= hfWaveFrom && math.Sin(t*4-float64(i)*0.8) > 0.2
			hfImp(dst, x, y, t*8+float64(i), up, pal[i%len(pal)])
		}
	}
	// the chest, its sign, the ball and the card
	cx := hfChestX(t)
	ok := 0.0
	if t > hfChestOpen {
		ok = hfSmooth((t - hfChestOpen) / 0.3)
	}
	chestGone := t > 17.4 // after the gag it slides off to the left
	if chestGone {
		cx -= (t - 17.4) * 260
	}
	if cx > -80 {
		if t >= 5.6 && !chestGone { // the sign next to the chest: "Big Whoop"
			sx := cx - 112
			fillRect(dst, sx-2, hfFloorY-62, 4, 62, rgb(0x5a3410))
			fillRect(dst, sx-67, hfFloorY-96, 134, 36, rgb(0xf0c840))
			fillRect(dst, sx-64, hfFloorY-93, 128, 30, rgb(0x2a1608))
			g.drawTextC(dst, "Big Whoop", sx, hfFloorY-87, rgb(0xffe070), 2)
		}
		hfChest(dst, cx, hfFloorY, ok)
	}
	if t > hfChestOpen+0.6 && t < 16.2 { // the card on a stick: NO ES ESTO
		u := hfSmooth((t - hfChestOpen - 0.6) / 0.5)
		if t > 15.6 {
			u = 1 - hfSmooth((t-15.6)/0.6)
		}
		cy := hfFloorY - 44 - 62*u + math.Round(math.Sin(t*5)*2)
		fillRect(dst, cx-2, cy, 4, 62*u+10, rgb(0x5a3410))
		fillRect(dst, cx-70, cy-30, 140, 30, rgb(0xf6f2e6))
		fillRect(dst, cx-70, cy-30, 140, 2, rgb(0x0a0a0c))
		fillRect(dst, cx-70, cy-2, 140, 2, rgb(0x0a0a0c))
		fillRect(dst, cx-70, cy-30, 2, 30, rgb(0x0a0a0c))
		fillRect(dst, cx+68, cy-30, 2, 30, rgb(0x0a0a0c))
		g.drawInkText(dst, tr("NO ES ESTO"), cx-60, cy-24, rgb(0xc01820), 2)
	}
	if u := t - hfChestOpen; u > 0 && u < 3.4 { // the ball: pops out, floats, then (squeak) goes flat
		bx, by, sq := cx+math.Sin(u*1.7)*10, hfFloorY-44-160*hfSmooth(math.Min(1, u/1.1))+math.Round(math.Sin(u*3)*3), 1.0
		if u > 3.0 {
			sq = math.Max(0.15, 1-(u-3.0)/0.4*0.85)
		}
		hfBall(dst, bx, by, 20, sq)
	}
	// confetti: a burst from the chest, then a shower while the conga goes on
	if u := t - hfChestOpen; u > 0 && u < 4 {
		for i := 0; i < 80; i++ {
			vx, vy := (hfHash(i, 1)-0.5)*300, -(150 + hfHash(i, 2)*260)
			x := cx + vx*u + math.Sin(u*6+float64(i))*8
			y := hfFloorY - 40 + vy*u + 140*u*u
			if y < screenH && y > -10 {
				fillRect(dst, math.Round(x), math.Round(y), 4, 3, hfConfetti[i%len(hfConfetti)])
			}
		}
	}
	if t >= hfCongaFrom && t < hfFlashAt {
		for i := 0; i < 50; i++ {
			x := hfHash(i, 3)*screenW + math.Sin(t*2+float64(i))*10
			y := math.Mod((t-hfCongaFrom)*80+hfHash(i, 4)*600, 600) - 30
			fillRect(dst, math.Round(x), math.Round(y), 4, 3, hfConfetti[(i*7)%len(hfConfetti)])
		}
	}
	// the pad
	if px, py, ok := hfPadPos(t); ok {
		hfPad(dst, px, py, t)
	}
	g.drawHellFinaleMurrey(dst, t)
	// the flash of the dancers' entrance and the final fade
	if u := t - hfCongaFrom; u >= 0 && u < 0.3 {
		fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0xfff0c0), uint8(120*(1-u/0.3))))
	}
	if t < hellFinaleIn {
		fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0x000000), uint8(255*(1-t/hellFinaleIn))))
	}
	if u := t - hfFlashAt; u >= 0 {
		fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0xffffff), uint8(255*math.Max(0, 1-u/0.35))))
	}
	if u := t - (hellFinaleLen - hellFinaleOut); u >= 0 {
		fillRect(dst, 0, 0, screenW, screenH, alphaCol(rgb(0x000000), uint8(255*math.Min(1, u/hellFinaleOut))))
	}
}

// drawHellFinaleMurrey: Murrey and his bubble.
func (g *Game) drawHellFinaleMurrey(dst *ebiten.Image, t float64) {
	if g.as == nil {
		return
	}
	imgs := g.as.props["murray"]
	mx, my := hfMurrey(t)
	ci := hellFinaleCapAt(t)
	line, open := "", false
	if ci >= 0 {
		line = tr(hellFinaleCaps[ci].s[0])
	}
	var lines []string
	vis := 0
	if ci >= 0 {
		lines = g.finBubbleLines(hellFinaleCaps[ci].s[0])
		vis, open = finTypeAt(t-hellFinaleCaps[ci].a, joinSpace(lines))
	}
	_ = line
	if len(imgs) > 0 {
		fr := finMurrayFrame(imgs[0], 0)
		if open && len(imgs) >= 3 {
			fr = finMurrayFrame(imgs[2], 2)
		}
		op := &ebiten.DrawImageOptions{}
		face := 1.0 // the sprite looks left: no mirror while he looks at the chest
		if t >= hfWink-0.2 {
			face = -1 // at the end he turns to the camera
		}
		op.GeoM.Scale(face*hfMurSc, hfMurSc)
		op.GeoM.Translate(math.Round(mx-face*fr.ox*hfMurSc), math.Round(my-fr.oy*hfMurSc))
		fillRect(dst, mx-30, hfFloorY+2, 60, 4, rgba(0x000000, 70))
		dst.DrawImage(fr.img, op)
		if t >= hfWink && t < hfWink+1.4 && int((t-hfWink)*10)%2 == 0 { // the wink: a sparkle
			hfSparkle(dst, mx+30, my-fr.oy*hfMurSc+30, 9)
		}
	}
	if ci < 0 {
		return
	}
	w := 0.0
	for _, l := range lines {
		w = math.Max(w, g.textW(l, finBubScale))
	}
	bw, bh := math.Ceil(w)+2*finBubPad, float64(len(lines)-1)*finBubLH+2*finBubPad+24
	bx := math.Min(hfMurX-22, screenW-16-bw-2)
	if t < 5.6 { // while he floats in, the bubble follows him
		bx = math.Max(16, math.Min(bx, mx-22))
	}
	by := hfBubbleB - bh
	hfBubble(dst, bx, by, bw, bh, math.Max(bx+10, math.Min(mx-10, bx+bw-24)))
	rest := vis
	for i, l := range lines {
		rs := []rune(l)
		n := minI(rest, len(rs))
		rest -= n + 1
		if n <= 0 {
			break
		}
		g.drawInkText(dst, string(rs[:n]), bx+finBubPad, by+finBubPad-4+float64(i)*finBubLH, rgb(0x0a0a0c), finBubScale)
	}
}

func joinSpace(l []string) string {
	s := ""
	for i, x := range l {
		if i > 0 {
			s += " "
		}
		s += x
	}
	return s
}

// hellFinaleSounds: the sound effects of the finale, each once (a jump with ENTER plays the ones it skipped over, never twice).
func (g *Game) hellFinaleSounds(e *hellEnd) {
	if e.did == nil {
		e.did = map[string]bool{}
	}
	for _, c := range []struct {
		key  string
		at   float64
		name string
	}{
		{"in", 1.6, "hype"}, {"drum", hfChestOpen - 1.2, "thud"}, {"drum2", hfChestOpen - 0.6, "thud"}, {"open", hfChestOpen, "boing"},
		{"pop", hfChestOpen + 0.05, "clap"}, {"squeak", 14.3, "squeak"}, {"pad", hfPadGive, "charge"}, {"conga", hfCongaFrom, "win"},
		{"wink", hfWink, "ring"}, {"flash", hfFlashAt, "boom"},
	} {
		if e.t >= c.at && !e.did[c.key] {
			e.did[c.key] = true
			g.snd.Play(c.name)
		}
	}
}

// hellFinaleFrozen: capture flag -hellfinale: the party of hell starts and, a moment after, the finale shows frozen at this time
// (a value of 100 s or more shows the card of the skins). Progress frozen.
func (g *Game) hellFinaleFrozen(t float64) {
	progressFrozen = true
	hellForceListed = true
	hellDbgPending, hellDbgFinaleAt = 5, t
	g.startHell()
}
