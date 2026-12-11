package game

import (
	"image/color"
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// DJ VENTISCA, the boss of the ESTACIÓN DE ESQUÍ (boss_core.go). A proper name of our own (ventisca = blizzard): no real person is
// named. White parka with a fur hood, mirrored ice-blue goggles and a frosty beard. His booth is a wooden chalet in the very middle
// of the snow field, with a log tower and a speaker on each side, a string of lights and an orange ski-run barrier all round.
//
//   phase 1 "Pista azul":       snowballs, snowmen, avalanche                          (life 10..8)   mountain eurodance
//   phase 2 "Ventisca":         + ice, slalom                                          (life 7..5)    icy trance
//   phase 3 "Cero absoluto":    all of them, faster                                    (life 4..1)    hardstyle
// The attacks (boss_ski_fx.go) all warn first. Row 11 of the list of parties, part of the normal campaign (live).
// In the fight the rink of the chalet loses its rails (the field is open: nobody gets stuck), the chalet of the party and its
// igloo go (the booth takes their place) and, when he jumps, every prop goes too (boss_arena.go).
// ---------------------------------------------------------------------------

const bossSkiID = "ventisca"

var skiBossHome = Vec{480, 270} // the DJ plays in the middle of the chalet

var bossSki = &bossDef{
	id: bossSkiID, row: 12, live: true, name: "DJ VENTISCA", hp: 15, pts: 40, hp2: bossTwoPlayerHP, cuts: []int{11, 6},
	phases: []bossPhaseDef{
		{name: "FASE 1: PISTA AZUL", attacks: []bossAtk{baSnowballs, baSnowmen, baAvalanche, baSnowflake}, idle: 1.1, dancers: 2},
		{name: "FASE 2: VENTISCA", attacks: []bossAtk{baSnowballs, baAvalanche, baIceBlast, baSnowmen, baSlalom, baSnowflake, baIcicles}, idle: 0.9, dancers: 3},
		{name: "FASE 3: CERO ABSOLUTO", attacks: []bossAtk{baAvalanche, baIceBlast, baSlalom, baSnowballs, baSnowmen, baSlalom, baIceBlast, baSnowflake, baIcicles}, idle: 0.7, dancers: 3},
	},
	songs:    []string{skiSongStyle(0), skiSongStyle(1), skiSongStyle(2)},
	levelIdx: func() int { return campaignIdx(skiIcon) },
	home:     skiBossHome,
	land:     Vec{480, 322},
	arena:    Rect{20, 20, 920, 416},
	stage:    Rect{420, 236, 120, 64},
	start:    Vec{330, 384},
	spots:    []Vec{{300, 330}, {660, 330}},
	keep:     []string{"boss_ski_stage", "boss_ski_chalet", "boss_ski_fence"},
	seals:    []bossSeal{{"boss_ski_fence", 552, 454}}, // the gate of the south fence (x 467..637): closed during the fight
	level:    skiBossLevel,
	look:     skiBossLook,
	jump:     skiJump,
	tick:     skiTick,
	items:    skiItems,
	clear:    skiClear,
	hints: [baN][2]string{
		baSnowballs: {"Las bolas de nieve ruedan por los carriles con flechas: sal del carril.", "The snowballs roll along the lanes with arrows: step out of the lane."},
		baAvalanche: {"Cuando el suelo se oscurezca en columnas, sal de ellas.", "When the floor goes dark in columns, get out of them."},
		baIceBlast:  {"Si un círculo azul se cierra a tus pies, sal: el hielo hace resbalar.", "If a blue circle closes at your feet, leave: the ice makes you slide."},
		baSnowmen:   {"Los muñecos de nieve caen de un golpe, y no cuentan para ganar.", "Snowmen fall in one blow, and they do not count towards winning."},
		baSlalom:    {"Apártate del raíl rojo: se lanza esquiando y acaba estrellado.", "Get off the red rail: he skis down it and ends up crashed."},
		baScream:    {"El grito no hace daño: aprovecha que se queda mareado.", "The scream does no harm: use it, he is left dizzy."},
	},
	hint: [2]string{"Se le puede dar en todo momento: cuando huya, ve a por él.", "You can hit him at any moment: when he runs off, go after him."},
	twin: true, look2: skiTwinLook, // v1.9.204: a pair of twins (boss_twin.go)
}

func init() {
	bossRegister(bossSki)
	for k, v := range map[string]string{
		"FASE 1: PISTA AZUL":    "PHASE 1: BLUE RUN",
		"FASE 2: VENTISCA":      "PHASE 2: BLIZZARD",
		"FASE 3: CERO ABSOLUTO": "PHASE 3: ABSOLUTE ZERO",
		"Su cabina es un chalet protegido: acaba con todos los invitados primero.": "His booth is a protected chalet: finish off every guest first.",
	} {
		langDataEN[k] = v
	}
}

// skiIcon: the internal icon (Def.Icon) of the ESTACIÓN DE ESQUÍ in the campaign table.
const skiIcon = "snow"

// skiBossLook: DJ Ventisca.
func skiBossLook(r *rand.Rand) CharSpec {
	s := genericSpec(r)
	s.Name, s.DisplayName = "", ""
	s.Female, s.Bust, s.Hips, s.Makeup = false, 0, 0, false
	s.Skin = hx(0xe8b898)
	s.Hair2, s.Hair = HairShort, hx(0xdfe8f2)
	s.Glasses, s.Beard = GlassShades, BeardFull
	s.Hat, s.HatCol, s.Mask, s.Cape, s.Susp = HatUshanka, hx(0xf4f8ff), color.RGBA{}, color.RGBA{}, color.RGBA{}
	s.Top, s.Shirt, s.Shirt2, s.Pattern = TopHoodie, hx(0xf4f8ff), hx(0x8cd8ff), 0
	s.Bottom, s.Pants, s.Shoes = BotPants, hx(0x3a78c8), hx(0xf08020)
	s.Body, s.Head, s.Stature = BodyBig, HeadBig, 0
	s.Carry, s.Weapon, s.Ride, s.Face = 0, 0, 0, 1
	return s
}

// skiBossLevel: the ESTACIÓN DE ESQUÍ for the fight: the chalet, its DJ and its speakers go (and whatever stands where the booth
// will), the rails of the rink go (it stays as a frozen patch: the field is open), and in the middle of the snow there is a wooden
// platform with the chalet-booth and the DJ on it. The rest is the same party: the same trees, the same street.
func skiBossLevel(base *LevelDef) *LevelDef {
	d := *base
	d.Props = nil
	zone := Rect{396, 200, 168, 150}
	for _, p := range base.Props {
		switch p.Kind {
		case "chalet", "dj", "speaker", "goalv", "goal", "igloo":
			continue
		}
		if zone.Has(p.X, p.Y) {
			continue
		}
		d.Props = append(d.Props, p)
	}
	d.Props = append(d.Props, PropInst{Kind: "boss_ski_stage", X: 480, Y: 300}, PropInst{Kind: "boss_ski_chalet", X: 480, Y: 300})
	d.Walls = nil
	for _, w := range base.Walls {
		if w.Style != WallRail {
			d.Walls = append(d.Walls, w)
		}
	}
	d.Doors = nil
	for _, dr := range base.Doors { // the gates of the rails of the rink go with them
		if !(Rect{540, 220, 360, 170}).Has(dr.R.X, dr.R.Y) {
			d.Doors = append(d.Doors, dr)
		}
	}
	d.Performers = []Perf{{skiBossHome, "dj", DirDown}}
	d.Dance = []Rect{R(410, 312, 140, 40)}
	d.Intro = "Su cabina es un chalet protegido: acaba con todos los invitados primero."
	return &d
}

// ---- the music: one song per phase ---------------------------------------------------------------------------------------

var bossSkiRecipes = [3]thRecipe{
	{name: "Pista azul (eurodance de montaña)", bpm: 128, meter: 4, tonic: "C", mode: "major", progA: "1 5 6 4", progB: "4 5 3 6",
		lead: "celesta", lead2: "saw", busy: 1, comp: "piano", compPat: "stabs", bass: "synbass", bassPat: "octave", groove: "four", fx: "B", seed: 6711},
	{name: "Ventisca (trance gélido)", bpm: 140, meter: 4, tonic: "F#", mode: "minor", progA: "1 6 3 7", progB: "6 7 1 5",
		lead: "saw", lead2: "flute", busy: 2, comp: "saw", compPat: "arp16", pad: "strings", bass: "sub", bassPat: "eighths", groove: "drive", fx: "B", seed: 6712},
	{name: "Cero absoluto (hardstyle)", bpm: 160, meter: 4, tonic: "B", mode: "phryg", progA: "1 2 1 7", progB: "6 3 2 1",
		lead: "dist", lead2: "saw", busy: 2, comp: "dist", compPat: "chug", bass: "ebass", bassPat: "gallop", groove: "blast", fx: "B", seed: 6713},
}

func skiSongStyle(i int) string { return "th_bossski_" + itoa(i) }

func init() {
	for i, rc := range bossSkiRecipes {
		genreSongs[skiSongStyle(i)] = composeTheme(rc)
	}
}

// ---- the platform, the chalet and the fence (props) ----------------------------------------------------------------------

func init() {
	pk := propKinds
	pk["boss_ski_stage"] = &PropKind{W: bossStageW, H: bossStageH, FW: 4, FH: 3, NoSolid: true, SortOff: -300, Draw: drawSkiStage}
	pk["boss_ski_chalet"] = &PropKind{W: bossBoothW, H: bossBoothH, FW: 120, FH: 64, Draw: drawSkiChalet}
	pk["boss_ski_fence"] = &PropKind{W: bossFenceW, H: bossFenceH, FW: bossFenceW, FH: 10, Draw: drawSkiFence}
	overlayKinds["boss_ski_stage"] = true
}

var (
	skiWood, skiWoodD, skiWoodL = rgb(0x8a5a30), rgb(0x4e2e16), rgb(0xb47c46)
	skiSnow, skiSnowS           = rgb(0xf4f8ff), rgb(0xbcd4ec)
	skiIceC, skiOrange          = rgb(0x8cd8ff), rgb(0xff7a1a)
)

// drawSkiFence: the orange net of a ski run closes the gate during the fight: dark posts, mesh, a snowy edge.
func drawSkiFence(b *pixBuf, v int) {
	for y := bossFenceH - 16; y < bossFenceH-3; y++ { // the net
		for x := 3; x < bossFenceW-3; x++ {
			if (x+y)%4 == 0 || (x-y+64)%4 == 0 {
				b.set(x, y, skiOrange)
			}
		}
	}
	for x := 3; x < bossFenceW-3; x++ {
		b.set(x, bossFenceH-16, shade(skiOrange, 1.2))
		b.set(x, bossFenceH-3, shade(skiOrange, 0.7))
	}
	for _, x := range []int{3, bossFenceW/2 - 1, bossFenceW - 5} {
		b.rect(x, 5, 3, bossFenceH-5, rgb(0x2a2a34))
		b.rect(x, 5, 3, 1, skiSnow)
		b.rect(x-1, bossFenceH-3, 5, 3, skiSnow)
	}
	for x := 6; x < bossFenceW-6; x += 7 { // snow along the foot
		b.rect(x, bossFenceH-2, 4, 2, skiSnow)
	}
}

// drawSkiStage: the deck of the platform: planks with snow along the edges, a frozen snowflake in the middle, an ice-blue LED strip.
func drawSkiStage(b *pixBuf, v int) {
	W := bossStageW
	top, face := 8, 60
	for y := top; y < face; y++ {
		for x := 4; x < W-4; x++ {
			c := skiWood
			if (y/6)%2 == 0 {
				c = shade(skiWood, 0.9)
			}
			if (x+(y/6)*13)%29 == 0 { // the joint of a plank
				c = skiWoodD
			}
			b.set(x, y, c)
		}
	}
	for x := 4; x < W-4; x++ { // the snowy edge
		b.set(x, top, skiSnow)
		b.set(x, top+1, skiSnowS)
		b.set(x, face-1, skiIceC)
	}
	for y := top; y < face; y++ {
		b.set(4, y, skiSnow)
		b.set(W-5, y, skiSnow)
	}
	cx, cy := float64(W)/2, 34.0 // the snowflake: six arms with their forks
	for k := 0; k < 6; k++ {
		a := float64(k) * math.Pi / 3
		for r := 0.0; r < 22; r += 0.5 {
			x, y := cx+math.Cos(a)*r, cy+math.Sin(a)*r*0.4
			b.set(int(x), int(y), skiSnow)
			if r > 10 && r < 11 {
				for _, s := range []float64{-0.5, 0.5} {
					for q := 0.0; q < 5; q += 0.5 {
						b.set(int(cx+math.Cos(a+s)*(r+q)), int(cy+math.Sin(a+s)*(r+q)*0.4), skiIceC)
					}
				}
			}
		}
	}
	b.rect(4, face, W-8, bossStageH-face, rgb(0x2a1a0e))
	for x := 5; x < W-5; x++ {
		c := skiIceC
		if (x/4)%2 == 1 {
			c = rgb(0xffd860)
		}
		b.set(x, face+3, c)
		b.set(x, face+4, shade(c, 0.7))
	}
	b.rect(4, bossStageH-1, W-8, 1, rgb(0x120a04))
}

// drawSkiChalet: the booth: a log tower with a speaker on each side under a snowy roof, a string of lights, the plank desk with
// its turntables and the orange ski-run barrier. The middle (where the DJ stands) stays transparent.
func drawSkiChalet(b *pixBuf, v int) {
	bulbs := []color.RGBA{rgb(0xffd860), skiIceC, rgb(0xff6070), rgb(0x80f0a0)}
	// the log towers with their speakers
	for _, x0 := range []int{12, 102} {
		for y := 22; y < 72; y += 5 {
			b.rect(x0, y, 24, 5, skiWood)
			b.rect(x0, y, 24, 1, skiWoodL)
			b.rect(x0, y+4, 24, 1, skiWoodD)
			b.ellipse(float64(x0), float64(y)+2.5, 1.5, 2.5, skiWoodL) // the round ends of the logs
			b.ellipse(float64(x0+24), float64(y)+2.5, 1.5, 2.5, skiWoodL)
		}
		for _, cyv := range []float64{36, 58} {
			b.ellipse(float64(x0)+12, cyv, 8, 8, rgb(0x0a0a10))
			b.ellipse(float64(x0)+12, cyv, 6.5, 6.5, rgb(0x5a5a68))
			b.ellipse(float64(x0)+12, cyv, 3.5, 3.5, rgb(0x15151b))
		}
		// the little roof of the tower, with its snow and icicles
		for k := 0; k < 8; k++ {
			b.rect(x0-4+k, 14+k/2, 32-2*k, 1, skiWoodD)
		}
		b.rect(x0-4, 12, 32, 3, skiSnow)
		b.rect(x0-4, 15, 32, 1, skiSnowS)
		for x := x0 - 3; x < x0+27; x += 5 {
			b.rect(x, 16, 1, 2+(x%3), skiIceC)
		}
	}
	// the beam between the towers and the string of lights hanging from it
	b.rect(34, 8, 68, 3, skiWoodD)
	b.rect(34, 8, 68, 1, skiWoodL)
	b.rect(34, 6, 68, 2, skiSnow)
	for i, x := 0, 36; x < 100; i, x = i+1, x+6 {
		sag := int(math.Round(math.Sin(float64(x-36)/64*math.Pi) * 5))
		b.set(x, 12+sag, rgb(0x15151b))
		b.rect(x, 13+sag, 2, 2, bulbs[i%len(bulbs)])
	}
	// the desk: a plank counter with an ice-blue strip, two turntables and the mixer
	b.rect(34, 52, 68, 6, skiWoodL)
	b.rect(34, 52, 68, 1, rgb(0xd8a468))
	b.rect(34, 58, 68, 16, skiWood)
	b.rect(34, 58, 68, 1, skiWoodD)
	for x := 36; x < 100; x++ {
		c := skiIceC
		if (x/4)%2 == 1 {
			c = rgb(0xffd860)
		}
		b.set(x, 62, c)
	}
	for x := 40; x < 100; x += 17 {
		b.rect(x, 64, 1, 10, skiWoodD)
	}
	b.rect(34, 74, 68, 1, skiWoodD)
	for _, cx := range []float64{47, 89} {
		b.ellipse(cx, 54.5, 8, 2.6, rgb(0x0a0a10))
		b.ellipse(cx, 54.3, 6, 1.9, rgb(0x2a2a36))
		b.ellipse(cx, 54.2, 1.6, 0.8, skiIceC)
	}
	b.rect(62, 51, 12, 4, rgb(0x2a2a36))
	for i := 0; i < 4; i++ {
		b.set(63+i*3, 52, bulbs[i])
	}
	b.rect(8, bossBoothH-1, 121, 1, rgb(0x120a04))
	// the barrier: orange posts and a net on the front and on both sides, with snow at the feet
	for _, p := range [][2]int{{8, 84}, {44, 84}, {92, 84}, {128, 84}, {8, 58}, {128, 58}, {8, 34}, {128, 34}} {
		b.rect(p[0]-1, p[1]-12, 2, 12, rgb(0x2a2a34))
		b.rect(p[0]-1, p[1]-13, 2, 1, skiSnow)
		b.rect(p[0]-2, p[1]-1, 4, 1, skiSnow)
	}
	for _, seg := range [][4]int{{8, 84, 44, 84}, {44, 84, 92, 84}, {92, 84, 128, 84}, {8, 58, 8, 84}, {128, 58, 128, 84}, {8, 34, 8, 58}, {128, 34, 128, 58}} {
		x0, y0, x1, y1 := seg[0], seg[1]-11, seg[2], seg[3]-11
		n := maxI(absI(x1-x0), absI(y1-y0))
		for i := 0; i <= n; i++ {
			t := float64(i) / float64(maxI(1, n))
			x := x0 + int(math.Round(float64(x1-x0)*t))
			y := y0 + int(math.Round(float64(y1-y0)*t))
			b.set(x, y, skiOrange)
			if i%3 == 0 {
				b.set(x, y+1, skiOrange)
				b.set(x, y+2, shade(skiOrange, 0.8))
			}
		}
	}
}
