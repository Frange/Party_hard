package game

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// COMISARÍA (v1.5.0, EN "PRECINCT"): the retirement party of the police chief, in the yard of a red-brick police
// station. It takes the place of the old FESTIVAL (index 11 of campaignLevels): the SAME index and the same internal
// icon "festival" (Progress.Medals, won_11, the album and the editor key c12_festival stay as they were, like
// BARCELONA kept "ranch"): nothing to migrate, no CampaignRev. An editor correction saved for the old festival is
// ignored (staleOverride, barcelona.go). The festival generator (genFestival, gen2.go) is no longer in the campaign
// nor in the random mode (its kind only stays for the editor's list of generators and the old tests).
//
// The map (960x540):
//   - top: the station building. The upper storey and the roof are a painted band nobody walks into (the floor
//     "comisaria", comisaria_backdrop.go: brick, windows, the air conditioning on the roof and the big POLICÍA /
//     POLICE sign, painted in the language of the menu). Under it the ground floor is the hall of the party (tiles):
//     the bar, the small dance floor with the DJ, the buffet, two tables, the fuse box and the toilets (WC room in the
//     corner). FOUR ways out (main door with its steps, the office door, a side door on each side) and never fewer
//     than two (TestBuildingsHaveTwoExits).
//   - the yard: paving with the long tables of the farewell under the garlands, the punch, the barbecue (a trap), the
//     two flags by the steps, benches and lamps; two car parks of asphalt with painted bays: the patrol cars of the
//     five units (police, FBI, army, SWAT and Pawer Rangers, the same cars of vehart.go) with their lights flashing.
//   - the iron fence with brick posts all around; at the bottom the street (genStreetGates): the main gate with the
//     guard booth, the raised barrier and STOP painted on the ground, and a pedestrian gate at the left. Start is on
//     the street, in front of the main gate.
//
// THE STAFF (comisariaStaff): the 10 guards of the level wear the uniforms of the five units, two of each (police,
// FBI, army, SWAT, rangers; the same looks as the units that come with the stars, copCSFor). They ARE guards (rule of
// their own, documented): they patrol their rounds, they do nothing until they see a crime, a body or a suspect, and
// then they act with the ordinary guard rules (chase, catch; the witnesses still call the police and the stars bring
// the usual groups by car: those groups are NOT the staff, so the "one group per star / once per party" rules of
// police_groups.go are untouched). They count in the kill target like every guard; no extra special guard joins them.
// The level is not a big-crowd party (cap.go): ~46-49 guests + 10 staff, under the hard ceiling of 70.
// ---------------------------------------------------------------------------

const (
	comisariaTitle = "COMISARÍA"
	comIcon        = "festival" // the internal icon (Def.Icon) kept from the party it replaced: saves, medals, editor key
	comStaffN      = 10         // the staff: two guards of each of the five units

	comBackX0 = 150.0 // the painted upper storey of the station (void)
	comBackX1 = 810.0
	comBackH  = 100.0
	comFrontY = 222.0 // the front wall of the ground floor (12 px thick)
)

// landmarks (the tests use them too)
var (
	comMainDoor = [2]float64{452, 508} // the main door in the front wall
	comOffDoor  = [2]float64{650, 694} // the office door in the front wall
	comSideDoor = [2]float64{170, 212} // the side doors (left and right walls), y range
	comPedGate  = [2]float64{40, 120}  // the pedestrian gate in the street fence
)

// comCarSpots: where the patrol cars park (x, y, unit).
var comCarSpots = [][3]float64{
	{878, 286, unitPolice}, {878, 330, unitFBI}, {878, 374, unitMilitary}, {878, 418, unitSWAT},
	{76, 300, unitRangers}, {76, 344, unitPolice}, {76, 388, unitFBI},
}

func genComisaria(rng *rand.Rand) *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: comisariaTitle, Intro: "Jubilación del comisario: tarta, discursos y diez agentes de guardia.",
		W: 960, H: 540, Sky: "none", Police: "car", Tint: color.RGBA{6, 12, 40, 70},
		Guests: 46 + rng.Intn(4), CellSize: 16,
	}
	frontX := 600 + math.Round(rng.Float64()*40) // the main gate, on the right half (the cars drive in to the car park)
	d.Floors = []Floor{
		F(0, 0, 960, 452, "pave"),
		F(comBackX0, 0, comBackX1-comBackX0, comBackH, "comisaria"),                // the painted upper storey (comisaria_backdrop.go)
		F(comBackX0, comBackH, comBackX1-comBackX0, comFrontY+12-comBackH, "tile"), // the hall of the ground floor
		F(160, comBackH, 80, 72, "white"),                                          // the toilets
		F(16, 270, 122, 150, "asphalt"),                                            // the car parks
		F(818, 256, 128, 184, "asphalt"),
	}
	d.Walls = walls(
		[]Wall{{R(comBackX0, 0, comBackX1-comBackX0, comBackH), WallVoid}},
		hw(0, comBackX0, 0, 12, WallFence), hw(comBackX1, 960, 0, 12, WallFence),
		vw(0, 0, 452, 10, WallFence), vw(950, 0, 452, 10, WallFence),
		// the ground floor: brick, two doors in the front wall and one in each side wall
		hw(comBackX0, comBackX1, comFrontY, 12, WallBrick, comMainDoor, comOffDoor),
		vw(comBackX0, comBackH, comFrontY+12, 10, WallBrick, comSideDoor),
		vw(comBackX1-10, comBackH, comFrontY+12, 10, WallBrick, comSideDoor),
		// the toilets in the back corner, their door to the hall
		vw(240, comBackH, 180, 8, WallPlaster, [2]float64{130, 166}),
		hw(160, 248, 172, 8, WallPlaster),
	)
	genStreetGates(d, frontX, comPedGate)
	var props []PropInst
	pl := &genPlacer{rng: rng, out: &props}
	pl.avoid = append(pl.avoid, Vec{frontX, 420}, Vec{frontX, 380})

	// ---- the hall: bar, DJ and dance floor, buffet, tables, fuse box, the toilets
	pl.at("bar", 330, 136, rng.Intn(2))
	pl.at("dj", 600, 126, 0)
	pl.at("speaker", 556, 126, 0)
	pl.at("speaker", 644, 126, 0)
	d.Performers = []Perf{{Vec{600, 110}, "dj", DirDown}}
	pl.at("table", 724, 196, 0)
	pl.at("table", 756, 150, 0)
	pl.at("table", 300, 200, 0)
	pl.at("table", 392, 192, 0)
	pl.at("fusebox", 450, 114, 0)
	pl.at("toilet", 182, 128, 0)
	pl.at("toilet", 216, 128, 0)

	// ---- the front of the station: the steps of the main door, plants and the two flags
	pl.at("com_steps", (comMainDoor[0]+comMainDoor[1])/2, 250, 0)
	pl.at("planter", 410, 262, 1)
	pl.at("planter", 556, 262, 1)
	pl.at("flagpole", 356, 270, flagSpain)
	pl.at("flagpole", 600, 270, flagSpain)

	// ---- the farewell in the yard: long tables under the garlands, barbecue, balloons, benches, lamps (the punch stands in
	// front of the station, near the dance floor)
	pl.at("bunting", 300, 300, 0)
	pl.at("longtable", 300, 336, 0)
	pl.at("longtable", 300, 392, 1)
	pl.at("punch", 660, 284, rng.Intn(2)) // in front of the station, near the dance floor (TestPunchBowlsAreCentral)
	pl.at("buffet", 566, 396, rng.Intn(2))
	pl.at("bbq", 200, 400, 0)
	pl.at("balloons", 470, 300, 0)
	pl.at("balloons", 182, 300, 1)
	pl.at("bench", 700, 404, 0)
	pl.at("bench", 720, 300, 0)
	for _, p := range [][2]float64{{190, 252}, {770, 252}, {300, 436}, {420, 436}} {
		pl.at("lamp", p[0], p[1], 0)
	}
	// (no phone booth: in the police station nobody phones the police, comisaria_police.go)

	// ---- the car parks: painted bays and the patrol cars of the five units, oil stains on the asphalt
	for _, s := range comCarSpots {
		pl.at("com_bay", s[0], s[1]+6, 0)
		pl.at("com_patrol", s[0], s[1], int(s[2]))
	}
	pl.at("com_stain", 860, 244, 0)
	pl.at("com_stain", 640, 380, 1)
	pl.at("com_stain", 60, 250, 2)

	// ---- the gate: the guard booth, the raised barrier, STOP on the ground; the brick posts of the fence
	pl.at("com_booth", frontX+116, 438, 0)
	pl.at("com_barrier", frontX+86, 438, 0)
	pl.at("com_stop", frontX+4, 432, 0)
	for _, x := range []float64{24, 136, 240, 360, 480, frontX - 96, frontX + 152, 936} {
		pl.at("com_post", x, 440, 0)
	}
	for _, y := range []float64{40, 140, 240} {
		pl.at("com_post", 20, y, 0)
		pl.at("com_post", 940, y, 0)
	}

	d.Props = props
	// (the roaming areas stay clear of the ends of the guard rounds: the seat kits of buildLevel are placed in them)
	d.Roam = []Rect{
		R(260, 150, 240, 50), // the hall, by the bar
		R(500, 236, 180, 40), // in front of the station
		R(180, 270, 280, 24), // by the tables
		R(470, 330, 300, 70), // the middle of the yard
		R(30, 90, 100, 120),  // the left alley
		R(830, 90, 100, 110), // the right alley
	}
	d.Dance = []Rect{R(528, 140, 144, 66)}
	d.Floors = append(d.Floors, F(528, 140, 144, 66, "dance"))
	d.Animals = []AnimalSpawn{{"dog", Vec{620, 360}, R(480, 330, 280, 80)}} // the police dog
	// the rounds of the 10 staff (two of each unit, comisariaStaff dresses them in this order)
	d.Guards = [][]Vec{
		{{frontX - 70, 414}, {frontX + 50, 414}}, // police: the gate
		{{80, 70}, {80, 230}},                    // police: the left alley
		{{280, 206}, {440, 206}},                 // FBI: the hall
		{{880, 70}, {880, 220}},                  // FBI: the right alley
		{{520, 316}, {760, 316}},                 // army: the middle of the yard
		{{170, 424}, {400, 424}},                 // army: along the fence
		{{792, 250}, {792, 420}},                 // SWAT: by the car park
		{{260, 252}, {720, 252}},                 // SWAT: in front of the station
		{{560, 212}, {690, 212}},                 // rangers: the dance floor
		{{160, 300}, {160, 400}},                 // rangers: by the tables
	}
	d.Glows = []Glow{
		{Vec{878, 300}, color.RGBA{220, 40, 40, 150}, 70, true}, {Vec{76, 344}, color.RGBA{40, 80, 230, 150}, 70, true},
		{Vec{600, 150}, color.RGBA{200, 60, 160, 140}, 90, true},
	}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// ---- the painted upper storey (the floor "comisaria", draw.go renderBG) -------------------------------------------

var comBackImg = map[string]*ebiten.Image{} // one picture per language of the sign

// drawComisariaFloor paints the part r of the upper storey (the sign in the language of the menu).
func drawComisariaFloor(bg *ebiten.Image, r Rect) {
	lang := comSignLang()
	img := comBackImg[lang]
	if img == nil {
		img = comisariaBackdrop(lang).img()
		comBackImg[lang] = img
	}
	x0, y0 := int(math.Max(comBackX0, r.X)), int(math.Max(0, r.Y))
	x1, y1 := int(math.Min(comBackX1, r.X+r.W)), int(math.Min(comBackH, r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		return
	}
	sub := img.SubImage(image.Rect(x0-int(comBackX0), y0, x1-int(comBackX0), y1)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x0), float64(y0))
	bg.DrawImage(sub, op)
}

// comSignLang: "en" when the menu is in English (the sign then says POLICE), else "es" (POLICÍA).
func comSignLang() string {
	if uiLang == "en" {
		return "en"
	}
	return "es"
}

// comisariaStale: an editor correction saved for the old FESTIVAL (same key c12_festival) would lay the festival's
// stage and tents over the station: it is ignored (the file stays on disk, untouched).
func comisariaStale(la *LevelAsset, icon string) bool {
	return icon == comIcon && la != nil && la.Meta.Title != "" && la.Meta.Title != comisariaTitle
}

// comisariaLevel: is def the police station?
func comisariaLevel(def *LevelDef) bool {
	return def != nil && (def.Title == comisariaTitle || def.Icon == comIcon)
}

// comisariaStaff dresses the guards of the station as the staff: the first comStaffN ordinary guards, two of each unit
// in the order of copForces (police, FBI, army, SWAT, rangers), with the looks of the units (copCSFor: the same
// uniforms the player meets when the stars rise, army and SWAT with their machine guns). No extra special guard.
func (g *Game) comisariaStaff(def *LevelDef) {
	if !comisariaLevel(def) {
		return
	}
	out := g.guards[:0]
	n := 0
	for _, gd := range g.guards {
		if gd.special && gd.vip == 0 {
			continue // the staff is exactly the ten
		}
		if gd.vip == 0 && n < comStaffN {
			unit := n / 2
			if cs := g.copCSFor(&Cop{kind: unit, alt: n % 2}); cs != nil {
				gd.cs = cs
			}
			gd.staff = unit + 1
			n++
		}
		out = append(out, gd)
	}
	g.guards = out
}

// comStaffCount: how many staff guards of each unit the party has (alive or not).
func (g *Game) comStaffCount() [5]int {
	var n [5]int
	for _, gd := range g.guards {
		if gd.staff > 0 && gd.staff <= len(n) {
			n[gd.staff-1]++
		}
	}
	return n
}

// comStaffSees: the rule of their own of the staff (called by updateGuard once a guard sees the player). An ordinary
// guard (staff 0) grows suspicious of anybody he sees, as always. The staff of the station are off duty at the party:
// they only care when the player is a suspect (the cuffs of the police search show), carries a body, or is seen
// stabbing somebody; a stab seen is enough to react at once (the stab lasts a fraction of a second).
func (g *Game) comStaffSees(gd *Guard, p *Player) bool {
	if gd.staff == 0 {
		return true
	}
	if p.stabT > 0 {
		gd.sight = math.Max(gd.sight, comStaffReact)
		return true
	}
	return p.carrying != nil || g.isSuspectP(p)
}

// comStaffReact: the suspicion at which a guard reacts (updateGuard: gdReact at 1.6).
const comStaffReact = 1.6
