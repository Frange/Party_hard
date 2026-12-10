package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The map of EL INFIERNO (960x540, one fixed screen like the island): cracked red earth, two rivers of lava, the dais
// with Satan's throne at the top, a pentagram in the middle, four braziers, cages with prisoners, stakes with skulls and
// torches with skulls on the back wall. The whole background is painted by code (paintHell, once); the flames and the
// bubbling lava are animated on top (hell_draw.go). Everything solid is a WallVoid (nobody walks on lava or bars).
// ---------------------------------------------------------------------------

var (
	hellFloor   = Rect{16, 70, 928, 456}  // where the ground is (outside: the rock of the walls)
	hellDais    = Rect{336, 70, 288, 82}  // the platform of the throne
	hellThrone  = Rect{444, 82, 72, 36}   // the throne itself (solid); Satan sits in front of it
	hellSeat    = Vec{480, 124}           // the feet of Satan on his throne
	hellSeat2   = Vec{532, 124}           // the feet of Satanasa on the pink throne (only with two players)
	hellThrone2 = Rect{496, 82, 72, 36}   // the pink throne (solid, only with two players)
	hellRiverA  = Rect{16, 252, 296, 40}  // lava, left
	hellRiverB  = Rect{664, 308, 280, 40} // lava, right
	hellPool    = Rect{40, 436, 118, 60}  // the lava pool, bottom left
	hellPentC   = Vec{500, 372}           // the pentagram
	hellPentR   = 78.0
	hellCarpetX = 464.0
)

// hellCages: the iron cages against the back wall (solid).
var hellCages = []Rect{{52, 76, 36, 46}, {108, 76, 36, 46}, {816, 76, 36, 46}, {872, 76, 36, 46}}

// hellBraziers: the fires on stands (solid bases; the flames are drawn on top).
var hellBraziers = []Vec{{412, 304}, {588, 304}, {412, 440}, {588, 440}, {418, 150}, {582, 150}}

// hellTorches: torches with a skull on the back wall (not solid).
var hellTorches = []Vec{{190, 56}, {290, 56}, {670, 56}, {770, 56}, {392, 56}, {608, 56}}

// hellStakes: the clusters of stakes (x of the first, y of the feet, count, spacing); solid bases.
var hellStakes = []struct {
	x, y   float64
	n      int
	dx, dy float64
}{
	{196, 452, 5, 13, -2}, {742, 468, 5, 13, 2}, {32, 340, 3, 0, 15}, {906, 392, 4, 0, 14},
}

// hellLava: every lava rect (rivers and pool).
func hellLava() []Rect { return []Rect{hellRiverA, hellRiverB, hellPool} }

func hellShape(x, y, g float64) bool {
	return x >= hellFloor.X-g && x <= hellFloor.X+hellFloor.W+g && y >= hellFloor.Y-g && y <= hellFloor.Y+hellFloor.H+g
}

var hellBGCache, hellBG2Cache *ebiten.Image

// hellSeatRed: the feet of Satan: the centre of the room alone, 52 px left of it with two players (the pair of thrones is then
// centred on x=480: red at 428, pink at 532). hellThroneRed is his throne solid.
func hellSeatRed() Vec {
	if hellTwo() {
		return Vec{hellSeat.X - hellTwinShift, hellSeat.Y}
	}
	return hellSeat
}

func hellThroneRed() Rect {
	r := hellThrone
	if hellTwo() {
		r.X -= hellTwinShift
	}
	return r
}

const hellTwinShift = 52.0 // each throne of the pair stands this far from the middle of the room

// hellTwo: is this hell for two players? Then it has two thrones: the red one (Satan) and a pink one (Satanasa), hell_2p.go.
func hellTwo() bool { return dbgTwoPlayers || twoPlayerMode }

func hellBG() *ebiten.Image {
	if hellTwo() {
		if hellBG2Cache == nil {
			hellBG2Cache = paintHellN(true).img()
		}
		return hellBG2Cache
	}
	if hellBGCache == nil {
		hellBGCache = paintHell().img()
	}
	return hellBGCache
}

// hellLevel builds the party. It is a fresh LevelDef on every call.
func hellLevel() *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: "EL INFIERNO", Intro: "El infierno: demonios, huesos y lava. Y en el trono, alguien que no te quiere nada bien.",
		W: 960, H: 540, Sky: "none", Police: "none", Day: true, Tint: color.RGBA{120, 18, 0, 22},
		Start:   Vec{480, 484},
		CarFrom: Vec{1040, 520}, CarTo: Vec{478, 520}, ParkX0: 270, ParkX1: 478,
		Guests: 26, CellSize: 14,
		PaintBG: hellBG,
	}
	for _, r := range hellLava() {
		d.Walls = append(d.Walls, Wall{r, WallVoid})
	}
	d.Walls = append(d.Walls, Wall{hellThroneRed(), WallVoid})
	if hellTwo() {
		d.Walls = append(d.Walls, Wall{hellThrone2, WallVoid})
	}
	for _, c := range hellCages {
		d.Walls = append(d.Walls, Wall{c, WallVoid})
	}
	for _, b := range hellBraziers {
		d.Walls = append(d.Walls, Wall{R(b.X-6, b.Y-6, 12, 8), WallVoid})
	}
	for _, s := range hellStakes {
		for i := 0; i < s.n; i++ {
			x, y := s.x+float64(i)*s.dx, s.y+float64(i)*s.dy
			d.Walls = append(d.Walls, Wall{R(x-3, y-5, 7, 5), WallVoid})
		}
	}
	d.Roam = []Rect{
		R(30, 164, 280, 76), R(330, 160, 300, 100), R(650, 164, 280, 130),
		R(30, 300, 250, 120), R(250, 300, 150, 120), R(330, 450, 300, 60), R(680, 352, 240, 50), R(240, 466, 110, 50),
	}
	d.Shape = hellShape
	d.Walls = append(d.Walls, voidWalls(hellShape, d.W, d.H)...)
	return d
}

// ---- painting ------------------------------------------------------------------------------------------------

func hmix(a, b color.RGBA, t float64) color.RGBA { return mixc(a, b, math.Max(0, math.Min(1, t))) }

func paintHell() *pixBuf { return paintHellN(false) }

// hellPaintTwo: paintHellN is painting the hell of two players (hellBusy keeps the decor off the second throne too).
var hellPaintTwo bool

// paintHellN: the painted hell; two = with the pink throne beside the red one.
func paintHellN(two bool) *pixBuf {
	hellPaintTwo = two
	defer func() { hellPaintTwo = false }()
	b := newPix(screenW, screenH)
	// ---- the ground and the walls
	for y := 0; y < screenH; y++ {
		for x := 0; x < screenW; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			if !hellFloor.Has(fx, fy) {
				b.set(x, y, hellRock(x, y))
				continue
			}
			b.set(x, y, hellEarth(x, y))
		}
	}
	rng := rand.New(rand.NewSource(666))
	hellWall(b, rng)
	hellDaisPaint(b)
	hellCarpet(b)
	hellPentagram(b)
	for _, r := range hellLava() {
		hellLavaPaint(b, r)
	}
	for _, s := range hellStakes {
		for i := 0; i < s.n; i++ {
			hellStake(b, int(s.x+float64(i)*s.dx), int(s.y+float64(i)*s.dy), i, rng)
		}
	}
	for i, c := range hellCages {
		hellCage(b, c, i)
	}
	for _, br := range hellBraziers {
		hellBrazier(b, int(br.X), int(br.Y))
	}
	for _, t := range hellTorches {
		hellTorch(b, int(t.X), int(t.Y))
	}
	if two {
		hellThronePaint(b, int(hellSeat.X-hellTwinShift))
	} else {
		hellThronePaint(b, int(hellSeat.X))
	}
	if two {
		hellThronePaintPink(b, int(hellSeat2.X))
	}
	// bones and skulls scattered on the open ground
	for i := 0; i < 46; i++ {
		x, y := 30+rng.Float64()*900, 160+rng.Float64()*350
		if hellBusy(x, y, 10) {
			continue
		}
		if rng.Intn(3) == 0 {
			hellSkull(b, int(x), int(y))
		} else {
			hellBoneAt(b, int(x), int(y), rng.Intn(2) == 0)
		}
	}
	// blood dripping down the back wall (SANGRE: NO, blood_switch.go: the dice are thrown the same, nothing is painted)
	for x := 18; x < 942; x += 3 + rng.Intn(9) {
		l := 3 + rng.Intn(10)
		if rng.Intn(5) == 0 {
			l += 8
		}
		for y := 0; y < l && bloodOn(); y++ {
			c := rgb(0x7a0810)
			if y == l-1 {
				c = rgb(0xa8101a)
			}
			b.set(x, int(hellFloor.Y)+y, c)
		}
	}
	// the glow of the lava on the ground around it and a dark vignette on the edges
	for y := 0; y < screenH; y++ {
		for x := 0; x < screenW; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			if !hellFloor.Has(fx, fy) {
				continue
			}
			k := 1.0
			if l := hellNearLava(fx, fy); l < 26 {
				i := (y*b.w + x) * 4
				t := (26 - l) / 26 * 0.35
				b.p[i] = uint8(math.Min(255, float64(b.p[i])*(1+t)+t*60))
				b.p[i+1] = uint8(math.Min(255, float64(b.p[i+1])*(1+t*0.5)+t*14))
			}
			ed := math.Min(math.Min(fx-hellFloor.X, hellFloor.X+hellFloor.W-fx), math.Min(fy-hellFloor.Y, hellFloor.Y+hellFloor.H-fy))
			if ed < 34 {
				k = 0.62 + 0.38*ed/34
			}
			if k < 1 {
				i := (y*b.w + x) * 4
				b.p[i], b.p[i+1], b.p[i+2] = uint8(float64(b.p[i])*k), uint8(float64(b.p[i+1])*k), uint8(float64(b.p[i+2])*k)
			}
		}
	}
	return b
}

func hellNearLava(x, y float64) float64 {
	best := 1e9
	for _, r := range hellLava() {
		dx := math.Max(math.Max(r.X-x, 0), x-(r.X+r.W))
		dy := math.Max(math.Max(r.Y-y, 0), y-(r.Y+r.H))
		best = math.Min(best, math.Hypot(dx, dy))
	}
	return best
}

// hellBusy: is this spot taken by something solid (or the dais, the pentagram...)? (decor keeps off)
func hellBusy(x, y, m float64) bool {
	for _, r := range hellLava() {
		if r.Grow(m).Has(x, y) {
			return true
		}
	}
	if hellDais.Grow(m).Has(x, y) || (hellThrone.Grow(m).Has(x, y) && !hellPaintTwo) || (hellPaintTwo && (hellThrone2.Grow(m).Has(x, y) || (Rect{hellThrone.X - hellTwinShift, hellThrone.Y, hellThrone.W, hellThrone.H}).Grow(m).Has(x, y))) {
		return true
	}
	if math.Hypot(x-hellPentC.X, y-hellPentC.Y) < hellPentR+m {
		return true
	}
	for _, c := range hellCages {
		if c.Grow(m).Has(x, y) {
			return true
		}
	}
	for _, br := range hellBraziers {
		if math.Hypot(x-br.X, y-br.Y) < m+8 {
			return true
		}
	}
	for _, s := range hellStakes {
		for i := 0; i < s.n; i++ {
			if math.Hypot(x-(s.x+float64(i)*s.dx), y-(s.y+float64(i)*s.dy)) < m+6 {
				return true
			}
		}
	}
	return false
}

func hellRock(x, y int) color.RGBA {
	n := jpNoise(float64(x), float64(y), 9, 31)
	c := hmix(rgb(0x1a0a10), rgb(0x34161c), n)
	if (x/12+(y/10)%2*6)%12 == 0 || y%10 == 0 { // rough bricks
		c = shade(c, 0.7)
	}
	return c
}

func hellEarth(x, y int) color.RGBA {
	fx, fy := float64(x), float64(y)
	n := jpNoise(fx, fy, 14, 7)*0.6 + jpNoise(fx, fy, 5, 11)*0.4
	c := hmix(rgb(0x6a2016), rgb(0x9a3a22), n)
	if jpHash(x, y, 3) < 0.07 {
		c = shade(c, 0.86)
	}
	// the cracks: thin dark lines where a noise crosses its middle (only in some patches), some of them glowing from below
	cr := math.Abs(jpNoise(fx, fy, 38, 19) - 0.5)
	patch := jpNoise(fx+50, fy+30, 90, 27)
	if patch > 0.46 && cr < 0.0075 {
		c = rgb(0x26080a)
		if jpNoise(fx, fy, 60, 5) > 0.6 {
			c = rgb(0xe8601c)
			if jpHash(x, y, 8) < 0.4 {
				c = rgb(0xffa030)
			}
		}
	} else if patch > 0.46 && cr < 0.014 {
		c = shade(c, 0.78)
	}
	return c
}

// hellWall: the back wall of rock with its pointed battlements, over the top 70 rows.
func hellWall(b *pixBuf, rng *rand.Rand) {
	for y := 30; y < int(hellFloor.Y); y++ {
		for x := 0; x < screenW; x++ {
			c := hellRock(x, y)
			if y > int(hellFloor.Y)-4 {
				c = shade(c, 0.6+0.1*float64(int(hellFloor.Y)-y))
			}
			b.set(x, y, c)
		}
	}
	for y := 0; y < 30; y++ {
		for x := 0; x < screenW; x++ {
			b.set(x, y, rgb(0x0e0408))
		}
	}
	// jagged rock teeth on the top edge of the wall
	for x := 0; x < screenW; x += 6 {
		h := 4 + rng.Intn(12)
		b.tri(float64(x), 30, float64(x+6), 30, float64(x+3), float64(30-h), hellRock(x, 20))
	}
}

func hellDaisPaint(b *pixBuf) {
	r := hellDais
	stone, stoneL, stoneD := rgb(0x3e2630), rgb(0x56343c), rgb(0x24121a)
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := hmix(stone, stoneL, jpNoise(float64(x), float64(y), 6, 2))
			if (x-int(r.X))%24 == 0 || (y-int(r.Y))%16 == 0 {
				c = stoneD
			}
			b.set(x, y, c)
		}
	}
	// the three steps at the front
	for i := 0; i < 3; i++ {
		y := int(r.Y+r.H) - 7 + i*0
		_ = y
	}
	for i, c := range []uint32{0x4a2c36, 0x3a2028, 0x2c161e} {
		b.rect(int(r.X)-i*6, int(r.Y+r.H)-6+i*2, int(r.W)+i*12, 4, rgb(c))
		b.rect(int(r.X)-i*6, int(r.Y+r.H)-6+i*2, int(r.W)+i*12, 1, rgb(0x6a4448))
	}
	// gold edge of the dais
	b.rect(int(r.X), int(r.Y), int(r.W), 2, rgb(0x9a6a18))
	// a pentagram engraved under the throne
	hellRing(b, 480, 128, 22, rgb(0x7a1a1a), 2)
}

func hellCarpet(b *pixBuf) {
	x0 := int(hellCarpetX)
	for y := int(hellDais.Y + hellDais.H - 8); y < 262; y++ {
		for x := x0; x < x0+32; x++ {
			c := rgb(0x8a0e18)
			if x == x0 || x == x0+31 {
				c = rgb(0xc8921e)
			} else if x == x0+2 || x == x0+29 {
				c = rgb(0x5a0810)
			}
			if (y/8)%2 == 0 && x > x0+4 && x < x0+27 && (x+y)%9 == 0 {
				c = rgb(0xb8202a)
			}
			if b.get(x, y).A != 0 {
				b.set(x, y, c)
			}
		}
	}
}

func hellRing(b *pixBuf, cx, cy, r float64, c color.RGBA, w int) {
	for a := 0.0; a < 2*math.Pi; a += 0.5 / r {
		for k := 0; k < w; k++ {
			b.set(int(cx+math.Cos(a)*(r-float64(k))), int(cy+math.Sin(a)*(r-float64(k))*0.78), c)
		}
	}
}

// hellPentagram: the glowing star in its double ring, with runes between the rings (the floor is seen from above:
// the circle is squashed a little).
func hellPentagram(b *pixBuf) {
	cx, cy, R := hellPentC.X, hellPentC.Y, hellPentR
	sq := 0.78
	glow := rgb(0xff5a1c)
	core := rgb(0xffc050)
	for pass := 0; pass < 2; pass++ {
		w := 3
		c := glow
		if pass == 1 {
			w, c = 1, core
		}
		_ = w
		for _, rr := range []float64{R, R - 9} {
			for a := 0.0; a < 2*math.Pi; a += 0.4 / rr {
				x, y := cx+math.Cos(a)*rr, cy+math.Sin(a)*rr*sq
				if pass == 0 {
					b.rect(int(x)-1, int(y)-1, 3, 3, shade(glow, 0.55))
				} else {
					b.set(int(x), int(y), c)
				}
			}
		}
	}
	// the star: five points joined 0-2-4-1-3-0
	var px, py [5]float64
	for i := 0; i < 5; i++ {
		a := -math.Pi/2 + float64(i)*2*math.Pi/5
		px[i], py[i] = cx+math.Cos(a)*(R-9), cy+math.Sin(a)*(R-9)*sq
	}
	order := []int{0, 2, 4, 1, 3, 0}
	for i := 0; i+1 < len(order); i++ {
		x0, y0, x1, y1 := px[order[i]], py[order[i]], px[order[i+1]], py[order[i+1]]
		b.limbLine(x0, y0, x1, y1, 3, shade(glow, 0.55))
	}
	for i := 0; i+1 < len(order); i++ {
		b.line(int(px[order[i]]), int(py[order[i]]), int(px[order[i+1]]), int(py[order[i+1]]), core)
	}
	// runes: little marks between the rings
	for i := 0; i < 20; i++ {
		a := float64(i) * 2 * math.Pi / 20
		x, y := cx+math.Cos(a)*(R-4.5), cy+math.Sin(a)*(R-4.5)*sq
		b.set(int(x), int(y), core)
		if i%2 == 0 {
			b.set(int(x), int(y)-1, core)
		} else {
			b.set(int(x)+1, int(y), core)
		}
	}
}

// hellLavaPaint: a river or a pool of lava: a dark crust at the rim, orange body, yellow-white veins.
func hellLavaPaint(b *pixBuf, r Rect) {
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			fx, fy := float64(x), float64(y)
			n := jpNoise(fx*1.0, fy*1.6, 9, 41)*0.65 + jpNoise(fx, fy, 3.5, 43)*0.35
			c := hmix(rgb(0xc02a10), rgb(0xff8a1c), n)
			if n > 0.72 {
				c = hmix(rgb(0xff8a1c), rgb(0xfff0a0), (n-0.72)*3)
			}
			// the crust: dark and ragged near the rim
			ed := math.Min(math.Min(fx-r.X, r.X+r.W-fx), math.Min(fy-r.Y, r.Y+r.H-fy))
			rag := jpNoise(fx, fy, 4, 47) * 4
			if ed < 3+rag {
				c = hmix(rgb(0x2a0a08), rgb(0x6a2410), ed/(3+rag))
			}
			b.set(x, y, c)
		}
	}
	// black crust islands inside the flow
	for i := 0; i < int(r.W*r.H/700); i++ {
		x := r.X + 6 + jpHash(i, 1, 51)*(r.W-12)
		y := r.Y + 6 + jpHash(i, 2, 52)*(r.H-12)
		b.ellipse(x, y, 4+jpHash(i, 3, 53)*4, 2+jpHash(i, 4, 54)*2, rgb(0x3a120c))
	}
}

func hellStake(b *pixBuf, x, y, i int, rng *rand.Rand) {
	wood, woodL := rgb(0x6a5440), rgb(0x8a7458)
	h := 26 + (i*7)%9
	if bloodOn() { // SANGRE: NO (blood_switch.go): the stake without its pool
		b.ellipse(float64(x), float64(y), 5, 2, rgb(0x2a0a0c)) // blood pool
	}
	b.rect(x-1, y-h, 3, h, wood)
	b.rect(x-1, y-h, 1, h, woodL)
	b.tri(float64(x-1), float64(y-h), float64(x+2), float64(y-h), float64(x)+0.5, float64(y-h-6), woodL)
	if i%2 == 0 { // an impaled skull
		hellSkull(b, x, y-h+3)
	}
	b.rect(x-2, y-1, 5, 1, rgb(0x22100c))
}

func hellSkull(b *pixBuf, x, y int) {
	bone, dark := rgb(0xe4dcc4), rgb(0x1a1010)
	b.ellipse(float64(x)+0.5, float64(y)-3, 3.2, 3, bone)
	b.rect(x-1, y-1, 3, 2, bone)
	b.rect(x-2, y-4, 2, 2, dark)
	b.rect(x+1, y-4, 2, 2, dark)
	b.set(x, y-2, dark)
	b.set(x-1, y, dark)
	b.set(x+1, y, dark)
}

func hellBoneAt(b *pixBuf, x, y int, horiz bool) {
	bone := rgb(0xd8d0b8)
	if horiz {
		b.rect(x-4, y, 9, 1, bone)
		b.rect(x-5, y-1, 2, 3, bone)
		b.rect(x+4, y-1, 2, 3, bone)
	} else {
		b.rect(x, y-4, 1, 9, bone)
		b.rect(x-1, y-5, 3, 2, bone)
		b.rect(x-1, y+4, 3, 2, bone)
	}
}

func hellCage(b *pixBuf, c Rect, i int) {
	x, y, w, h := int(c.X), int(c.Y), int(c.W), int(c.H)
	iron, ironL := rgb(0x2c2a34), rgb(0x5a5864)
	b.rect(x+2, y+2, w-4, h-4, rgb(0x120a0c)) // the dark inside
	// a prisoner: a skeleton hugging the bars
	hellSkull(b, x+w/2, y+h-18)
	b.rect(x+w/2-1, y+h-15, 3, 10, rgb(0xd8d0b8))
	b.rect(x+w/2-4, y+h-13, 9, 1, rgb(0xd8d0b8))
	b.rect(x+w/2-3, y+h-9, 7, 1, rgb(0xb8b098))
	b.rect(x+3, y+h-4, 6, 1, rgb(0xd8d0b8)) // bones on the floor
	for k := 0; k <= w-4; k += 5 {          // the bars
		b.rect(x+2+k, y+4, 2, h-6, iron)
		b.rect(x+2+k, y+4, 1, h-6, ironL)
	}
	b.rect(x, y+h-4, w, 4, iron) // base and roof
	b.rect(x, y+h-4, w, 1, ironL)
	b.rect(x, y, w, 4, iron)
	b.rect(x, y, w, 1, ironL)
	b.rect(x+w/2-2, y-3, 4, 3, iron) // the ring on top
	b.set(x+w/2-1, y-2, rgb(0x120a0c))
	if i%2 == 1 { // some bars are bent open
		b.rect(x+w/2-1, y+8, 3, h-14, rgb(0x120a0c))
	}
}

func hellBrazier(b *pixBuf, x, y int) {
	iron, ironL := rgb(0x2a2a30), rgb(0x585660)
	b.ellipse(float64(x), float64(y)+1, 7, 2.4, rgb(0x14080a)) // shadow
	b.rect(x-5, y-6, 10, 3, iron)                              // the bowl
	b.rect(x-4, y-3, 8, 2, shade(iron, 0.8))
	b.rect(x-5, y-6, 10, 1, ironL)
	b.rect(x-4, y-2, 1, 4, iron) // legs
	b.rect(x+3, y-2, 1, 4, iron)
	b.rect(x-3, y-7, 6, 1, rgb(0xe8601c)) // the embers
}

func hellTorch(b *pixBuf, x, y int) {
	b.rect(x-2, y+8, 5, 2, rgb(0x2a2a30)) // the bracket
	b.rect(x, y-2, 1, 12, rgb(0x5a3a22))  // the stick
	hellSkull(b, x, y+14)                 // the skull under it
	b.rect(x-2, y-3, 5, 2, rgb(0x2a2a30)) // the cup
}

// hellThronePaint: the big black-and-gold chair on the dais.
func hellThronePaint(b *pixBuf, cx int) {
	dark, darkL, gold, goldD := rgb(0x1a0e14), rgb(0x34202a), rgb(0xd0a02c), rgb(0x8a6218)
	// the back: a tall slab with a pointed top
	b.tri(float64(cx-34), 60, float64(cx+34), 60, float64(cx), 34, dark)
	b.rect(cx-34, 60, 68, 58, dark)
	b.rect(cx-34, 60, 2, 58, darkL)
	b.rect(cx+32, 60, 2, 58, shade(dark, 0.7))
	// the spikes and the skulls on top
	for i := -3; i <= 3; i++ {
		b.tri(float64(cx+i*10-3), 60, float64(cx+i*10+3), 60, float64(cx+i*10), float64(48-abs(i)*2), darkL)
	}
	hellSkull(b, cx-30, 60)
	hellSkull(b, cx+30, 60)
	// gold trim and an engraved pentagram
	b.rect(cx-34, 60, 68, 2, gold)
	b.limbLine(float64(cx-34), 118, float64(cx-34), 60, 1, goldD)
	hellRing(b, float64(cx), 82, 14, goldD, 1)
	for i := 0; i < 5; i++ {
		a := -math.Pi/2 + float64(i)*2*math.Pi/5
		a2 := -math.Pi/2 + float64((i+2)%5)*2*math.Pi/5
		b.line(cx+int(math.Cos(a)*13), 82+int(math.Sin(a)*11), cx+int(math.Cos(a2)*13), 82+int(math.Sin(a2)*11), goldD)
	}
	// armrests ending in claws, the red cushion and the base
	for _, sg := range []int{-1, 1} {
		x := cx + sg*34
		b.rect(x-5, 96, 10, 26, dark)
		b.rect(x-5, 96, 10, 2, gold)
		b.rect(x-5+boolI(sg > 0)*0, 118, 10, 4, darkL)
		b.rect(x+sg*3-1, 100, 3, 3, hx(0xe8dcb4))
	}
	b.rect(cx-30, 108, 60, 12, rgb(0x8a0e18))
	b.rect(cx-30, 108, 60, 2, rgb(0xc8202a))
	b.rect(cx-30, 118, 60, 2, rgb(0x5a0810))
	b.rect(cx-36, 120, 72, 5, dark)
	b.rect(cx-36, 120, 72, 1, gold)
	b.rect(cx-38, 125, 76, 3, goldD)
}
