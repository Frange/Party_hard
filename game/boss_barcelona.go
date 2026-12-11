package game

import (
	"image/color"
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// DJ TRENCADÍS, the boss of BARCELONA (boss_core.go). A proper name of our own (trencadís is the broken-tile mosaic of the
// city): no real person is named. Tall, in a turquoise coat with a gold lining, hot pink spikes, neon glasses and a goatee.
// His booth is a raised platform in the very middle of the square, with room all round, a stack of speakers on each side,
// a truss with spotlights, a rope barrier on the front and the sides, and a shield while it is protected.
//
//   phase 1 "Calentamiento": records, fans of records, dancers          (life 10..8)   electro house
//   phase 2 "Hora punta":    + ring of bass, lasers, speakers           (life 7..5)    techno
//   phase 3 "El Drop":       + he leaps on you, the turning laser       (life 4..1)    a hard drop
// He teleports every 4 blows, he is armoured a moment after each blow and on the 3rd in a row he screams or raises a shield
// (boss_core.go). Row 3 of the list of parties, part of the normal campaign (live).
// ---------------------------------------------------------------------------

const bossBcnID = "barcelona"

var bcnBossHome = Vec{480, 300} // the DJ plays in the middle of the booth (v1.9.213: the square went down under the band, bandlower.go)

var bossBarcelona = &bossDef{
	id: bossBcnID, row: 3, live: true, name: "DJ TRENCADÍS", hp: 18, pts: 33, hp2: bossTwoPlayerHP, cuts: []int{13, 7},
	phases: []bossPhaseDef{
		{name: "FASE 1: CALENTAMIENTO", attacks: []bossAtk{baDiscs, baDancers, baFan, baMosaic}, idle: 1.1, discs: 3, dancers: 2, lanes: 7, waves: 1},
		{name: "FASE 2: HORA PUNTA", attacks: []bossAtk{baDiscs, baWoofer, baLasers, baFan, baSpeakers, baDancers, baMosaic, baEqualizer}, idle: 0.9, discs: 4, dancers: 3,
			sweeps: 1, gaps: 2, lanes: 7, waves: 1, spk: 2},
		{name: "FASE 3: EL DROP", attacks: []bossAtk{baWoofer, baLasers, baDrop, baSpin, baFan, baSpeakers, baDancers, baDrop, baMosaic, baEqualizer}, idle: 0.7, discs: 5,
			dancers: 3, sweeps: 2, gaps: 3, lanes: 9, waves: 2, spk: 3, beams: 2},
	},
	songs:    []string{bossBcnStyle(0), bossBcnStyle(1), bossBcnStyle(2)},
	levelIdx: func() int { return campaignIdx(bcnIcon) },
	home:     bcnBossHome,
	land:     Vec{480, 352},
	arena:    Rect{24, 198, 912, 236},
	stage:    Rect{420, 266, 120, 64},
	start:    Vec{330, 404},
	spots:    []Vec{{300, 342}, {660, 342}},
	keep:     []string{"bcn_mosaic"},
	seals:    []bossSeal{{"boss_fence", 539, 454}}, // the gate of the south fence (x 454..624): closed during the fight
	level:    bcnBossLevel,
	look:     bcnBossLook,
	hints: [baN][2]string{
		baDiscs:    {"Los discos salen por las líneas rojas: colócate entre dos.", "The records fly along the red lines: stand between two."},
		baWoofer:   {"Cuando el altavoz brille, corre al hueco verde del anillo.", "When the speaker glows, run to the green gap in the ring."},
		baLasers:   {"Los láseres barren la pista: ve al hueco verde antes de que pasen.", "The lasers sweep the floor: reach the green gap before they pass."},
		baDancers:  {"Los bailarines caen de un golpe, y no cuentan para ganar.", "Dancers fall in one blow, and they do not count towards winning."},
		baDrop:     {"Si el círculo rojo se cierra a tus pies, sal: va a aterrizar.", "If the red circle closes at your feet, run: he is landing."},
		baFan:      {"Quédate en el carril verde del abanico: ahí no pasa ningún disco.", "Stay in the green lane of the fan: no record comes along it."},
		baSpeakers: {"Los altavoces brillan antes de cada onda: sal de los círculos.", "The speakers glow before every wave: stay out of the circles."},
		baSpin:     {"En el láser giratorio, quédate en el anillo verde.", "In the turning laser, stay on the green ring."},
		baScream:   {"El grito no hace daño: aprovecha que se queda mareado.", "The scream does no harm: use it, he is left dizzy."},
	},
	hint: [2]string{"Se le puede dar en todo momento: cuando huya, ve a por él.", "You can hit him at any moment: when he runs off, go after him."},
}

// bcnBossLook: DJ Trencadís.
func bcnBossLook(r *rand.Rand) CharSpec {
	s := genericSpec(r)
	s.Name, s.DisplayName = "", ""
	s.Female, s.Bust, s.Hips, s.Makeup = false, 0, 0, false
	s.Skin = hx(0xd8a070)
	s.Hair2, s.Hair = HairSpiky, hx(0xe83aa8)
	s.Glasses, s.Beard = GlassNeon, BeardGoatee
	s.Hat, s.Mask, s.Cape, s.Susp = HatNone, color.RGBA{}, color.RGBA{}, color.RGBA{}
	s.Top, s.Shirt, s.Shirt2, s.Pattern = TopLong, hx(0x18b8c8), hx(0xf0c030), 0
	s.Bottom, s.Pants, s.Shoes = BotFlare, hx(0xf0c030), hx(0xf8f8f8)
	s.Body, s.Head, s.Stature = BodyBig, HeadBig, 0
	s.Carry, s.Weapon, s.Ride, s.Face = 0, 0, 0, 1
	return s
}

// bossDancerSpec: one of the three dancers of the attack (glitter outfits, each its own).
func bossDancerSpec(r *rand.Rand, k int) CharSpec {
	s := genericSpec(r)
	s.Name, s.DisplayName = "", ""
	s.Female, s.Bust, s.Hips, s.Makeup = k == 1, 0, 0, false
	s.Hat, s.Mask, s.Cape, s.Susp, s.Glasses = HatNone, color.RGBA{}, color.RGBA{}, color.RGBA{}, GlassNone
	s.Carry, s.Weapon, s.Ride, s.Face = 0, 0, 0, 1
	s.Body, s.Head, s.Stature = BodyNormal, HeadNormal, 0
	s.Top, s.Bottom = TopTank, BotShorts
	cols := [3][3]uint32{{0xe83aa8, 0x18b8c8, 0xf0c030}, {0x18b8c8, 0xf0c030, 0xe83aa8}, {0xf0c030, 0xe83aa8, 0x18b8c8}}[k%3]
	s.Shirt, s.Pants, s.Hair = hx(cols[0]), hx(cols[1]), hx(cols[2])
	s.Hair2 = []int{HairCurly, HairMohawk, HairPony}[k%3]
	s.Shoes = hx(0xf8f8f8)
	return s
}

// bcnBossLevel: BARCELONA for the fight: the normal DJ and his speakers go; in the middle of the square (the mosaic, with
// the fountains and the flags where they were) there is a raised platform with the booth, the barrier and the DJ on it.
// Nothing else changes: the same props, the same layout, the same street.
func bcnBossLevel(base *LevelDef) *LevelDef {
	d := *base
	d.Props = nil
	for _, p := range base.Props {
		if p.Kind == "dj" || p.Kind == "speaker" || (p.Kind == "punch" && p.Y > 390) {
			continue
		}
		d.Props = append(d.Props, p)
	}
	d.Props = append(d.Props, PropInst{Kind: "boss_stage", X: 480, Y: 330}, PropInst{Kind: "boss_booth", X: 480, Y: 330})
	d.Performers = []Perf{{bcnBossHome, "dj", DirDown}}
	d.Dance = []Rect{R(410, 340, 140, 40)}
	d.Intro = "Su cabina está protegida: acaba con todos los invitados primero."
	return &d
}

// ---- the platform and the booth (props) ------------------------------------------------------------------------

const (
	bossStageW, bossStageH = 128, 72
	bossBoothW, bossBoothH = 136, 96
)

func init() {
	pk := propKinds
	pk["boss_stage"] = &PropKind{W: bossStageW, H: bossStageH, FW: 4, FH: 3, NoSolid: true, SortOff: -300, Draw: drawBossStage}
	pk["boss_booth"] = &PropKind{W: bossBoothW, H: bossBoothH, FW: 120, FH: 64, Draw: drawBossBooth}
	pk["boss_fence"] = &PropKind{W: bossFenceW, H: bossFenceH, FW: bossFenceW, FH: 10, Draw: drawBossFence}
	overlayKinds["boss_stage"] = true
}

const bossFenceW, bossFenceH = 170, 26

// drawBossFence: the barrier that closes the gate of the square during the fight: gold posts, red and white tape, neon strip.
func drawBossFence(b *pixBuf, v int) {
	pink, cyan, gold := rgb(0xe83aa8), rgb(0x18b8c8), rgb(0xf0c030)
	for y := bossFenceH - 12; y < bossFenceH-2; y++ { // the barrier: stripes red / white
		for x := 3; x < bossFenceW-3; x++ {
			c := rgb(0xf4f4f8)
			if ((x+y)/6)%2 == 0 {
				c = rgb(0xc42a3a)
			}
			if y == bossFenceH-12 || y == bossFenceH-3 {
				c = rgb(0x15151b)
			}
			b.set(x, y, c)
		}
	}
	for _, x := range []int{3, bossFenceW/2 - 1, bossFenceW - 5} { // the posts
		b.rect(x, 6, 3, bossFenceH-6, gold)
		b.rect(x, 6, 3, 1, shade(gold, 1.3))
		b.rect(x-1, bossFenceH-2, 5, 2, shade(gold, 0.7))
	}
	for x := 6; x < bossFenceW-6; x += 4 { // the neon strip above the tape
		c := cyan
		if (x/4)%2 == 1 {
			c = pink
		}
		b.set(x, bossFenceH-15, c)
		b.set(x+1, bossFenceH-15, c)
	}
}

// drawBossStage: the floor of the platform, under everybody: dark tiles, a neon edge and a trencadís emblem.
func drawBossStage(b *pixBuf, v int) {
	W := bossStageW
	pink, cyan, gold := rgb(0xe83aa8), rgb(0x18b8c8), rgb(0xf0c030)
	top, face := 8, 60 // the surface goes from row 8 to 59, the front face from 60 to 71
	for y := top; y < face; y++ {
		for x := 4; x < W-4; x++ {
			c := rgb(0x20202c)
			if (x/8+y/6)%2 == 0 {
				c = rgb(0x2c2c3c)
			}
			b.set(x, y, c)
		}
	}
	// the neon edge of the surface
	for x := 4; x < W-4; x++ {
		b.set(x, top, pink)
		b.set(x, face-1, cyan)
	}
	for y := top; y < face; y++ {
		b.set(4, y, pink)
		b.set(W-5, y, pink)
	}
	// the emblem: a mosaic disc of broken tiles
	cx, cy := float64(W)/2, 34.0
	for y := 0; y < bossStageH; y++ {
		for x := 0; x < W; x++ {
			dx, dy := (float64(x)+0.5-cx)/24, (float64(y)+0.5-cy)/9
			r := math.Hypot(dx, dy)
			if r > 1 {
				continue
			}
			var c color.RGBA
			a := math.Atan2(dy, dx)
			switch {
			case r > 0.85:
				c = gold
			case int(math.Floor((a+math.Pi)/(math.Pi/3)))%2 == 0:
				c = pink
			default:
				c = cyan
			}
			b.set(x, y, bcnTile(c, x, y))
		}
	}
	// the front face with its LED strip
	b.rect(4, face, W-8, bossStageH-face, rgb(0x14141c))
	for x := 5; x < W-5; x++ {
		c := cyan
		if (x/4)%2 == 1 {
			c = pink
		}
		b.set(x, face+3, c)
		b.set(x, face+4, shade(c, 0.7))
	}
	b.rect(4, bossStageH-1, W-8, 1, rgb(0x0a0a10))
}

// drawBossBooth: what stands on the platform and is solid: two stacks of speakers, the truss with its spotlights, the desk
// with its turntables and the rope barrier. The middle (where the DJ stands) stays transparent: he is drawn behind the desk.
func drawBossBooth(b *pixBuf, v int) {
	pink, cyan, gold := rgb(0xe83aa8), rgb(0x18b8c8), rgb(0xf0c030)
	metal, metalD := rgb(0x9a9aaa), rgb(0x5a5a68)
	// the speaker stacks
	for _, x0 := range []int{14, 100} {
		b.rect(x0, 20, 22, 52, rgb(0x15151b))
		b.rect(x0, 20, 22, 1, rgb(0x3a3a48))
		b.rect(x0, 20, 1, 52, rgb(0x2a2a36))
		b.rect(x0+21, 20, 1, 52, rgb(0x0a0a10))
		for _, cyv := range []float64{34, 58} {
			b.ellipse(float64(x0)+11, cyv, 8, 8, rgb(0x0a0a10))
			b.ellipse(float64(x0)+11, cyv, 6.5, 6.5, metalD)
			b.ellipse(float64(x0)+11, cyv, 3.5, 3.5, rgb(0x15151b))
		}
		inner := x0 + 21
		if x0 > 60 {
			inner = x0
		}
		for y := 22; y < 70; y += 4 { // the neon on the inner edge
			c := cyan
			if (y/4)%2 == 1 {
				c = pink
			}
			b.set(inner, y, c)
			b.set(inner, y+1, c)
		}
	}
	// the truss over everything: two bars with the cross braces and the lights hanging from it
	b.rect(12, 6, 112, 2, metal)
	b.rect(12, 10, 112, 1, metalD)
	for x := 12; x < 124; x += 6 {
		b.line(x, 8, x+3, 10, metalD)
		b.line(x+3, 10, x+6, 8, metalD)
	}
	b.rect(14, 8, 2, 14, metal)
	b.rect(120, 8, 2, 14, metal)
	for i, x := range []int{30, 50, 86, 106} {
		b.rect(x, 11, 1, 3, metalD)
		c := []color.RGBA{gold, pink, cyan, gold}[i]
		b.rect(x-2, 14, 5, 3, rgb(0x15151b))
		b.rect(x-1, 15, 3, 2, c)
	}
	// the desk
	b.rect(34, 52, 68, 6, rgb(0x5a5a6c))
	b.rect(34, 52, 68, 1, rgb(0x8a8a9c))
	b.rect(34, 58, 68, 16, rgb(0x1c1c26))
	b.rect(34, 58, 68, 1, rgb(0x0a0a10))
	for x := 36; x < 100; x++ {
		c := cyan
		if (x/4)%2 == 1 {
			c = pink
		}
		b.set(x, 62, c)
	}
	b.rect(34, 74, 68, 1, rgb(0x0a0a10))
	for _, cx := range []float64{47, 89} { // the two turntables
		b.ellipse(cx, 54.5, 8, 2.6, rgb(0x0a0a10))
		b.ellipse(cx, 54.3, 6, 1.9, rgb(0x2a2a36))
		b.ellipse(cx, 54.2, 1.6, 0.8, gold)
	}
	b.rect(62, 51, 12, 4, rgb(0x2a2a36)) // the mixer and its lights
	for i := 0; i < 4; i++ {
		b.set(63+i*3, 52, []color.RGBA{cyan, pink, gold, cyan}[i])
	}
	b.rect(8, bossBoothH-1, 121, 1, rgb(0x0a0a10)) // the bottom edge of the platform: the foot of the booth is the whole platform
	// the rope barrier: gold posts and red ropes on the front and on both sides
	rope := rgb(0xc42a3a)
	for _, p := range [][2]int{{8, 84}, {44, 84}, {92, 84}, {128, 84}, {8, 58}, {128, 58}, {8, 34}, {128, 34}} {
		b.rect(p[0]-1, p[1]-12, 2, 12, gold)
		b.set(p[0]-1, p[1]-13, shade(gold, 1.3))
		b.set(p[0], p[1]-13, shade(gold, 1.3))
		b.rect(p[0]-2, p[1]-1, 4, 1, shade(gold, 0.7))
	}
	for _, seg := range [][4]int{{8, 84, 44, 84}, {44, 84, 92, 84}, {92, 84, 128, 84}, {8, 58, 8, 84}, {128, 58, 128, 84}, {8, 34, 8, 58}, {128, 34, 128, 58}} {
		x0, y0, x1, y1 := seg[0], seg[1]-9, seg[2], seg[3]-9
		n := maxI(absI(x1-x0), absI(y1-y0))
		for i := 0; i <= n; i++ {
			t := float64(i) / float64(maxI(1, n))
			sag := int(math.Round(math.Sin(t*math.Pi) * 2))
			x := x0 + int(math.Round(float64(x1-x0)*t))
			y := y0 + int(math.Round(float64(y1-y0)*t))
			if x0 == x1 {
				x += 0
			} else {
				y += sag
			}
			b.set(x, y, rope)
			if y0 == y1 {
				b.set(x, y+1, shade(rope, 0.7))
			}
		}
	}
}
