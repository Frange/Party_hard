package game

import (
	"image/color"
	"math"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// OKTOBERFEZT (v1.5.x, EN the same: the title is a proper name with ONE letter changed): a Bavarian beer tent on a
// fairground. It took the place of the FIESTA DE CUMPLEAÑOS in the campaign (campaign.go: the 22nd row, same index,
// internal icon "cake" = oktoIcon, same won_N, medal and editor key: nothing to migrate, CampaignRev unchanged; an
// editor correction saved for the old birthday is ignored, oktoberStale). The old birthday generator (gen_venues.go)
// stays in the code but no party uses it. The development flag still works:
//
//	./PartyHard -kind oktoberfest            (+ -shot out.png -shottick 300, -shotzoom x,y,w,h,zoom)
//
// The map (960x540, daylight turning to sunset: Day, a warm tint, no night layer):
//   - the big tent in the middle (wooden board walls, sawdust floor): the stage of the Blaskapelle at the back (the
//     stage prop, a drummer, two guitars as accordions and the singer, plus a tuba and a bass drum on its sides), two
//     beer counters with brass taps and barrels in the back corners, eight long tables with benches (steins and pretzels),
//     the small wooden dance platform (the "tarima") in front of the stage, a continuous garland of blue and white
//     lozenge pennants across the tent with gingerbread hearts hanging from it, and the entrance arch of wood at the
//     front. Three ways in: the arch and one opening in each side wall.
//   - the fairground around it: a small ferris wheel, pines, a sausage stall, a pretzel stall, the buffet, portable WCs,
//     benches and lamps; the fence all around and the street at the bottom with TWO gates (the main one and a
//     pedestrian one), the start in front of the main gate.
//   - GUESTS: all the ordinary guests wear lederhosen or dirndl (oktoberfest_dress.go). WAITRESSES: the level joins the
//     waiter event (pe_waiters.go: the tray with the glasses; no new art). GUARDS: four ordinary guards of the tent
//     security. Music: genre "polka" (the boom-chick of the country synth, labelled "Música: Polka"). Medal objective:
//     6 kills of guests who are drinking (levelobjectives_t2.go). The long tables are places to drink (two spots in
//     front of each bench) and now and then a guest who drank there climbs on the table to dance (oktoTableDance).
// ---------------------------------------------------------------------------

const (
	oktoberTitle = "OKTOBERFEZT"
	oktoberSeed  = 647
)

var oktoPedGate = [2]float64{40, 120}

func genOktober(rng *rand.Rand) *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: oktoberTitle, Icon: oktoIcon,
		Intro: "Carpa bávara: jarras, polka y pantalones de cuero.",
		W:     960, H: 540, Sky: "none", Police: "car", Day: true, Tint: color.RGBA{60, 30, 6, 30},
		Guests: 48 + rng.Intn(5), CellSize: 16,
	}
	frontX := 560 + float64(rng.Intn(3))*40 // the main gate, right of the tent arch
	d.Floors = []Floor{
		F(0, 0, 960, 452, "grass"),
		F(150, 96, 660, 288, "dirt"), // the sawdust of the tent
		F(380, 384, 200, 68, "dirt"), // the path from the arch to the gate
		F(372, 206, 216, 64, "boardwalk"),
	}
	d.Walls = walls(
		hw(0, 960, 0, 12, WallFence), vw(0, 0, 452, 10, WallFence), vw(950, 0, 452, 10, WallFence),
	)
	// the tent: boards all around; one opening in each side wall and the arch at the front (plain gaps, no doors)
	n0 := len(doorLog)
	d.Walls = append(d.Walls, walls(
		hw(150, 810, 96, 8, WallBoards),
		vw(150, 96, 384, 8, WallBoards, [2]float64{250, 330}),
		vw(802, 96, 384, 8, WallBoards, [2]float64{250, 330}),
		hw(150, 810, 376, 8, WallBoards, [2]float64{400, 560}),
	)...)
	doorLog = doorLog[:n0]
	genStreetGates(d, frontX, oktoPedGate)
	var props []PropInst
	pl := &genPlacer{rng: rng, out: &props}
	pl.avoid = append(pl.avoid, Vec{frontX, 420}, Vec{frontX, 380})

	// ---- the stage of the Blaskapelle
	pl.at("stage", 480, 196, 0)
	pl.at("okt_tuba", 326, 192, 0)
	pl.at("okt_bass", 634, 192, 0)
	d.Performers = []Perf{{Vec{480, 166}, "drum", DirDown}, {Vec{436, 178}, "guitar", DirDown}, {Vec{524, 178}, "guitar", DirDown}, {Vec{480, 188}, "sing", DirDown}}
	// ---- the beer counters and their barrels
	pl.at("okt_beerbar", 236, 150, rng.Intn(2))
	pl.at("okt_beerbar", 724, 150, rng.Intn(2))
	pl.at("barrel", 296, 148, 0)
	pl.at("barrel", 664, 148, 0)
	pl.at("barrel", 186, 148, 0)
	pl.at("barrel", 774, 148, 0)
	// ---- the long tables: two columns at the sides and one in front of each side of the arch
	for i, y := range []float64{232, 292, 352} {
		pl.at("okt_table", 226, y, boolI(i == 2))
		pl.at("okt_table", 734, y, boolI(i == 0))
	}
	pl.at("okt_table", 340, 344, 0)
	pl.at("okt_table", 620, 344, 1)
	// ---- the garland across the tent and the hearts hanging from it
	for _, x := range []float64{230, 358, 486, 614, 742} {
		pl.at("okt_garland", x, 252, 0)
	}
	for i, x := range []float64{300, 420, 540, 660} {
		pl.at("okt_heart", x, 280, i%2)
	}
	pl.at("okt_arch", 480, 384, 0)
	pl.at("lamp", 380, 332, 0)
	pl.at("lamp", 580, 332, 0)

	// ---- the fairground: ferris wheel, pines, stalls, buffet, WCs, benches
	pl.at("ferris", 880, 190, 0)
	pl.at("pine", 40, 130, 0)
	pl.at("pine", 104, 112, 0)
	pl.at("pine", 40, 230, 0)
	pl.at("pine", 930, 330, 0)
	pl.at("pine", 920, 80, 0)
	pl.at("okt_stand", 88, 214, 0)
	pl.at("okt_stand", 880, 262, 1)
	pl.at("buffet", 884, 420, rng.Intn(2))
	pl.at("portapotty", 40, 424, 0)
	pl.at("portapotty", 76, 424, 1)
	pl.at("bench", 90, 372, 0)
	pl.at("bench", 160, 424, 0)
	pl.at("bench", 780, 424, 0)
	pl.at("lamp", 120, 300, 0)
	pl.at("lamp", 840, 330, 0)
	pl.at("phone", 936, 410, 0)
	pl.at("bush", 230, 430, 0)
	pl.at("bush", 700, 432, 0)

	d.Props = props
	d.Roam = []Rect{
		R(300, 276, 360, 44), // the middle of the tent
		R(170, 396, 200, 40), // the front yard, left of the arch
		R(560, 396, 240, 36), // and right of it
		R(30, 250, 100, 100), // the left side
		R(820, 100, 40, 30),
	}
	d.Dance = []Rect{R(380, 212, 200, 52)}
	d.Guards = [][]Vec{
		{{170, 414}, {330, 414}}, // the front yard
		{{300, 318}, {660, 318}}, // inside the tent
		{{850, 300}, {830, 110}}, // by the ferris wheel
		{{110, 260}, {110, 400}}, // the left side
	}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// oktoberDef: the level for the development flag (-kind oktoberfest): the same party as the campaign's (oktoIcon).
func oktoberDef() *LevelDef {
	d := resolveCampaign(campaignEntry{kind: "oktoberfest", seed: oktoberSeed, title: oktoberTitle, icon: oktoIcon})
	if d != nil {
		d.Icon = oktoIcon
	}
	return d
}

// devKindLevel: the level a development kind name stands for (nil = unknown name).
func devKindLevel(kind string) *LevelDef {
	switch kind {
	case "oktoberfest", "oktober":
		return oktoberDef()
	case "royale", "battleroyal": // debug (captures): the BATTLE ROYAL
		return royaleLevel()
	}
	return nil
}

// oktoberStale: an editor correction saved for the old FIESTA DE CUMPLEAÑOS (same key, icon "cake") would lay the
// birthday's walls and props over the OKTOBERFEZT: it is ignored (the file stays on disk, untouched).
func oktoberStale(la *LevelAsset, icon string) bool {
	return icon == oktoIcon && la != nil && la.Meta.Title != "" && la.Meta.Title != oktoberTitle
}

// oktoberLevel: is def the OKTOBERFEZT?
func oktoberLevel(def *LevelDef) bool {
	return def != nil && (def.Title == oktoberTitle || def.Icon == oktoIcon)
}

// ---- drinking and dancing on the long tables ------------------------------------------------------------------

const (
	oktoDrinkSecs      = 12.0 // a drink lasts this long in the tent (3 s elsewhere): there are always people drinking
	oktoTableDanceP    = 0.35 // chance that a guest who drank at a long table climbs on it to dance
	oktoTableDanceSecs = 9.0  // ...for this long
	oktoTableLift      = 22.0 // px he is drawn higher: his feet on the table top (pos, collisions and nav do not move)
)

// oktoDanceRng: the own dice of the table dance (never g.rng); oktoDanceSeed != 0 makes it deterministic (tests).
var (
	oktoDanceRng  *rand.Rand
	oktoDanceSeed int64
)

func oktoDice() *rand.Rand {
	if oktoDanceRng == nil {
		sd := oktoDanceSeed
		if sd == 0 {
			sd = time.Now().UnixNano()
		}
		oktoDanceRng = rand.New(rand.NewSource(sd))
	}
	return oktoDanceRng
}

// drinkSecs: how long a guest drinks at a place to drink (game.go guest AI).
func (g *Game) drinkSecs() float64 {
	if g.lvl != nil && g.lvl.Def != nil && g.lvl.Def.Title == oktoberTitle {
		return oktoDrinkSecs
	}
	return 3
}

// oktoDrinkMore: the OKTOBERFEZT sends to drink the guests that elsewhere would sit, queue for the toilet or just
// wait (game.go guest AI: the same roll of g.rng, only the meaning of a band of it changes here).
func (g *Game) oktoDrinkMore() bool {
	return g.lvl != nil && g.lvl.Def != nil && g.lvl.Def.Title == oktoberTitle
}

// oktoLifted: gu is dancing on a long table right now (drawn higher, pe_fx.go): the table dance mark, the plain
// dance state, standing still at the drinking spot of a table. Anything else (scared off, walking, dancing on the
// floor later) draws him on the floor.
func (g *Game) oktoLifted(gu *Guest) bool {
	f := pevFxs[gu]
	return f != nil && f.lift > 0 && gu.state == gDance && !gu.moving && g.lvl != nil && g.oktoTableAt(gu) != nil
}

// oktoTableAt: the long table whose drinking spots (in front of its bench) gu stands at, nil if none.
func (g *Game) oktoTableAt(gu *Guest) *Prop {
	for _, p := range g.lvl.Props {
		if p.Name == "okt_table" && !p.gone && gu.pos.Y >= p.Y && gu.pos.Y-p.Y <= 18 && math.Abs(gu.pos.X-p.X) <= 48 {
			return p
		}
	}
	return nil
}

// oktoTableDance: called when a guest finishes a drink (game.go). In the OKTOBERFEZT, a guest who drank at a long
// table may climb on it and dance a while: the plain dance state where he stands (no new collisions, no path) and a
// drawing lift (pevFx.lift, pe_fx.go) that puts his feet on the table top.
func (g *Game) oktoTableDance(gu *Guest) {
	if g.lvl == nil || g.lvl.Def == nil || g.lvl.Def.Title != oktoberTitle || g.stealth {
		return
	}
	if gu.state != gIdle || gu.out() || gu.seat != nil || gu.poison > 0 || g.pevTaken(gu) || g.oktoTableAt(gu) == nil {
		return
	}
	if oktoDice().Float64() >= oktoTableDanceP {
		return
	}
	gu.state, gu.timer, gu.path, gu.moving = gDance, oktoTableDanceSecs, nil, false
	pevFxOf(gu).lift = oktoTableLift
}
