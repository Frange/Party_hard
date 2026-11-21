package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The bedroom with two beds (the two player version of the intro and of the endings): the blue one
// sleeps (or tries to) on the left, the red one on the right, with a table with the alarm clock
// between them. Same room, same window onto the neighbours' party.
// ---------------------------------------------------------------------------

const (
	bedTopY, bedBotY     = 268.0, 440.0
	bed1X0, bed1X1       = 154.0, 384.0 // the left mattress (head on the left)
	bed2X0, bed2X1       = 576.0, 806.0 // the right mattress (head on the right)
	bedSideTableX0       = 452.0
	bedSideTableX1       = 508.0
	bedSideTableTop      = 330.0
	twoBedSleeperScale   = 5.0
	twoBedCenterY        = (bedTopY + bedBotY) / 2
	bedHeadW             = 58.0
	bedHead1X, bedHead2X = bed1X0 + 8 + bedHeadW/2, bed2X1 - 8 - bedHeadW/2 // the middle of each pillow: where each head rests (bubbles, gags)
)

// twoBedsApart: the two mattresses never touch and the table fits between them.
func twoBedsApart() bool {
	return bed2X0-bed1X1 > bedSideTableX1-bedSideTableX0+40
}

func (g *Game) drawTwoBeds(dst *ebiten.Image, t float64, quiet, gold bool) {
	// ---- the table in the middle: the alarm clock and (in the intro) the two glasses
	fillRect(dst, bedSideTableX0, bedSideTableTop, bedSideTableX1-bedSideTableX0, 70, rgb(0x2e2119))
	fillRect(dst, bedSideTableX0, bedSideTableTop, bedSideTableX1-bedSideTableX0, 4, rgb(0x4a3528))
	fillRect(dst, bedSideTableX0+8, bedSideTableTop+22, 40, 16, rgb(0x14100c))
	fillRect(dst, bedSideTableX0+4, bedSideTableTop-26, 48, 18, rgb(0x0a0a0e)) // alarm clock
	clock := "3:47"
	if quiet {
		clock = "6:30"
	}
	g.drawText(dst, clock, bedSideTableX0+9, bedSideTableTop-22, rgb(0xff3030), 0.9)
	fillRect(dst, bedSideTableX0+4, bedSideTableTop+66, 6, 22, rgb(0x2a1e18))
	fillRect(dst, bedSideTableX1-10, bedSideTableTop+66, 6, 22, rgb(0x2a1e18))
	// ---- the beds
	g.drawOneBed(dst, 0)
	g.drawOneBed(dst, 1)
	// ---- the sleepers (bedsleep.go): each one in his own drawn posture, the blanket over him
	for i := 0; i < 2; i++ {
		ps := bedPoses[i]
		main, light, dark := rgb(0x3a6aa0), rgb(0x6a9ac8), rgb(0x2c5688)
		if i == 1 {
			main, light, dark = rgb(0xa03a3a), rgb(0xc86a6a), rgb(0x782c2c)
		}
		main, light, dark = blanketMain(main), blanketLight(light), blanketDark(dark) // the mode of the menu (menucase.go)
		hx := bedHead1X + 4
		if i == 1 {
			hx = bedHead2X - 4
		}
		pil := 0.0
		switch {
		case g.bedEmpty || ps.away:
			g.sleeperEmptyBed(dst, i+1, main, light, dark)
		case ps.sit > 0.4:
			g.sitterTwo(dst, i, ps.sit)
			g.sleeperSitBlanket(dst, i+1, main, light, dark)
		default:
			s := g.sleeperDraw(dst, i+1, g.sleepCtx2(i, ps), g.time, g.sceneHeroBed(i), ps, main, light, dark)
			pil = math.Max(s.pillow, ps.pillow)
		}
		if pil > 0.01 { // the pillow over the head
			pillowOverHead(dst, hx, pil)
		}
	}
	// the colours of the party on the sheets
	if !quiet {
		pc := partyColors[(int(t*2.4)+1)%len(partyColors)]
		if bedPumpOn {
			pc = partyColors[bedBeatN%len(partyColors)]
		}
		fillRect(dst, bed1X0, bedTopY, bed1X1-bed1X0, bedBotY-bedTopY, rgba(pc, 14))
		fillRect(dst, bed2X0, bedTopY, bed2X1-bed2X0, bedBotY-bedTopY, rgba(pc, 14))
	}
}

// drawOneBed paints bed i (0 = left, with the headboard on its left; 1 = right, mirrored).
func (g *Game) drawOneBed(dst *ebiten.Image, i int) {
	x0, x1 := bed1X0, bed1X1
	hb, fb := x0-14, x1 // headboard and footboard x
	pill := x0 + 8
	if i == 1 {
		x0, x1 = bed2X0, bed2X1
		hb, fb = x1, x0-12
		pill = x1 - 8 - bedHeadW
	}
	fillRect(dst, hb, 250, 14, 190, rgb(0x3a2a1e)) // headboard
	fillRect(dst, hb, 250, 14, 3, rgb(0x5a4030))
	fillRect(dst, x0, bedTopY, x1-x0, bedBotY-bedTopY, rgb(0xaab4cc)) // mattress
	fillRect(dst, x0, bedTopY, x1-x0, 6, rgb(0xc4cce0))
	fillRect(dst, x0, bedBotY-6, x1-x0, 6, rgb(0x6a7690))
	fillRect(dst, fb, 300, 12, 150, rgb(0x3a2a1e)) // footboard
	fillRect(dst, hb, bedBotY+4, 8, 18, rgb(0x2a1e18))
	fillRect(dst, fb, bedBotY+4, 8, 18, rgb(0x2a1e18))
	fillRect(dst, pill, bedTopY+10, bedHeadW, bedBotY-bedTopY-20, rgb(0xa2aabb)) // pillow
	fillRect(dst, pill, bedTopY+10, bedHeadW, 4, rgb(0xc4ccdc))
	fillRect(dst, pill, bedBotY-14, bedHeadW, 4, rgb(0x8a92a4))
}

// sleeperPlacement: where the middle of the lying sprite goes and how much it is turned, so that the HEAD
// is on the pillow and the feet point to the foot of the bed: for the first player (head on the left) the
// sprite is turned a quarter counter-clockwise (its top goes left), for the second (head on the right)
// a quarter clockwise. long is the sprite's length (its height when standing), top the empty rows over
// the head, sc the scale.
// sleeperHeadRows: how far from the first painted row (or column) the middle of the head is, in sprite pixels.
const sleeperHeadRows = 3.3

func sleeperPlacement(i int, long, top, sc float64) (cx, rot float64) {
	headC := (top + sleeperHeadRows) * sc // from the head end of the sprite to the middle of the head
	if i == 0 {
		return bedHead1X - headC + long*sc/2, -math.Pi / 2
	}
	return bedHead2X + headC - long*sc/2, math.Pi / 2
}

// spriteHeadMargin: how many empty rows (standing sprite: from the top) or columns (lying sprite: from the
// left, where the head is) there are before the character starts (cached).
var headMarginCache = map[*ebiten.Image]int{}

func spriteHeadMargin(im *ebiten.Image) int {
	if v, ok := headMarginCache[im]; ok {
		return v
	}
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	pix := make([]byte, 4*w*h)
	m := -1
	func() {
		defer func() { recover() }() // no pixels to read (not in a running game): assume a usual margin
		im.ReadPixels(pix)
		if h > w {
			for y := 0; y < h && m < 0; y++ {
				for x := 0; x < w; x++ {
					if pix[(y*w+x)*4+3] > 0 {
						m = y
						break
					}
				}
			}
			return
		}
		for x := 0; x < w && m < 0; x++ {
			for y := 0; y < h; y++ {
				if pix[(y*w+x)*4+3] > 0 {
					m = x
					break
				}
			}
		}
	}()
	if m < 0 {
		m = 8
	}
	headMarginCache[im] = m
	return m
}

// sceneHeroBed is the look used lying in bed: the player's own, or a red wash over the first one's for the second.
func (g *Game) sceneHeroBed(i int) *CharSet {
	return g.sceneHero(i, false)
}

// sitterTwo draws player i sitting up in bed (his blanket, drawn after him, hides his legs).
// sleepCtx2: who sleeper i of the two player room is (the patient one lies still on his back).
func (g *Game) sleepCtx2(i int, ps bedPose) sleepCtx {
	return sleepCtx{seed: bedSeed() + uint32(i+1)*7919, still: g.bedQuiet || ps.turn <= 0, loud: g.bedTier() == tierNormal && !g.bedQuiet}
}

func (g *Game) sitterTwo(dst *ebiten.Image, i int, sit float64) {
	cs := g.sceneHero(i, false)
	if cs == nil {
		return
	}
	x := bed1X1 - 60.0
	if i == 1 {
		x = bed2X0 + 60
	}
	y := 372 + (1-sit)*40
	g.sceneChar(dst, cs, AnimIdle, DirDown, 0, x, y, 3.6, 1, 0, 0, [3]float32{1, 1, 1})
}

// ---------------------------------------------------------------------------
// The main menu with two players: the same two beds, slid to the right so that the first headboard stays
// clear of the list of options (the list takes the left 250 px of the room).
// ---------------------------------------------------------------------------

const (
	menuBedShiftX = 114.0
	menuListRight = 252.0 // the options of the list end before this x
)

// menuBedsX returns the x range of every mattress of the room of the menu: one for one player, two (the
// beds of bedroom2p.go slid by menuBedShiftX) for two.
func menuBedsX(two bool) [][2]float64 {
	if !two {
		return [][2]float64{{334, 712}}
	}
	return [][2]float64{{bed1X0 + menuBedShiftX, bed1X1 + menuBedShiftX}, {bed2X0 + menuBedShiftX, bed2X1 + menuBedShiftX}}
}

var bedLayer *ebiten.Image // the two beds are painted here and slid onto the room

// drawTwoBedsShifted draws the beds of the two player room slid by (dx, dy).
func (g *Game) drawTwoBedsShifted(dst *ebiten.Image, t float64, quiet, gold bool, dx, dy float64) {
	if dx == 0 && dy == 0 {
		g.drawTwoBeds(dst, t, quiet, gold)
		return
	}
	if bedLayer == nil {
		bedLayer = ebiten.NewImage(screenW, screenH)
	}
	bedLayer.Clear()
	g.drawTwoBeds(bedLayer, t, quiet, gold)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(dx, dy)
	dst.DrawImage(bedLayer, op)
}

// menuBedTop is the top of the headboards of the beds in the room (y=250 before any shift).
const menuBedTop = 250.0

// menuBedShiftYFor: how far down the two beds slide so that the JUGADORES row (the longest of the list, it
// has the colour squares), at y, ends above them when it is level with the beds (DEBUG adds a row above).
func menuBedShiftYFor(rowY float64) float64 {
	return math.Max(0, rowY+30-menuBedTop)
}
