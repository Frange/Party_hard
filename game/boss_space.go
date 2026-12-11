package game

import (
	"image/color"
	"math/rand"
)

// ---------------------------------------------------------------------------
// DJ SUPERNOVA, the FINAL boss of the story: the ESTACIÓN ESPACIAL (row 29 of the list), the last party before the
// secret island (RULE: the station and the island are always the last two). A proper name of our own: no real person is named.
// He wears an astronaut helmet with a neon visor, a silver suit with LEDs, a cape of "star trail" and two little lights that
// orbit his head as headphones. His booth is a floating console in the middle of the command hall (the hall is the arena),
// with a ring of shield that turns round it while it is protected.
//
//	phase 1 "Órbita":          meteorites, clones, he falls behind you                  (life 20..16)  synthwave
//	phase 2 "Gravedad cero":   + gravity pulls you to the middle under a turning laser  (life 15..11)  space trance
//	phase 3 "Agujero negro":   + a black hole that drags                                (life 10..6)   industrial techno
//	phase 4 "Supernova":       everything, faster and thicker                           (life 5..1)    supernova, 170 bpm
// 20 blows, he is armoured while he warns and attacks, dizzy 1.5-2.2 s afterwards; the teleport every 4 blows, the short armour
// after each blow and the scream / shield on the 3rd blow in a row are the frame's (boss_core.go). Winning is completing the
// party: the ending of the story (startEndingPre) and then the island, as always. Compulsory in the normal campaign only.
// The things of the station that run by themselves (the zero gravity of the twist) are switched off while he fights: the
// gravity of THE BOSS is his attack (boss_space_attacks.go).
// ---------------------------------------------------------------------------

const bossSpaceID = "space"

var supHome = Vec{480, 270} // the DJ plays in the middle of his console

var bossSpace = &bossDef{
	id: bossSpaceID, row: 29, live: true, name: "DJ SUPERNOVA", hp: 44, pts: 27, hp2: bossTwoPlayerHP, cuts: []int{33, 22, 11},
	phases: []bossPhaseDef{
		{name: "FASE 1: ÓRBITA", attacks: []bossAtk{baMeteors, baClones, baTeleBehind, baPulsar}, idle: 0.9,
			discs: 3, dancers: 2, sweeps: 1, gaps: 2, lanes: 7, waves: 1, spk: 2, beams: 2},
		{name: "FASE 2: GRAVEDAD CERO", attacks: []bossAtk{baMeteors, baGravity, baClones, baTeleBehind, baGravity, baPulsar, baAsteroidRing}, idle: 0.75,
			discs: 4, dancers: 3, sweeps: 1, gaps: 2, lanes: 7, waves: 1, spk: 2, beams: 2},
		{name: "FASE 3: AGUJERO NEGRO", attacks: []bossAtk{baBlackHole, baMeteors, baGravity, baClones, baTeleBehind, baBlackHole, baPulsar, baAsteroidRing}, idle: 0.64,
			discs: 4, dancers: 3, sweeps: 2, gaps: 3, lanes: 9, waves: 2, spk: 3, beams: 2},
		{name: "FASE 4: SUPERNOVA", attacks: []bossAtk{baBlackHole, baMeteors, baGravity, baClones, baTeleBehind, baMeteors, baBlackHole, baPulsar, baAsteroidRing}, idle: 0.53,
			discs: 5, dancers: 3, sweeps: 2, gaps: 3, lanes: 9, waves: 2, spk: 3, beams: 2},
	},
	songs:    []string{bossSpaceStyle(0), bossSpaceStyle(1), bossSpaceStyle(2), bossSpaceStyle(3)},
	levelIdx: func() int { return campaignIdx("station") },
	home:     supHome,
	land:     Vec{480, 348},
	arena:    Rect{248, 140, 464, 262},
	stage:    Rect{424, 236, 112, 64},
	start:    Vec{330, 372},
	spots:    []Vec{{330, 220}, {630, 220}},
	keep:     []string{"space_disc", "space_console"},
	seals: []bossSeal{{"space_door_v", 240, 300}, {"space_door_v", 720, 300}, // the doors to the docks
		{"space_door_h", 480, 134}, {"space_door_h", 480, 414}}, // and to the two modules
	level: supBossLevel,
	look:  supBossLook,
	hints: [baN][2]string{
		baMeteors:    {"Las sombras redondas del suelo son meteoritos: sal de ellas antes de que caigan.", "The round shadows on the floor are meteorites: leave them before they fall."},
		baGravity:    {"Si la gravedad te arrastra, ponte en el anillo verde: el láser pasa de largo.", "If gravity drags you, stand on the green ring: the laser misses it."},
		baBlackHole:  {"Aléjate del agujero negro: si te toca el centro, te saca de la pista.", "Stay away from the black hole: if its core touches you, you are out."},
		baClones:     {"Los hologramas no tienen sombra: golpea al que sí la tenga.", "Holograms have no shadow: hit the one that casts one."},
		baTeleBehind: {"Si aparece un anillo rojo a tu espalda, muévete: va a caer ahí.", "If a red ring appears behind you, move: he is about to land there."},
		baScream:     {"El grito no hace daño: aprovecha que se queda mareado.", "The scream does no harm: use it, he is left dizzy."},
	},
	hint:     [2]string{"Se le puede dar en todo momento: cuando huya, ve a por él.", "You can hit him at any moment: when he runs off, go after him."},
	drawBody: supDrawBody, drawShield: supDrawShield, items: supItems, tick: supTick, stab: supStab, clear: supClear,
}

func init() {
	bossDefs = append(bossDefs, bossSpace)
	for k, v := range map[string]string{
		"FASE 1: ÓRBITA":        "PHASE 1: ORBIT",
		"FASE 2: GRAVEDAD CERO": "PHASE 2: ZERO GRAVITY",
		"FASE 3: AGUJERO NEGRO": "PHASE 3: BLACK HOLE",
		"FASE 4: SUPERNOVA":     "PHASE 4: SUPERNOVA",
		"Su consola está protegida: acaba con todos los invitados primero.": "His console is protected: finish off every guest first.",
	} {
		langDataEN[k] = v
	}
}

// supBossLook: DJ SUPERNOVA: a silver armoured suit, an astronaut helmet (the neon visor and the orbiting lights are painted in
// code over it: boss_space_draw.go), a tall frame.
func supBossLook(r *rand.Rand) CharSpec {
	s := genericSpec(r)
	s.Name, s.DisplayName = "", ""
	s.Female, s.Bust, s.Hips, s.Makeup = false, 0, 0, false
	s.Skin = hx(0xc89a78)
	s.Hair2, s.Hair = HairBald, hx(0x2a2a3a)
	s.Glasses, s.Beard = GlassNone, BeardNone
	s.Hat, s.HatCol, s.Mask, s.Cape, s.Susp = HatHelmet, hx(0xdfe6f2), color.RGBA{}, color.RGBA{}, color.RGBA{}
	s.Top, s.Shirt, s.Shirt2, s.Pattern = TopArmor, hx(0xc4ccdc), hx(0x18d8e8), 0
	s.Bottom, s.Pants, s.Shoes = BotPants, hx(0xaab4c8), hx(0x4a2a9a)
	s.Body, s.Head, s.Stature = BodyBig, HeadBig, 0
	s.Carry, s.Weapon, s.Ride, s.Face = 0, 0, 0, 1
	return s
}

// supBossLevel: the STATION for the fight: the normal DJ and his two speakers go; in the middle of the command hall (the
// floor of the dance, with the gates to the docks and to the modules where they were) stands the floating console with the DJ
// in it. Nothing else changes: the same props, the same layout, the same hall.
func supBossLevel(base *LevelDef) *LevelDef {
	d := *base
	d.Props = nil
	for _, p := range base.Props {
		if p.Kind == "dj" || p.Kind == "speaker" {
			continue
		}
		d.Props = append(d.Props, p)
	}
	d.Props = append(d.Props, PropInst{Kind: "space_disc", X: 480, Y: 300}, PropInst{Kind: "space_console", X: 480, Y: 300})
	d.Performers = []Perf{{supHome, "dj", DirDown}}
	d.Dance = []Rect{R(396, 308, 168, 50)}
	d.Intro = "Su consola está protegida: acaba con todos los invitados primero."
	return &d
}
