package game

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// CIRCUITO DE NASHCAR (v1.5.1, user): the circuit is an oval (a "capsule": two straights joined by two half circles).
// The party is held on the infield (grass, pit lane, garages, DJ); the stands are at the top and at the bottom.
// Race cars run round the oval all the time, each lane at its own speed and direction, and the sprite of every car
// follows its heading in 8 positions (E, SE, S, SW, W, NW, N, NE), drawn by code and cached per colour.
// Internal key / icon stay "circuit". The cars are an own list (g.ovalCars), they kill like every road car.
// ---------------------------------------------------------------------------

const (
	ovCX, ovCY     = 480.0, 270.0 // centre of the capsule
	ovX0, ovX1     = 230.0, 730.0 // the straights run from x0 to x1
	ovIn, ovOut    = 130.0, 190.0 // asphalt band: distance to the segment
	ovNLanes       = 4
	ovColors       = 8
	ovDirs         = 8
	ovalSpriteSize = 24
	ovStandsTopY   = 30.0
	ovWarnGap      = 2.5
	// v1.8.0: the street at the bottom (where the lower stands were) and the scales of this level
	ovFenceY    = 470.0 // the fence between the oval and the pavement
	ovPaveY     = 476.0 // pavement 476..488
	ovRoadH     = 52.0  // the asphalt 488..540, the dashed line at 512 + 2
	ovRoadY     = 512.0 // CarFrom.Y: the street's dashed centre line (lanes at 494 and 530)
	ovCharScale = 0.72
	ovVehScale  = 0.45
)

// ovalLane: the radius of each lane, its direction and its speed (px/s). v1.8.0 (user): ALL the cars turn the same way
// (clockwise on screen, as ovalPoint is drawn: ovalLaneCCW is false for every lane) and 20 % slower than before
// ({300, 245, 275, 330}).
var ovalLaneRy = [ovNLanes]float64{140, 155, 170, 183}
var ovalLaneCCW = [ovNLanes]bool{false, false, false, false}
var ovalLaneSpeed = [ovNLanes]float64{240, 195, 220, 265}

// ovalMinSpeed: a car slower than this is not a "racing" car for the code that waits for the fastest at the finish line.
const ovalMinSpeed = 150.0

// ovalLevel: the circuit of the campaign.
func ovalLevel(d *LevelDef) bool {
	return d != nil && d.Icon == "circuit" || d != nil && d.Title == "CIRCUITO DE NASHCAR"
}

type ovalCar struct {
	lane, col int
	s, sp     float64 // arc position and speed
	x, y      float64
	hx, hy    float64 // heading (unit)
}

// ovalDist: distance from p to the segment of the capsule.
func ovalDist(x, y float64) float64 {
	dx := math.Max(math.Max(ovX0-x, 0), x-ovX1)
	return math.Hypot(dx, y-ovCY)
}

// onRaceTrack: p stands on the asphalt of the oval.
func (g *Game) onRaceTrack(p Vec) bool {
	d := ovalDist(p.X, p.Y)
	return d > ovIn-6 && d < ovOut+4
}

func ovalPerim(ry float64) float64 { return (ovX1-ovX0)*2 + 2*math.Pi*ry }

// ovalPoint: position and (clockwise) heading of arc position s on a lane of radius ry.
func ovalPoint(ry, s float64) (x, y, hx, hy float64) {
	a := ovX1 - ovX0
	s = math.Mod(s, ovalPerim(ry))
	if s < 0 {
		s += ovalPerim(ry)
	}
	switch {
	case s < a:
		return ovX0 + s, ovCY - ry, 1, 0
	case s < a+math.Pi*ry:
		th := -math.Pi/2 + (s-a)/ry
		return ovX1 + ry*math.Cos(th), ovCY + ry*math.Sin(th), -math.Sin(th), math.Cos(th)
	case s < 2*a+math.Pi*ry:
		return ovX1 - (s - a - math.Pi*ry), ovCY + ry, -1, 0
	}
	th := math.Pi/2 + (s-2*a-math.Pi*ry)/ry
	return ovX0 + ry*math.Cos(th), ovCY + ry*math.Sin(th), -math.Sin(th), math.Cos(th)
}

func (c *ovalCar) place() {
	ry := ovalLaneRy[c.lane]
	if ovalLaneCCW[c.lane] {
		x, y, hx, hy := ovalPoint(ry, ovalPerim(ry)-c.s)
		c.x, c.y, c.hx, c.hy = x, y, -hx, -hy
		return
	}
	c.x, c.y, c.hx, c.hy = ovalPoint(ry, c.s)
}

// ovalDirIdx: heading -> 0..7 (0 = E, 1 = SE, 2 = S, 3 = SW, 4 = W, 5 = NW, 6 = N, 7 = NE).
func ovalDirIdx(hx, hy float64) int {
	k := int(math.Round(math.Atan2(hy, hx) / (math.Pi / 4)))
	return (k%ovDirs + ovDirs) % ovDirs
}

// ovalSetup: two cars per lane, half a lap apart, every car with its own colour.
func (g *Game) ovalSetup() {
	g.ovalCars = nil
	r := rand.New(rand.NewSource(int64(len(g.lvl.Def.Title))*977 + 5))
	cols := r.Perm(ovColors)
	for l := 0; l < ovNLanes; l++ {
		off := r.Float64() * 400
		for k := 0; k < 2; k++ {
			c := &ovalCar{lane: l, col: cols[(l*2+k)%ovColors], sp: ovalLaneSpeed[l] * (0.93 + 0.14*r.Float64()),
				s: off + float64(k)*ovalPerim(ovalLaneRy[l])/2}
			c.place()
			g.ovalCars = append(g.ovalCars, c)
		}
	}
}

// updateOval runs the cars of the oval (called by updateAmbient in place of the straight traffic).
func (g *Game) updateOval(dt float64) {
	if len(g.ovalCars) == 0 {
		g.ovalSetup()
	}
	for _, c := range g.ovalCars {
		c.s += c.sp * dt
		c.place()
		g.ovalRunOver(c)
	}
	g.updateOvalCross(dt) // oval_cross.go: guests that cross the circuit
	g.ovalWarnT -= dt
	if g.ovalWarnT <= 0 {
		g.ovalWarnT = ovWarnGap
		g.ovalWarn()
		g.ovalCrossWarn()
	}
}

// ovalRunOver (v1.6.1): the car is drawn from above, centred on (x, y) and turned to its heading: whoever has his feet
// on the turned 20 x 12 car dies, whoever he is (runover.go). It used to be a 28 px square around the centre.
func (g *Game) ovalRunOver(c *ovalCar) {
	g.runOverAll(func(p Vec) bool { return ovalCarHits(c, p) }, "Un coche", "Te ha atropellado un coche")
}

// ovalCarHits: the feet at p (half the foot box: 4 x 2.5 px) touch the car (20 long, 12 wide, turned).
func ovalCarHits(c *ovalCar, p Vec) bool {
	dx, dy := p.X-c.x, p.Y-c.y
	along := dx*c.hx + dy*c.hy
	across := -dx*c.hy + dy*c.hx
	return math.Abs(along) < 10+3 && math.Abs(across) < 6+3
}

// ovalWarn: a player on the asphalt with a car coming within ~170 px gets a "¡COCHE!".
func (g *Game) ovalWarn() {
	warned := false
	g.eachPlayer(func(p *Player) {
		if p.dead || p.hidden || !g.onRaceTrack(p.pos) {
			return
		}
		for _, c := range g.ovalCars {
			if math.Hypot(c.x-p.pos.X, c.y-p.pos.Y) < 170 {
				g.bubbleAt(Vec{p.pos.X, p.pos.Y - 30}, raceWarnText, 1.2)
				warned = true
				return
			}
		}
	})
	if warned {
		g.snd.Play("alert")
	}
}

// ---- race car sprites ------------------------------------------------------------------------------------------

var ovalCarBase = [ovColors]uint32{0xd02828, 0x2a58d8, 0xf0c818, 0xf0f0f0, 0x20a040, 0x24242c, 0x8a3cc8, 0xf08020}

var ovalGlyphs = map[rune][7]string{
	'N': {"10001", "11001", "10101", "10101", "10011", "10001", "10001"},
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	'S': {"01111", "10000", "10000", "01110", "00001", "00001", "11110"},
	'H': {"10001", "10001", "10001", "11111", "10001", "10001", "10001"},
	'C': {"01110", "10001", "10000", "10000", "10000", "10001", "01110"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'1': {"010", "110", "010", "010", "010", "010", "111"},
	'7': {"111", "001", "001", "010", "010", "010", "010"},
}

// ovalCarSide: the car seen from the side, nose to the right (20x12).
func ovalCarSide(col int) *pixBuf {
	b := newPix(20, 12)
	body := rgb(ovalCarBase[col%ovColors])
	dark, light := shade(body, 0.7), shade(body, 1.25)
	tyre := rgb(0x14141a)
	for _, x := range []int{3, 13} {
		b.rect(x, 0, 4, 2, tyre)
		b.rect(x, 10, 4, 2, tyre)
	}
	b.rect(2, 2, 16, 8, body)
	b.rect(1, 3, 18, 6, body)
	b.rect(0, 4, 1, 4, dark)
	b.rect(19, 4, 1, 4, body)
	b.rect(2, 9, 16, 1, dark)
	b.rect(1, 8, 1, 1, dark)
	b.rect(8, 4, 5, 4, rgb(0x1c2438)) // windscreen and cabin
	b.rect(9, 5, 3, 2, light)
	b.set(19, 4, rgb(0xfff8c0))
	b.set(19, 7, rgb(0xfff8c0))
	b.set(0, 4, rgb(0xff3030))
	b.set(0, 7, rgb(0xff3030))
	white, black := rgb(0xf4f4f4), rgb(0x141414)
	glyph := func(r rune, x, y int, c color.RGBA) {
		for gy, row := range ovalGlyphs[r] {
			for gx, ch := range row {
				if ch == '1' {
					b.set(x+gx, y+gy, c)
				}
			}
		}
	}
	switch col % ovColors {
	case 0:
		glyph('1', 3, 3, white)
	case 1: // flames on the hood
		for x := 14; x < 19; x++ {
			b.set(x, 3, rgb(0xf08020))
			b.set(x, 8, rgb(0xf08020))
		}
		b.rect(15, 3, 2, 1, rgb(0xffe040))
		b.rect(15, 8, 2, 1, rgb(0xffe040))
		b.rect(16, 4, 2, 1, rgb(0xf08020))
		b.rect(16, 7, 2, 1, rgb(0xf08020))
	case 2: // chequered hood
		for y := 3; y < 9; y++ {
			for x := 14; x < 18; x++ {
				if (x+y)%2 == 0 {
					b.set(x, y, black)
				} else {
					b.set(x, y, white)
				}
			}
		}
	case 3:
		b.rect(2, 5, 6, 2, rgb(0x2a58d8))
		b.rect(13, 5, 6, 2, rgb(0x2a58d8))
	case 4:
		glyph('7', 3, 3, white)
	case 5: // skull
		b.rect(3, 3, 3, 3, white)
		b.set(3, 4, black)
		b.set(5, 4, black)
		b.rect(4, 6, 1, 2, white)
	case 6:
		b.rect(2, 3, 16, 1, light)
		b.rect(2, 8, 16, 1, light)
		b.rect(14, 5, 4, 2, rgb(0xffe040))
	case 7: // star
		b.rect(4, 3, 1, 5, rgb(0xffe040))
		b.rect(3, 5, 3, 1, rgb(0xffe040))
		b.set(3, 4, rgb(0xffe040))
		b.set(5, 4, rgb(0xffe040))
	}
	return b
}

// ovalRotate: nearest-neighbour rotation by `ang` radians (clockwise on screen) into a 24x24 canvas, no smoothing.
func ovalRotate(src *pixBuf, ang float64) *pixBuf {
	out := newPix(ovalCanvas, ovalCanvas)
	cs, sn := math.Cos(ang), math.Sin(ang)
	c := float64(ovalCanvas-1) / 2
	sx0, sy0 := float64(src.w-1)/2, float64(src.h-1)/2
	for oy := 0; oy < ovalCanvas; oy++ {
		for ox := 0; ox < ovalCanvas; ox++ {
			vx, vy := float64(ox)-c, float64(oy)-c
			sx := vx*cs + vy*sn + sx0
			sy := -vx*sn + vy*cs + sy0
			ix, iy := int(math.Floor(sx+0.5)), int(math.Floor(sy+0.5))
			if ix < 0 || iy < 0 || ix >= src.w || iy >= src.h {
				continue
			}
			if p := src.get(ix, iy); p.A > 0 {
				out.set(ox, oy, p)
			}
		}
	}
	out.ox, out.oy = ovalCanvas/2, ovalCanvas/2
	return out
}

const ovalCanvas = ovalSpriteSize

var ovalPix [ovColors][ovDirs]*pixBuf
var ovalImg [ovColors][ovDirs]*ebiten.Image

// ovalCarPix: the sprite of colour col looking at direction dir (0..7), cached.
func ovalCarPix(col, dir int) *pixBuf {
	col, dir = col%ovColors, (dir%ovDirs+ovDirs)%ovDirs
	if ovalPix[col][dir] == nil {
		ovalPix[col][dir] = ovalRotate(ovalCarSide(col), float64(dir)*math.Pi/4)
	}
	return ovalPix[col][dir]
}

func ovalCarImg(col, dir int) *ebiten.Image {
	col, dir = col%ovColors, (dir%ovDirs+ovDirs)%ovDirs
	if ovalImg[col][dir] == nil {
		ovalImg[col][dir] = ovalCarPix(col, dir).img()
	}
	return ovalImg[col][dir]
}

func (g *Game) drawOvalCar(dst *ebiten.Image, c *ovalCar) {
	im := ovalCarImg(c.col, ovalDirIdx(c.hx, c.hy))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(g.wx(c.x))-ovalCanvas/2, math.Round(g.wy(c.y))-ovalCanvas/2)
	dst.DrawImage(im, op)
}

// ---- the level ------------------------------------------------------------------------------------------------

func genCircuit(rng *rand.Rand) *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: "CIRCUITO DE NASHCAR", Intro: "Un óvalo de Nashcar convertido en pista de baile. Los coches no van a parar.",
		W: 960, H: 540, Sky: "none", Police: "car",
		Tint:  color.RGBA{4, 4, 16, 80},
		Start: Vec{170, 280},
		// v1.8.0 (user): the ordinary road of every level runs along the bottom (where the lower stands were): the police,
		// the ambulances and the ambient cars drive there and never across the oval. The race cars are ovalCars.
		CarFrom: Vec{1040, ovRoadY}, CarTo: Vec{700, ovRoadY}, ParkX0: 480, ParkX1: 780,
		Guests: 40 + rng.Intn(6), CellSize: 16,
		PaintBG: ovalBG,
		// v1.8.0 (user): in this race the people are a little smaller and the road vehicles much smaller, to fit the cars
		CharScale: ovCharScale, VehScale: ovVehScale,
	}
	d.Floors = append(d.Floors, F(0, ovPaveY, 960, ovRoadY-ovRoadH/2-ovPaveY, "pave")) // the pavement under the oval
	d.Floors = append(d.Floors, F(0, ovRoadY-ovRoadH/2, 960, ovRoadH, "asphalt"), F(0, ovRoadY+2, 960, 4, "dash"))
	// the asphalt ring as stepped floors (the picture is painted; these keep props off the track)
	for y := 80.0; y < 460; y += 4 {
		yc := y + 2
		start := -1.0
		for x := 0.0; x <= 960; x += 4 {
			in := x < 960 && ovalDist(x+2, yc) >= ovIn && ovalDist(x+2, yc) <= ovOut
			if in && start < 0 {
				start = x
			}
			if !in && start >= 0 {
				d.Floors = append(d.Floors, F(start, y, x-start, 4, "asphalt"))
				start = -1
			}
		}
	}
	d.Walls = walls(
		hw(0, 960, 20, 14, WallFence),
		hw(0, 960, ovFenceY, 6, WallFence, [2]float64{ovCrossX0 - 10, ovCrossX1 + 10}), // the fence above the street, with the gate of the crossing
		vw(0, 20, ovFenceY+6, 10, WallFence),
		vw(950, 20, ovFenceY+6, 10, WallFence),
		hw(60, 900, ovStandsTopY, 44, WallBrick), // the stands (top)
		hw(290, 670, 160, 30, WallBrick),         // the garages
		hw(246, 284, 164, 22, WallBrick),         // the trucks
		hw(676, 714, 164, 22, WallBrick),
	)
	var props []PropInst
	pl := &genPlacer{rng: rng, out: &props}
	pl.at("dj", 480, 240, 0)
	pl.at("speaker", 420, 236, 0)
	pl.at("speaker", 540, 236, 0)
	d.Performers = []Perf{{Vec{480, 222}, "dj", DirDown}}
	pl.at("bar", 300, 340, 0)
	pl.at("table", 660, 340, 0)
	pl.scatter(R(250, 350, 480, 36), 4, 80, "bench", "plant", "lamp")
	pl.at("phone", 700, 215, 0)
	d.Props = props
	d.Roam = []Rect{R(240, 205, 480, 185), R(118, 224, 108, 106), R(734, 224, 108, 106)}
	d.Dance = []Rect{R(390, 255, 180, 70)}
	d.Guards = [][]Vec{{{260, 210}, {700, 210}}, {{260, 380}, {700, 380}}}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

var ovalBGCache *ebiten.Image

func ovalBG() *ebiten.Image {
	if ovalBGCache == nil {
		ovalBGCache = ebiten.NewImageFromImage(paintOval())
	}
	return ovalBGCache
}

func paintOval() *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, 960, 540))
	put := func(x, y int, c color.RGBA) { im.SetRGBA(x, y, c) }
	nz := func(x, y int, k float64) float64 { return (jpHash(x, y, 91) - 0.5) * k }
	vary := func(c color.RGBA, v float64) color.RGBA {
		f := func(u uint8) uint8 { return uint8(math.Max(0, math.Min(255, float64(u)+v))) }
		return color.RGBA{f(c.R), f(c.G), f(c.B), 255}
	}
	white, yellow := rgb(0xe8e8e0), rgb(0xe8c820)
	crowd := []uint32{0xd04040, 0x4060d0, 0xe0c030, 0xf0f0f0, 0x40a050, 0xc060c0, 0xe08030, 0x303040}
	skin := []uint32{0xf0c8a0, 0xd89c70, 0x9c6a48, 0x6a4430, 0x303030, 0xc8a050}
	inStand := func(x, y int) (bool, int) {
		if x < 70 || x >= 890 {
			return false, 0
		}
		if y >= 32 && y < 74 {
			return true, y - 32
		}
		return false, 0
	}
	for y := 0; y < 540; y++ {
		for x := 0; x < 960; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			d := ovalDist(fx, fy)
			var c color.RGBA
			switch {
			case y >= int(ovFenceY): // the street under the oval (typical road of every level)
				c = ovalStreetPixel(x, y, nz)
			case d < ovIn-4: // the infield
				g := rgb(0x3f8a3a)
				if (x/16)%2 == 0 {
					g = rgb(0x47963f)
				}
				c = vary(g, nz(x, y, 10))
			case d < ovIn: // red / white kerb
				if ((x+y)/6)%2 == 0 {
					c = rgb(0xd03030)
				} else {
					c = white
				}
			case d <= ovOut: // the asphalt
				c = vary(rgb(0x4a4a52), nz(x, y, 9))
				switch {
				case d >= ovIn+3 && d < ovIn+5, d > ovOut-5 && d <= ovOut-3:
					c = white
				case d >= 159 && d < 161 && ((x/10+y/10)%3 != 0):
					c = yellow
				}
			case d < ovOut+4: // the outer barrier
				if ((x+y)/6)%2 == 0 {
					c = rgb(0xd03030)
				} else {
					c = white
				}
			default:
				c = vary(rgb(0x356f33), nz(x, y, 10))
				if ok, ly := inStand(x, y); ok {
					seat := rgb(0x4a5a7a)
					if (ly/6)%2 == 1 {
						seat = rgb(0x56688c)
					}
					c = seat
					r := ly % 6
					pc := x / 5
					if jpHash(pc, ly/6+y/200, 33) > 0.22 {
						sh := rgb(crowd[int(jpHash(pc, ly/6, 7)*8)%8])
						switch {
						case r < 2 && x%5 >= 1 && x%5 <= 3:
							c = rgb(skin[int(jpHash(pc, ly/6, 11)*6)%6])
						case r >= 2 && r < 5:
							c = sh
						}
					}
					if r == 5 {
						c = rgb(0x2a3040)
					}
				}
			}
			put(x, y, c)
		}
	}
	rect := func(x0, y0, w, h int, c color.RGBA) {
		for y := y0; y < y0+h; y++ {
			for x := x0; x < x0+w; x++ {
				if x >= 0 && y >= 0 && x < 960 && y < 540 {
					put(x, y, c)
				}
			}
		}
	}
	// stands: front rail and the awning
	rect(70, 72, 820, 2, rgb(0xb8bcc8))
	rect(70, 30, 820, 2, rgb(0xd03030))
	// finish line (chequered, top straight) and the grid lines
	for y := 80; y < 130; y += 4 {
		for i := 0; i < 2; i++ {
			col := white
			if ((y-80)/4+i)%2 == 1 {
				col = rgb(0x181818)
			}
			rect(476+i*4, y, 4, 4, col)
		}
	}
	// pit road and garages
	rect(236, 144, 488, 14, rgb(0x5c5c64))
	rect(236, 157, 488, 1, white)
	rect(290, 160, 380, 30, rgb(0x3a3e48))
	tents := []uint32{0xd03030, 0x2a58d8, 0xe0c030, 0xf0f0f0, 0x20a040, 0x8a3cc8}
	for i := 0; i < 6; i++ {
		x := 290 + i*63
		rect(x, 160, 63, 8, rgb(tents[i]))
		rect(x, 160, 63, 1, shade(rgb(tents[i]), 1.3))
		rect(x+8, 169, 47, 21, rgb(0x20222a))
		rect(x+12, 176, 6, 6, rgb(0x14141a)) // tyres
		rect(x+40, 176, 6, 6, rgb(0x14141a))
		rect(x+26, 172, 10, 3, rgb(0xe8e8e0)) // pit board
		rect(x+62, 160, 1, 30, rgb(0x14141a))
	}
	for _, tx := range []int{246, 676} { // team trucks
		rect(tx, 164, 38, 22, rgb(0xc8ccd4))
		rect(tx, 164, 38, 3, rgb(0xe8eaf0))
		rect(tx+(map[int]int{246: 0, 676: 26}[tx]), 168, 12, 10, rgb(0x2a58d8))
		rect(tx+3, 184, 6, 4, rgb(0x14141a))
		rect(tx+28, 184, 6, 4, rgb(0x14141a))
	}
	// NASHCAR lettering on the infield lawn is for the DJ; on the track, along the bottom straight
	text := func(s string, x0, y0, k int, c color.RGBA) {
		x := x0
		for _, r := range s {
			for gy, row := range ovalGlyphs[r] {
				for gx, ch := range row {
					if ch == '1' {
						rect(x+gx*k, y0+gy*k, k, k, c)
					}
				}
			}
			x += 6 * k
		}
	}
	text("NASHCAR", 480-(7*6*3-3)/2, 420, 3, rgb(0xe0e0e8))
	ovalPaintCrosswalk(rect)
	ovalPaintFence(rect)
	return im
}

// the finish line crosses the top straight of the asphalt band (oval.go paints it; twist_crowdcheer.go uses it)
const (
	ovalFinishY0   = ovCY - ovOut
	ovalFinishY1   = ovCY - ovIn
	ovalFinishMidY = (ovalFinishY0 + ovalFinishY1) / 2
)

// ovalAsAmbient: a plain view of an oval car for the code that only needs its place (the twist reads y).
func ovalAsAmbient(c *ovalCar) *Ambient {
	return &Ambient{kind: ambCar, x: c.x, y: c.y, vx: c.sp, v0: c.sp}
}
