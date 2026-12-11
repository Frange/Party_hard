package game

import (
	"image/color"
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// DJ EXPRESO, the boss of the ESTACIÓN DE TREN (boss_core.go). A proper name of our own (expreso = the fast train): no real person
// is named. A ticket inspector's uniform with brass buttons, a cap with wings, a moustache, a huge whistle round his neck and a
// pocket watch. His booth is the loudspeaker post of the platform: a steel deck in the middle of the upper platform, a horn speaker
// on each side, two boards of departures, a clock, a counter and a yellow and black chain all round.
//
//   phase 1 "Primer aviso":   trains, suitcases, sleepy passengers                    (life 12..9)   electro swing
//   phase 2 "Hora punta":     + steam whistle, turnstile                               (life 8..5)    drum and bass
//   phase 3 "Último tren":    all of them, faster, two trains at once                  (life 4..1)    breakbeat
// The attacks (boss_train_fx.go) all warn first. Row 18 of the list of parties, part of the normal campaign (live).
// In the fight the fences of the tracks go (the ambient trains stop for good: only his own run), the two gaps of the wall of the
// hall and the gate of the street are closed with barriers, and when he jumps every prop goes too (boss_arena.go).
// ---------------------------------------------------------------------------

const (
	bossTrainID = "expreso"
	trainIcon   = "train"
)

var trainBossHome = Vec{480, 202} // the DJ plays in the middle of the loudspeaker post

var bossTrain = &bossDef{
	id: bossTrainID, row: 19, live: true, name: "DJ EXPRESO", hp: 22, pts: 33, hp2: bossTwoPlayerHP, cuts: []int{15, 8},
	phases: []bossPhaseDef{
		{name: "FASE 1: PRIMER AVISO", attacks: []bossAtk{baTrain, baSuitcases, baSleepers, baPlatforms}, idle: 1.1, dancers: 2},
		{name: "FASE 2: HORA PUNTA", attacks: []bossAtk{baTrain, baSuitcases, baSteam, baSleepers, baTurnstile, baSteam, baPlatforms, baCrossing}, idle: 0.9, dancers: 3},
		{name: "FASE 3: ÚLTIMO TREN", attacks: []bossAtk{baTrain, baSteam, baTurnstile, baSuitcases, baSleepers, baTrain, baTurnstile, baPlatforms, baCrossing}, idle: 0.7, dancers: 3},
	},
	songs:    []string{trainSongStyle(0), trainSongStyle(1), trainSongStyle(2)},
	levelIdx: func() int { return campaignIdx(trainIcon) },
	home:     trainBossHome,
	land:     Vec{480, 258},
	arena:    Rect{24, 128, 912, 308},
	stage:    Rect{420, 168, 120, 64},
	start:    Vec{330, 394},
	spots:    []Vec{{300, 394}, {660, 394}},
	keep:     []string{"boss_train_stage", "boss_train_booth", "boss_train_fence", "boss_train_gate"},
	seals: []bossSeal{{"boss_train_fence", 514, 454}, // the gate of the street (x 429..599)
		{"boss_train_gate", 195, 122}, {"boss_train_gate", 765, 122}}, // the two openings of the wall of the hall
	level: trainBossLevel,
	look:  trainBossLook,
	jump:  trainJump,
	tick:  trainTick,
	items: trainItems,
	clear: trainClear,
	hints: [baN][2]string{
		baTrain:     {"Si suena la bocina, sal de la vía.", "If the horn sounds, get off the track."},
		baSuitcases: {"Las maletas caen en los círculos rojos que se cierran: sal de ellos.", "The suitcases land in the red circles that close: leave them."},
		baSteam:     {"El vapor sale en cono hacia ti: aparta de lado o ponte a su espalda.", "The steam comes out in a cone at you: step aside or get behind him."},
		baTurnstile: {"Las barras del torno giran despacio: manténte lejos de ellas.", "The bars of the turnstile turn slowly: keep away from them."},
		baSleepers:  {"Los pasajeros caen de un golpe, y no cuentan para ganar.", "Passengers fall in one blow, and they do not count towards winning."},
		baScream:    {"El grito no hace daño: aprovecha que se queda mareado.", "The scream does no harm: use it, he is left dizzy."},
	},
	hint: [2]string{"Se le puede dar en todo momento: cuando huya, ve a por él.", "You can hit him at any moment: when he runs off, go after him."},
}

func init() {
	bossRegister(bossTrain)
	for k, v := range map[string]string{
		"FASE 1: PRIMER AVISO": "PHASE 1: FIRST CALL",
		"FASE 2: HORA PUNTA":   "PHASE 2: RUSH HOUR",
		"FASE 3: ÚLTIMO TREN":  "PHASE 3: LAST TRAIN",
		"Su puesto de megafonía está protegido: acaba con todos los invitados primero.": "His loudspeaker post is protected: finish off every guest first.",
	} {
		langDataEN[k] = v
	}
}

// trainBossLook: DJ Expreso.
func trainBossLook(r *rand.Rand) CharSpec {
	s := genericSpec(r)
	s.Name, s.DisplayName = "", ""
	s.Female, s.Bust, s.Hips, s.Makeup = false, 0, 0, false
	s.Skin = hx(0xd8a078)
	s.Hair2, s.Hair = HairShort, hx(0x3a2a1c)
	s.Glasses, s.Beard = GlassRound, BeardMustache
	s.Hat, s.HatCol, s.Mask, s.Cape = HatCap, hx(0x1a2a5a), color.RGBA{}, color.RGBA{}
	s.Susp = hx(0xf0c030)
	s.Top, s.Shirt, s.Shirt2, s.Pattern = TopUniform, hx(0x1a2a5a), hx(0xf0c030), 0
	s.Accent = hx(0xf0c030)
	s.Bottom, s.Pants, s.Shoes = BotPants, hx(0x1a2a5a), hx(0x15151b)
	s.Body, s.Head, s.Stature = BodyBig, HeadBig, 0
	s.Carry, s.Weapon, s.Ride, s.Face = 0, 0, 0, 1
	return s
}

// trainBossLevel: the ESTACIÓN DE TREN for the fight: the DJ of the hall and his speakers go (and what stands where the booth will),
// and on the upper platform, in the middle, there is a steel deck with the loudspeaker post and the DJ on it. The fences of the
// tracks stay until he jumps (trainJump): the party before is the normal one.
func trainBossLevel(base *LevelDef) *LevelDef {
	d := *base
	d.Props = nil
	zone := Rect{396, 140, 168, 140}
	for _, p := range base.Props {
		if p.Kind == "dj" || p.Kind == "speaker" || zone.Has(p.X, p.Y) {
			continue
		}
		d.Props = append(d.Props, p)
	}
	d.Props = append(d.Props, PropInst{Kind: "boss_train_stage", X: 480, Y: 232}, PropInst{Kind: "boss_train_booth", X: 480, Y: 232})
	d.Performers = []Perf{{trainBossHome, "dj", DirDown}}
	d.Dance = []Rect{R(410, 240, 140, 14)}
	d.Intro = "Su puesto de megafonía está protegido: acaba con todos los invitados primero."
	return &d
}

// ---- the music: one song per phase ---------------------------------------------------------------------------------------

var bossTrainRecipes = [3]thRecipe{
	{name: "Primer aviso (electro swing)", bpm: 120, meter: 4, tonic: "F", mode: "major", progA: "1 6 2 5", progB: "4 5 1 6",
		lead: "clarinet", lead2: "brass", busy: 2, swing: 1, comp: "piano", compPat: "offbeat", bass: "pizz", bassPat: "walk", groove: "swing", fx: "W", seed: 6721},
	{name: "Hora punta (drum and bass)", bpm: 170, meter: 4, tonic: "A", mode: "minor", progA: "1 1 6 7", progB: "6 7 1 5",
		lead: "saw", lead2: "square", busy: 2, comp: "saw", compPat: "arp16", pad: "pad", bass: "sub", bassPat: "sync", groove: "breaks", fx: "W", seed: 6722},
	{name: "Último tren (breakbeat)", bpm: 160, meter: 4, tonic: "G", mode: "dorian", progA: "1 4 1 5", progB: "6 7 1 4",
		lead: "square", lead2: "brass", busy: 2, comp: "epiano", compPat: "stabs", bass: "synbass", bassPat: "octave", groove: "funk", fx: "W", seed: 6723},
}

func trainSongStyle(i int) string { return "th_bosstrain_" + itoa(i) }

func init() {
	for i, rc := range bossTrainRecipes {
		genreSongs[trainSongStyle(i)] = composeTheme(rc)
	}
}

// ---- the platform, the post and the barriers (props) ----------------------------------------------------------------------

const trainGateW = 270

func init() {
	pk := propKinds
	pk["boss_train_stage"] = &PropKind{W: bossStageW, H: bossStageH, FW: 4, FH: 3, NoSolid: true, SortOff: -300, Draw: drawTrainStage}
	pk["boss_train_booth"] = &PropKind{W: bossBoothW, H: bossBoothH, FW: 120, FH: 64, Draw: drawTrainBooth}
	pk["boss_train_fence"] = &PropKind{W: bossFenceW, H: bossFenceH, FW: bossFenceW, FH: 10, Draw: drawTrainBarrier(bossFenceW)}
	pk["boss_train_gate"] = &PropKind{W: trainGateW, H: bossFenceH, FW: trainGateW, FH: 10, Draw: drawTrainBarrier(trainGateW)}
	overlayKinds["boss_train_stage"] = true
}

var (
	trSteel, trSteelD, trSteelL = rgb(0x5a6a80), rgb(0x2e3846), rgb(0x8a9ab0)
	trYellow, trBlack           = rgb(0xf0c030), rgb(0x15151b)
	trBrass                     = rgb(0xd8a840)
)

// drawTrainBarrier: a yellow and black barrier (w px wide) with chain posts, for the gate and the openings of the hall.
func drawTrainBarrier(w int) func(b *pixBuf, v int) {
	return func(b *pixBuf, v int) {
		for y := bossFenceH - 12; y < bossFenceH-2; y++ {
			for x := 3; x < w-3; x++ {
				c := trYellow
				if ((x+y)/6)%2 == 0 {
					c = trBlack
				}
				if y == bossFenceH-12 || y == bossFenceH-3 {
					c = trBlack
				}
				b.set(x, y, c)
			}
		}
		for x := 3; x < w; x += maxI(40, w/6) {
			b.rect(x, 5, 3, bossFenceH-5, trSteel)
			b.rect(x, 5, 3, 1, trSteelL)
			b.rect(x-1, bossFenceH-2, 5, 2, trSteelD)
		}
		b.rect(w-6, 5, 3, bossFenceH-5, trSteel)
		for x := 6; x < w-6; x += 8 { // the lamps on top
			c := rgb(0xff6050)
			if (x/8)%2 == 1 {
				c = rgb(0xfff0a0)
			}
			b.set(x, bossFenceH-15, c)
			b.set(x+1, bossFenceH-15, c)
		}
	}
}

// drawTrainStage: the steel deck of the post: diamond plate, yellow safety edge, a ticket-punch emblem in the middle.
func drawTrainStage(b *pixBuf, v int) {
	W := bossStageW
	top, face := 8, 60
	for y := top; y < face; y++ {
		for x := 4; x < W-4; x++ {
			c := rgb(0x4a5668)
			if ((x/4)+(y/3))%2 == 0 {
				c = rgb(0x566478)
			}
			b.set(x, y, c)
		}
	}
	for x := 4; x < W-4; x++ { // the yellow edge with its stripes
		c := trYellow
		if (x/6)%2 == 0 {
			c = trBlack
		}
		b.set(x, top, c)
		b.set(x, top+1, c)
		b.set(x, face-2, c)
		b.set(x, face-1, c)
	}
	for y := top; y < face; y++ {
		b.set(4, y, trYellow)
		b.set(W-5, y, trYellow)
	}
	cx, cy := float64(W)/2, 34.0 // the emblem: a brass wheel with its spokes
	b.ellipse(cx, cy, 20, 8, trBrass)
	b.ellipse(cx, cy, 17, 6.5, rgb(0x2e3846))
	for k := 0; k < 8; k++ {
		a := float64(k) * math.Pi / 4
		for r := 0.0; r < 17; r += 0.5 {
			b.set(int(cx+math.Cos(a)*r), int(cy+math.Sin(a)*r*0.38), trBrass)
		}
	}
	b.ellipse(cx, cy, 4, 1.8, trBrass)
	b.rect(4, face, W-8, bossStageH-face, rgb(0x20262f))
	for x := 5; x < W-5; x++ {
		c := trYellow
		if (x/4)%2 == 1 {
			c = rgb(0xff6050)
		}
		b.set(x, face+3, c)
		b.set(x, face+4, shade(c, 0.7))
	}
	b.rect(4, bossStageH-1, W-8, 1, rgb(0x0a0c10))
}

// drawTrainBooth: the loudspeaker post: a horn speaker on each side, two boards of departures and a clock over the desk, the
// ticket counter with its brass rail and the yellow and black chain. The middle (where the DJ stands) stays transparent.
func drawTrainBooth(b *pixBuf, v int) {
	amber := rgb(0xffb030)
	// the horn speakers: a post, a bell that opens outwards
	for _, x0 := range []int{12, 102} {
		b.rect(x0+10, 40, 4, 32, trSteelD)
		b.rect(x0+10, 40, 1, 32, trSteelL)
		b.rect(x0+4, 68, 16, 4, trSteelD)
		out := 1
		if x0 > 60 {
			out = -1
		}
		for r := 0; r < 14; r++ { // the bell: a cone that opens
			h := 3 + r
			x := x0 + 12 + out*(-7+r)
			b.rect(x, 32-h/2, 1, h, []color.RGBA{trBrass, shade(trBrass, 0.85)}[r%2])
		}
		b.ellipse(float64(x0+12+out*7), 32, 2.5, 8.5, shade(trBrass, 1.15))
		b.ellipse(float64(x0+12+out*7), 32, 1.5, 6.5, rgb(0x15151b))
		b.rect(x0+8, 22, 8, 6, trSteel) // the driver
		b.rect(x0+8, 22, 8, 1, trSteelL)
	}
	// the girder over the desk with two boards of departures and the clock
	b.rect(34, 6, 68, 3, trSteel)
	b.rect(34, 6, 68, 1, trSteelL)
	b.rect(34, 9, 68, 1, trSteelD)
	for x := 34; x < 102; x += 6 {
		b.line(x, 9, x+3, 11, trSteelD)
		b.line(x+3, 11, x+6, 9, trSteelD)
	}
	for _, x := range []int{38, 80} { // the boards: black, with rows of amber lights
		b.rect(x, 11, 20, 9, trBlack)
		b.rect(x, 11, 20, 1, trSteel)
		for r := 0; r < 3; r++ {
			for k := 0; k < 4; k++ {
				b.rect(x+2+k*4+r%2*2, 13+r*2, 2, 1, amber)
			}
		}
	}
	b.ellipse(68, 14, 6, 6, trBrass) // the clock (hung between the boards, above his head)
	b.ellipse(68, 14, 5, 5, rgb(0xf4f0e0))
	b.line(68, 14, 68, 10, trBlack)
	b.line(68, 14, 71, 15, trBlack)
	// the counter: steel top, wood front, a brass rail, two ticket machines
	b.rect(34, 52, 68, 6, trSteelL)
	b.rect(34, 52, 68, 1, rgb(0xc8d4e4))
	b.rect(34, 58, 68, 16, rgb(0x6a3e22))
	b.rect(34, 58, 68, 1, rgb(0x2a160a))
	b.rect(34, 62, 68, 2, trBrass)
	for x := 40; x < 100; x += 17 {
		b.rect(x, 66, 1, 8, rgb(0x2a160a))
	}
	b.rect(34, 74, 68, 1, rgb(0x2a160a))
	for _, cx := range []float64{47, 89} { // the two turntables, on the counter
		b.ellipse(cx, 54.5, 8, 2.6, rgb(0x0a0a10))
		b.ellipse(cx, 54.3, 6, 1.9, rgb(0x2a2a36))
		b.ellipse(cx, 54.2, 1.6, 0.8, trBrass)
	}
	b.rect(62, 51, 12, 4, rgb(0x2a2a36))
	for i := 0; i < 4; i++ {
		b.set(63+i*3, 52, []color.RGBA{amber, rgb(0xff6050), amber, rgb(0x80f0a0)}[i])
	}
	b.rect(8, bossBoothH-1, 121, 1, rgb(0x0a0c10))
	// the chain: yellow posts and a black and yellow chain on the front and the sides
	for _, p := range [][2]int{{8, 84}, {44, 84}, {92, 84}, {128, 84}, {8, 58}, {128, 58}, {8, 34}, {128, 34}} {
		b.rect(p[0]-1, p[1]-12, 2, 12, trYellow)
		b.set(p[0]-1, p[1]-13, shade(trYellow, 1.3))
		b.set(p[0], p[1]-13, shade(trYellow, 1.3))
		b.rect(p[0]-2, p[1]-1, 4, 1, shade(trYellow, 0.7))
	}
	for _, seg := range [][4]int{{8, 84, 44, 84}, {44, 84, 92, 84}, {92, 84, 128, 84}, {8, 58, 8, 84}, {128, 58, 128, 84}, {8, 34, 8, 58}, {128, 34, 128, 58}} {
		x0, y0, x1, y1 := seg[0], seg[1]-9, seg[2], seg[3]-9
		n := maxI(absI(x1-x0), absI(y1-y0))
		for i := 0; i <= n; i++ {
			t := float64(i) / float64(maxI(1, n))
			sag := int(math.Round(math.Sin(t*math.Pi) * 2))
			x := x0 + int(math.Round(float64(x1-x0)*t))
			y := y0 + int(math.Round(float64(y1-y0)*t))
			if x0 != x1 {
				y += sag
			}
			c := trBlack
			if (i/3)%2 == 0 {
				c = trYellow
			}
			b.set(x, y, c)
			if y0 == y1 {
				b.set(x, y+1, shade(c, 0.7))
			}
		}
	}
}
