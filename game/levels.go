package game

import (
	"image/color"
	"sort"
)

// hw builds a horizontal wall from x1 to x2 at y with thickness t, leaving gaps [a,b] (x ranges).
func hw(x1, x2, y, t float64, style int, gaps ...[2]float64) []Wall {
	sort.Slice(gaps, func(i, j int) bool { return gaps[i][0] < gaps[j][0] })
	var out []Wall
	cur := x1
	for _, g := range gaps {
		if g[0] > cur {
			out = append(out, Wall{Rect{cur, y, g[0] - cur, t}, style})
		}
		doorLog = append(doorLog, Door{R: Rect{g[0], y, g[1] - g[0], t}, Horiz: true, Style: style})
		cur = g[1]
	}
	if x2 > cur {
		out = append(out, Wall{Rect{cur, y, x2 - cur, t}, style})
	}
	return out
}

// vw builds a vertical wall from y1 to y2 at x with thickness t, leaving gaps [a,b] (y ranges).
func vw(x, y1, y2, t float64, style int, gaps ...[2]float64) []Wall {
	sort.Slice(gaps, func(i, j int) bool { return gaps[i][0] < gaps[j][0] })
	var out []Wall
	cur := y1
	for _, g := range gaps {
		if g[0] > cur {
			out = append(out, Wall{Rect{x, cur, t, g[0] - cur}, style})
		}
		doorLog = append(doorLog, Door{R: Rect{x, g[0], t, g[1] - g[0]}, Horiz: false, Style: style})
		cur = g[1]
	}
	if y2 > cur {
		out = append(out, Wall{Rect{x, cur, t, y2 - cur}, style})
	}
	return out
}

func walls(parts ...[]Wall) []Wall {
	var out []Wall
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func P(kind string, x, y float64) PropInst         { return PropInst{Kind: kind, X: x, Y: y} }
func PV(kind string, x, y float64, v int) PropInst { return PropInst{Kind: kind, X: x, Y: y, Var: v} }
func R(x, y, w, h float64) Rect                    { return Rect{x, y, w, h} }
func F(x, y, w, h float64, kind string) Floor      { return Floor{R: R(x, y, w, h), Kind: kind} }
func FC(x, y, w, h float64, kind string, col uint32) Floor {
	return Floor{R: R(x, y, w, h), Kind: kind, Color: col}
}

var levelDefs []*LevelDef

// doorLog collects the gaps left by hw/vw so that doors can be drawn in them.
var doorLog []Door

func classicLevels() []*LevelDef {
	return []*LevelDef{level1(), level2(), level3(), level4()} // (v1.4.0: the 5th, the ranch, became BARCELONA: barcelona.go)
}

// extraLevels are the venues that are not one of the 20 fixed campaign
// scenarios (see campaign.go) — they only ever show up in random mode.
var extraLevels = []struct {
	kind  string
	seed  int64
	title string
}{
	{"pub", 35, "PUB"},
	{"plaza", 71, "PLAZA EUROPEA"},
	{"mall", 131, "CENTRO COMERCIAL"},
}

func init() {
	levelDefs = classicLevels() // the generated ones need the prop catalogue, which is built later
}

// ---------------------------------------------------------------------------
// 1. House party
// ---------------------------------------------------------------------------
func level1() *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: "HOUSE PARTY",
		Intro: "Los vecinos no te dejan dormir. Haz que la fiesta termine.",
		W:     960, H: 540, Sky: "none", Police: "car", Disco: true,
		Tint:    color.RGBA{0, 4, 30, 80},
		Start:   Vec{500, 468},
		CarFrom: Vec{1040, 510}, CarTo: Vec{740, 510},
		Guests: 30, CellSize: 16,
		Sign:    "PARTY ROCK!",
		SignPos: Vec{440, 67}, // on the north wall, above the DJ performer (head at y 81)
	}
	// The house is shallower than it used to be so the back garden (between
	// the hedge and the house) and the front one (house to pavement) are
	// twice as deep: interior rows run 76..356 instead of 46..396.
	d.Floors = []Floor{
		F(0, 0, 960, 452, "grass"),
		F(128, 76, 164, 76, "tile"),
		F(128, 168, 164, 188, "tile"),
		F(300, 76, 280, 280, "wood"),
		F(588, 76, 244, 139, "wood"),
		F(588, 231, 244, 125, "carpet"),
		FC(330, 127, 200, 144, "rug", 0x6a1e24),
		FC(640, 103, 150, 80, "rug", 0x2a5a30),
		F(440, 372, 100, 74, "pave"),
		F(0, 454, 960, 28, "pave"),
		F(0, 482, 960, 58, "asphalt"),
		F(0, 508, 960, 4, "dash"),
		F(360, 143, 140, 104, "dance"),
	}
	d.Walls = walls(
		hw(120, 840, 60, 16, WallBrick),
		// a side door into the kitchen, so the house isn't only enterable from the street
		vw(120, 60, 372, 8, WallBrick, [2]float64{239, 311}),
		vw(832, 60, 372, 8, WallBrick),
		hw(120, 840, 356, 16, WallBrick, [2]float64{450, 530}),
		vw(292, 76, 356, 8, WallPlaster, [2]float64{100, 135}, [2]float64{239, 308}),
		hw(128, 300, 152, 16, WallPlaster, [2]float64{170, 230}),
		vw(580, 76, 356, 8, WallPlaster, [2]float64{116, 175}, [2]float64{255, 319}),
		hw(588, 832, 215, 16, WallPlaster, [2]float64{680, 744}),
		hw(0, 960, 0, 14, WallHedge),
		vw(0, 14, 452, 10, WallFence),
		vw(950, 14, 452, 10, WallFence),
		hw(0, 960, 444, 10, WallFence, [2]float64{420, 570}),
	)
	d.Props = []PropInst{
		// bathroom
		P("bathtub", 176, 119), P("toilet", 258, 142), P("plant", 142, 143),
		// kitchen
		PV("fridge", 150, 210, 0), P("counter", 198, 210), P("stove", 252, 210),
		P("table", 190, 287), P("table", 246, 319), P("bar", 206, 343), P("plant", 142, 343),
		// living room
		P("dj", 440, 126), P("speaker", 352, 122), P("speaker", 530, 122),
		PV("couch", 342, 337, 1), PV("couch", 520, 337, 0), P("punch", 420, 298), // the punch in the middle of the room, by the dance floor (v1.4.0)
		P("phone", 566, 311), P("plant", 314, 159), P("plant", 560, 159), P("tv", 330, 255),
		// lounge
		P("fireplace", 700, 119), PV("couch", 630, 196, 2), PV("couch", 790, 196, 0), P("plant", 600, 135), P("table", 710, 175),
		// bedroom
		P("bed", 790, 346), P("closet", 624, 279), P("closet", 810, 279), P("table", 690, 343), P("plant", 600, 343),
		// back garden
		P("bush", 250, 54), P("lamp", 480, 50), P("bush", 700, 54), P("bbq", 600, 52),
		// side gardens
		P("tree", 56, 150), P("bush", 70, 250), P("bbq", 60, 340), P("table", 70, 400), P("lamp", 100, 220),
		P("tree", 900, 130), P("bush", 900, 260), P("dumpster", 890, 340), P("bush", 890, 410), P("lamp", 860, 200),
		// front garden
		P("bush", 160, 430), P("tree", 80, 430), P("lamp", 400, 430), P("lamp", 600, 430), P("bush", 700, 430),
		P("tree", 250, 440), P("bush", 820, 425), P("bench", 330, 395), P("bench", 650, 395),
		PV("car", 200, 534, 0), PV("car", 400, 534, 3),
	}
	d.Performers = []Perf{{Vec{440, 111}, "dj", DirDown}}
	d.Animals = []AnimalSpawn{{"dog", Vec{70, 300}, R(14, 20, 100, 420)}, {"dog", Vec{900, 220}, R(842, 20, 100, 420)}, {"cat", Vec{880, 380}, R(842, 20, 100, 420)}}
	d.Roam = []Rect{R(300, 159, 270, 190), R(310, 84, 260, 56), R(136, 176, 150, 172), R(136, 84, 150, 60),
		R(596, 84, 228, 124), R(596, 239, 228, 112), R(14, 20, 100, 420), R(842, 20, 100, 420), R(130, 18, 700, 38), R(14, 374, 930, 68), R(300, 456, 400, 22)}
	d.Dance = []Rect{R(370, 153, 120, 80)}
	d.Guards = [][]Vec{{{60, 180}, {60, 360}}, {{900, 180}, {900, 370}}}
	d.Glows = []Glow{
		{Vec{70, 200}, color.RGBA{40, 190, 90, 110}, 90, true},
		{Vec{890, 220}, color.RGBA{40, 190, 90, 110}, 90, true},
		{Vec{440, 420}, color.RGBA{200, 180, 60, 90}, 100, true},
	}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// rooftop template shared by levels 2 and 3
func rooftop(title, intro string, neon bool) *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: title, Intro: intro,
		W: 960, H: 540, Sky: "city", Police: "heli",
		Start:  Vec{150, 150},
		Pads:   []Vec{{770, 410}, {172, 405}},
		Guests: 36, CellSize: 28,
	}
	base := "rooftop"
	if neon {
		base = "rooftop2"
		d.Tint = color.RGBA{0, 6, 40, 66}
		d.Guests = 40
		d.Strobe = []uint32{0x30e0f0, 0xc060f0, 0x50f0a0, 0x30e0f0}
	} else {
		d.Tint = color.RGBA{4, 6, 30, 70}
	}
	d.Floors = []Floor{
		F(40, 64, 880, 426, base),
		F(40, 64, 90, 426, "carpet"),
		F(830, 64, 90, 426, "deck"),
		FC(770-52, 410-52, 104, 104, "helipad", 0xe8e8f0),
		FC(172-36, 405-36, 72, 72, "helipad", 0xe8e8f0),
	}
	if neon {
		d.Floors[1] = F(40, 64, 90, 426, "rooftop2")
		d.Floors[2] = F(830, 64, 90, 426, "rooftop2")
	}
	d.Walls = walls(
		hw(30, 930, 50, 14, WallRoof),
		vw(30, 50, 504, 10, WallRoof),
		vw(920, 50, 504, 10, WallRoof),
		hw(30, 930, 490, 14, WallRoof),
		vw(130, 200, 330, 6, WallRoof),
	)
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// ---------------------------------------------------------------------------
// 2. Rooftop party (pool)
// ---------------------------------------------------------------------------
func level2() *LevelDef {
	doorLog = nil
	d := rooftop("ROOFTOP PARTY", "Una fiesta en la azotea, con piscina y vigilantes. Cuidado con los guardias.", false)
	d.Swim = true
	d.Disco = false
	d.Pools = []Rect{R(318, 128, 290, 200)}
	d.Props = []PropInst{
		P("lift", 160, 112), P("ac", 232, 100), P("ac", 280, 100), P("ac", 328, 100), P("liberty", 372, 110),
		P("dj", 480, 108), P("speaker", 420, 104), P("speaker", 540, 104),
		P("minibar", 776, 130), P("palm", 676, 130), P("plant", 400, 150),
		PV("sofa", 880, 160, 1), PV("sofa", 880, 280, 1), P("table", 770, 240), P("plant", 700, 200),
		PV("buffet", 240, 340, 0), P("plant", 180, 300), P("plant", 300, 390),
		PV("umbrella", 72, 190, 1), PV("umbrella", 72, 270, 2), PV("umbrella", 72, 350, 0),
		P("fusebox", 640, 372), P("palm", 650, 330), P("palm", 300, 150),
		PV("sunbed", 360, 380, 0), PV("sunbed", 430, 380, 1), PV("sunbed", 500, 380, 2), PV("sunbed", 570, 380, 0),
		P("bush", 880, 440), P("bush", 90, 460), P("dumpster", 880, 360), P("lamp", 130, 80),
		P("lamp", 650, 90), P("lamp", 890, 100), P("lamp", 600, 460), P("lamp", 300, 460),
		P("slide", 360, 450),
	}
	d.Performers = []Perf{{Vec{480, 90}, "dj", DirDown}}
	d.Roam = []Rect{R(140, 110, 170, 360), R(620, 110, 200, 160), R(310, 336, 310, 128), R(300, 70, 330, 50), R(620, 280, 200, 120), R(44, 70, 80, 410), R(834, 70, 80, 410)}
	d.Dance = []Rect{R(660, 190, 150, 90)}
	d.Guards = [][]Vec{{{220, 430}, {620, 440}}, {{90, 200}, {90, 400}}, {{860, 200}, {860, 400}}}
	d.Glows = []Glow{{Vec{480, 110}, color.RGBA{60, 30, 90, 160}, 70, true}}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// ---------------------------------------------------------------------------
// 3. Glow Neon
// ---------------------------------------------------------------------------
func level3() *LevelDef {
	doorLog = nil
	d := rooftop("GLOW NEON", "Luces de neón y guardias de seguridad. Que no se apague la fiesta... para ellos.", true)
	d.Disco = true
	for i := range d.Floors {
		if d.Floors[i].Kind == "helipad" {
			d.Floors[i].Color = 0x40e0ff
		}
	}
	d.Floors = append(d.Floors, F(330, 140, 280, 252, "dance"))
	d.Props = []PropInst{
		P("lift", 160, 112), P("ac", 232, 100), P("ac", 280, 100), P("ac", 328, 100), P("liberty", 372, 110),
		P("dj", 480, 108), P("speaker", 420, 104), P("speaker", 540, 104),
		PV("bar", 820, 120, 1), PV("stool", 790, 138, 0), PV("stool", 850, 138, 0),
		PV("sofa", 880, 200, 0), PV("sofa", 880, 300, 0), P("table", 780, 250), P("plant", 700, 200),
		PV("buffet", 240, 340, 0), P("plant", 180, 300), P("palm", 300, 400), P("palm", 640, 400),
		PV("umbrella", 72, 190, 1), PV("umbrella", 72, 270, 2),
		P("rope", 360, 148), P("rope", 360, 410), P("rope", 600, 148),
		P("bush", 880, 450), P("bush", 90, 460), P("palm", 90, 350),
		P("lamp", 130, 80), P("lamp", 890, 100),
	}
	d.Performers = []Perf{{Vec{480, 90}, "dj", DirDown}}
	d.Roam = []Rect{R(140, 110, 180, 360), R(630, 110, 190, 360), R(334, 144, 270, 244), R(300, 400, 330, 70), R(44, 70, 80, 410), R(834, 70, 80, 410)}
	d.Dance = []Rect{R(346, 156, 246, 216)}
	d.Guards = [][]Vec{{{250, 440}, {640, 450}}, {{90, 200}, {90, 400}}, {{860, 220}, {860, 420}}}
	d.Glows = []Glow{{Vec{470, 270}, color.RGBA{20, 80, 90, 160}, 130, true}, {Vec{770, 410}, color.RGBA{20, 70, 110, 160}, 70, false}}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// ---------------------------------------------------------------------------
// 4. MIAMI BEACH (v1.7.0: rebuilt from scratch as Ocean Drive at dusk, miami.go; the old beach concert is gone)
// ---------------------------------------------------------------------------
func level4() *LevelDef { return miamiLevel() }
