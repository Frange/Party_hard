package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// SATAN of EL INFIERNO, an original pixel-art devil: red skin, two big curved horns, glowing eyes, a pointed goatee,
// bat wings and hooves. Drawn by code, front view only (the fight turns him left or right by flipping the picture).
// Canvas satW x satH, feet on the last rows, the centre column is satCX. About 60 px tall: nearly twice a guest.
// ---------------------------------------------------------------------------

const (
	satW, satH = 52, 68
	satCX      = 26
	satFeetY   = 66
)

// the poses of the picture
const (
	satPoseIdle = iota
	satPoseWalkA
	satPoseWalkB
	satPoseWind   // an arm raised over his head: the telegraph of the blow
	satPoseStrike // the arm swung down in front of him
	satPoseSit    // on the throne
	satPoseRoar   // standing up: arms wide, mouth open
	satPoseCount
)

var (
	satRed    = hx(0xc8281c)
	satRedL   = hx(0xe84a2c)
	satRedD   = hx(0x8a1612)
	satRedDD  = hx(0x560c0e)
	satHorn   = hx(0xe8dcb4)
	satHornD  = hx(0x9a8a64)
	satGold   = hx(0xe8b830)
	satGoldD  = hx(0x9a6a18)
	satWingA  = hx(0x4a0e22)
	satWingB  = hx(0x6e1a30)
	satClaw   = hx(0x1a1012)
	satCloth  = hx(0x1c1020)
	satEyeY   = hx(0xfff060)
	satMouthD = hx(0x2a0608)
)

// tri fills a triangle.
func (b *pixBuf) tri(x0, y0, x1, y1, x2, y2 float64, c color.RGBA) {
	minX, maxX := int(math.Floor(math.Min(x0, math.Min(x1, x2)))), int(math.Ceil(math.Max(x0, math.Max(x1, x2))))
	minY, maxY := int(math.Floor(math.Min(y0, math.Min(y1, y2)))), int(math.Ceil(math.Max(y0, math.Max(y1, y2))))
	area := (x1-x0)*(y2-y0) - (x2-x0)*(y1-y0)
	if area == 0 {
		return
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := ((x1-px)*(y2-py) - (x2-px)*(y1-py)) / area
			w1 := ((x2-px)*(y0-py) - (x0-px)*(y2-py)) / area
			w2 := 1 - w0 - w1
			if w0 >= 0 && w1 >= 0 && w2 >= 0 {
				b.set(x, y, c)
			}
		}
	}
}

// limbLine: a thick limb from (x0,y0) to (x1,y1), w pixels wide, with a lit side and a shaded side.
func (b *pixBuf) limbLine(x0, y0, x1, y1, w float64, c color.RGBA) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))*2) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		b.ellipse(x0+(x1-x0)*t, y0+(y1-y0)*t, w/2, w/2, c)
	}
}

func satWing(b *pixBuf, sg float64, up bool) {
	cx := float64(satCX)
	bx, by := cx+sg*10, 27.0 // where the wing joins the back
	tipX, tipY := cx+sg*25, 3.0
	if !up {
		tipY = 9
	}
	low := by + 12
	// the membrane: three scallops between the spars
	b.tri(bx, by, tipX, tipY, cx+sg*25, 24, satWingA)
	b.tri(bx, by, cx+sg*25, 24, cx+sg*19, low, satWingA)
	b.tri(bx, by+2, cx+sg*19, low, cx+sg*11, low-3, satWingA)
	b.tri(bx, by, tipX, tipY, cx+sg*19, 16, satWingB)
	b.tri(bx, by+1, cx+sg*19, 16, cx+sg*22, 26, satWingB)
	// the bones of the wing
	b.line(int(bx), int(by), int(tipX), int(tipY), satHornD)
	b.line(int(bx), int(by), int(cx+sg*25), 24, satHornD)
	b.line(int(bx), int(by+1), int(cx+sg*19), int(low), satHornD)
	b.set(int(tipX), int(tipY)-1, satHorn)
}

func satHornPaint(b *pixBuf, sg float64) {
	cx := float64(satCX)
	pts := [][2]float64{{7, 8}, {8, 6}, {8, 4}, {9, 2}, {11, 1}, {13, 0}, {15, 0}}
	for i, p := range pts {
		x, y := cx+sg*p[0], p[1]
		w := 3.0
		if i >= 4 {
			w = 2
		}
		b.ellipse(x, y+1, w/2+0.2, 1.3, satHorn)
		b.set(int(x-sg*1), int(y)+1, satHornD) // a shaded base side
	}
	b.set(int(cx+sg*14), 0, satHorn)
	b.set(int(cx+sg*7), 9, satHornD)
}

// satHead: the face of the devil, looking at the player: slit yellow eyes under heavy brows, a wide grin with fangs,
// the pointed goatee.
func satHead(b *pixBuf, hy float64, roar, grin bool) {
	cx := float64(satCX)
	b.ellipse(cx-0.5, hy, 8.2, 8.6, satRed)
	b.ellipse(cx-3, hy-4, 3.5, 2.4, satRedL)
	// the ears
	for _, sg := range []float64{-1, 1} {
		b.tri(cx+sg*7, hy-1, cx+sg*12, hy-5, cx+sg*8, hy+3, satRed)
		b.set(int(cx+sg*9), int(hy-2), satRedD)
	}
	// the eyes: narrow glowing slits close to the nose, looking straight ahead (symmetric round the axis of the face, 2 px apart:
	// before they were 7 px apart centre to centre, now 5), under thick brows that slant down hard towards the nose (serious)
	for _, x0 := range []int{satCX - 4, satCX + 1} {
		b.rect(x0, int(hy-2), 3, 2, satEyeY) // the glowing slit
		b.set(x0+1, int(hy-1), satClaw)      // the pupil, in the middle of the eye: he looks at you
		b.rect(x0, int(hy), 3, 1, satRedDD)  // the heavy lower lid
	}
	for i := 0; i < 6; i++ { // the brows: outer end high, inner end low, two pixels thick, meeting over the nose
		by := int(hy - 7 + float64(i)*0.6)
		for _, bx := range []int{satCX - 7 + i, satCX + 6 - i} {
			b.set(bx, by, satMouthD)
			b.set(bx, by+1, satRedDD)
		}
	}
	// the nose, the hollow cheeks and the strong jaw
	b.set(satCX-1, int(hy+2), satRedD)
	b.set(satCX, int(hy+2), satRedD)
	for _, sg := range []float64{-1, 1} {
		cxs := int(cx - 0.5 + sg*6)
		for y := int(hy + 2); y <= int(hy+6); y++ {
			b.set(cxs, y, satRedD)
		}
		b.set(cxs-int(sg), int(hy+7), satRedD) // the corner of the jaw
	}
	b.rect(satCX-4, int(hy+8), 8, 1, satRedD) // the chin
	// the mouth: closed, hard and a little down-turned with two small fangs; open (roar) with only the fangs showing
	my := int(hy + 5)
	if roar {
		b.rect(satCX-4, my, 8, 3, satMouthD)
		b.set(satCX-4, my, hx(0xf8f2e0))
		b.set(satCX+3, my, hx(0xf8f2e0))
		b.set(satCX-3, my+2, hx(0xf8f2e0))
		b.set(satCX+2, my+2, hx(0xf8f2e0))
	} else {
		b.rect(satCX-4, my, 8, 1, satMouthD)
		b.set(satCX-5, my+1, satMouthD)
		b.set(satCX+4, my+1, satMouthD)
		b.set(satCX-3, my+1, hx(0xf8f2e0)) // the small fangs
		b.set(satCX+2, my+1, hx(0xf8f2e0))
	}
	// the moustache and the goatee
	b.rect(satCX-6, my-1, 2, 1, satRedDD)
	b.rect(satCX+4, my-1, 2, 1, satRedDD)
	b.tri(cx-3.5, hy+7, cx+2.5, hy+7, cx-0.5, hy+14, satRedDD)
	b.set(satCX-1, int(hy+14), satMouthD)
}

// satTorso: the broad chest with muscles and the gold amulet; top y, bottom y.
func satTorso(b *pixBuf, y0, y1 float64) {
	cx := float64(satCX)
	for y := int(y0); y <= int(y1); y++ {
		t := (float64(y) - y0) / (y1 - y0)
		half := 13 - 5*t
		b.rect(int(cx-half), y, int(2*half), 1, satRed)
		b.set(int(cx-half), y, satRedD)
		b.set(int(cx+half)-1, y, satRedD)
	}
	// pecs and abs
	b.ellipse(cx-5, y0+5, 5, 3.2, satRedL)
	b.ellipse(cx+5, y0+5, 5, 3.2, satRedL)
	b.line(satCX-10, int(y0+8), satCX-1, int(y0+8), satRedD)
	b.line(satCX+1, int(y0+8), satCX+10, int(y0+8), satRedD)
	b.line(satCX, int(y0+6), satCX, int(y1), satRedD)
	for i := 0; i < 3; i++ {
		y := int(y0 + 11 + float64(i)*3)
		b.rect(satCX-4, y, 3, 1, satRedD)
		b.rect(satCX+1, y, 3, 1, satRedD)
	}
	// the amulet: a gold chain and a small gold star
	b.set(satCX-4, int(y0+1), satGold)
	b.set(satCX-3, int(y0+2), satGold)
	b.set(satCX-2, int(y0+3), satGold)
	b.set(satCX+1, int(y0+3), satGold)
	b.set(satCX+2, int(y0+2), satGold)
	b.set(satCX+3, int(y0+1), satGold)
	b.rect(satCX-1, int(y0+4), 2, 3, satGold)
	b.set(satCX, int(y0+7), satGoldD)
}

func satHand(b *pixBuf, x, y float64) {
	b.ellipse(x, y, 2.6, 2.6, satRed)
	for i := -1; i <= 1; i++ {
		b.set(int(x)+i*2, int(y)+3, satClaw)
		b.set(int(x)+i*2, int(y)+4, satClaw)
	}
}

func satLeg(b *pixBuf, hipX float64, hipY, kneeX, kneeY, footX, footY float64) {
	b.limbLine(hipX, hipY, kneeX, kneeY, 7, satRed)
	b.limbLine(kneeX, kneeY, footX, footY, 5.5, satRed)
	b.limbLine(hipX-1.5, hipY, kneeX-1.5, kneeY, 1.5, satRedL)
	// the hoof
	b.rect(int(footX)-3, int(footY), 7, 3, satClaw)
	b.rect(int(footX)-3, int(footY)+3, 7, 1, satRedDD)
}

// genSatan paints one pose of Satan.
func genSatan(pose int) *pixBuf { return genSatanW(pose, -1) }

// genSatanW: the same with the wings forced (0 down, 1 up; -1 = what the pose says): the new Satan flaps them (hell_satan_skin.go).
func genSatanW(pose, wings int) *pixBuf {
	b := newPix(satW, satH)
	cx := float64(satCX)
	bob := 0.0
	armL := [4]float64{12, 27, 9, 47}  // shoulder x,y -> hand x,y (his right arm, the left of the picture)
	armR := [4]float64{40, 27, 43, 47} // ...and the other one
	headY := 14.0
	torsoTop := 23.0
	wingUp := true
	roar, grin := false, true
	var kneeL, footL, kneeR, footR [2]float64
	kneeL, footL = [2]float64{20, 58}, [2]float64{19, 63}
	kneeR, footR = [2]float64{32, 58}, [2]float64{33, 63}
	switch pose {
	case satPoseWalkA:
		kneeL, footL = [2]float64{20, 56}, [2]float64{19, 60}
		kneeR, footR = [2]float64{33, 58}, [2]float64{34, 63}
		bob = -1
	case satPoseWalkB:
		kneeL, footL = [2]float64{19, 58}, [2]float64{18, 63}
		kneeR, footR = [2]float64{32, 56}, [2]float64{33, 60}
		bob = -1
		wingUp = false
	case satPoseWind: // the right arm up over the head, the claws open, the body leaning back
		armR = [4]float64{40, 26, 44, 4}
		armL = [4]float64{12, 27, 8, 44}
		roar = true
		headY = 13
	case satPoseStrike: // the arm swung down in front, the whole body forward
		armR = [4]float64{40, 28, 33, 54}
		armL = [4]float64{12, 27, 8, 46}
		headY = 16
		torsoTop = 25
		bob = 1
		wingUp = false
		kneeL, footL = [2]float64{19, 58}, [2]float64{16, 63}
		kneeR, footR = [2]float64{34, 59}, [2]float64{37, 63}
	case satPoseRoar:
		armL = [4]float64{12, 25, 4, 17}
		armR = [4]float64{40, 25, 48, 17}
		roar = true
		headY = 13
	case satPoseSit:
		armL = [4]float64{12, 27, 12, 46}
		armR = [4]float64{40, 27, 40, 46}
	}
	// wings behind everything
	if wings >= 0 {
		wingUp = wings == 1
	}
	satWing(b, -1, wingUp)
	satWing(b, 1, wingUp)
	oy := bob
	if pose == satPoseSit {
		// seated: the thighs go forward over the seat, the shins hang down
		b.rect(int(cx-12), 44, 24, 8, satRedD)
		b.limbLine(cx-9, 49, cx-9, 59, 6, satRed)
		b.limbLine(cx+9, 49, cx+9, 59, 6, satRed)
		b.limbLine(cx-9, 48, cx-9, 51, 6, satRedL)
		b.limbLine(cx+9, 48, cx+9, 51, 6, satRedL)
		for _, sx := range []float64{-9, 9} {
			b.rect(int(cx+sx)-3, 60, 7, 3, satClaw)
			b.rect(int(cx+sx)-3, 63, 7, 1, satRedDD)
		}
	} else {
		satLeg(b, 21, 50+oy, kneeL[0], kneeL[1]+oy, footL[0], footL[1]+oy*0)
		satLeg(b, 31, 50+oy, kneeR[0], kneeR[1]+oy, footR[0], footR[1]+oy*0)
	}
	// the loincloth and the belt
	b.rect(int(cx-9), int(46+oy), 18, 9, satCloth)
	b.rect(int(cx-9), int(46+oy), 18, 2, satGold)
	b.set(satCX-1, int(46+oy), satGoldD)
	b.set(satCX, int(46+oy), satGoldD)
	b.tri(cx-9, 55+oy, cx+9, 55+oy, cx, 60+oy, satCloth)
	b.set(satCX, int(58+oy), satRedD)
	satTorso(b, torsoTop+oy, 46+oy)
	// the arms
	for _, a := range [][4]float64{armL, armR} {
		b.limbLine(a[0], a[1]+oy, (a[0]+a[2])/2+boolF(a[0] < cx)*-1+boolF(a[0] > cx), (a[1]+a[3])/2+oy, 6, satRed)
		b.limbLine((a[0]+a[2])/2, (a[1]+a[3])/2+oy, a[2], a[3]+oy, 5, satRed)
		b.ellipse(a[0], a[1]+oy, 4.2, 4, satRedL) // the shoulder
		satHand(b, a[2], a[3]+oy-1)
	}
	b.rect(int(cx-3), int(20+oy), 6, 4, satRedD) // the neck
	satHead(b, headY+oy, roar, grin)
	satHornPaint(b, -1)
	satHornPaint(b, 1)
	return b
}

var satImgs [satPoseCount]*ebiten.Image

// satanImg: the picture of a pose (outlined, cached).
func satanImg(pose int) *ebiten.Image {
	if pose < 0 || pose >= satPoseCount {
		pose = 0
	}
	if satImgs[pose] == nil {
		satImgs[pose] = genSatan(pose).outlinedSel(0.35).img()
	}
	return satImgs[pose]
}
