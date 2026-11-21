package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// LEVEL OBJECTIVES (v1.5.0). Since v1.5.0 every campaign party has ONE medal (it replaced bronze / silver / gold by
// points): it is won by WINNING the party AND meeting the OBJECTIVE of that level in the same party (medals.go
// awardMedal). The objective runs on the engine of the RETO (reto.go): the same kinds (rkCount, rkNever, rkFast...),
// a chip in the HUD next to the RETO one ("OBJ 1/3", green "OBJ OK", red "OBJ FALLADO"), a medal-size toast when it
// is met and when it fails, a line in the party list, the hint plate at the start and a row in the newspaper.
//
// Where: only where a medal can be won (partyMedalOn: the campaign, not the editor, the stealth mode, the island, the
// random mode or the inert RETO DE HOY). It is armed by startLevel (objBegin) BEFORE the RETO, so a RETO that clashes
// with it (levelObjective.clash) is not drawn in that party.
//
// HOW TO ADD THE OBJECTIVE OF A LEVEL (no infrastructure to touch):
//  1. Add one entry to levelObjectives below, keyed by the campaign ICON of the level (campaign.go "icon", never the
//     index): id, name, goal (<= 48 bytes, ES and EN), special (<= 48 bytes, ES and EN), kind, need / secs and the
//     functions it needs: progress (rkCount), broken (rkNever, or any kind that can fail at once), tag (the HUD word of
//     an rkNever one). Read existing counters (runStats in levelscore.go, g.stars, g.policeCalled...) or count your own
//     event with g.objBump("name", 1) where it happens and read it with g.objCount("name").
//  2. Put the RETO ids that would clash with it in clash (they are not drawn in that party).
//  3. Add its case to TestLevelObjectiveExamples (levelobjectives_test.go): one row met, one row failed.
//
// A level with no entry yet gives its medal for winning the party (the line in the list says so) until it gets one.
// ---------------------------------------------------------------------------

// levelObjective: the objective of one campaign level.
type levelObjective struct {
	key      string    // the campaign icon of the level (campaign.go), stable when parties move
	id       string    // stable id (logs, tests)
	name     [2]string // ES, EN: the short name (toast)
	goal     [2]string // ES, EN: what to do, <= 48 bytes (list, plate, toast, newspaper)
	special  [2]string // ES, EN: what is special in the level, <= 48 bytes (the plate)
	tip      [2]string // ES, EN: a help line for the plate after objTipAfter failed tries ("" = the special line stays)
	tag      [2]string // ES, EN: the word of the HUD chip of an rkNever objective ("OBJ <tag>")
	kind     retoKind  // rkCount, rkNever, rkFast (reto.go)
	need     int       // rkCount: how many
	secs     float64   // rkFast: win the party before this time
	progress func(*Game) int
	broken   func(*Game) bool // it failed (at once, any kind)
	clash    []string         // RETO ids that are not drawn in this party
}

// levelObjectives: one per campaign level (25 when complete, v1.7.0). Every text has its English twin next to it.
var levelObjectives = []levelObjective{
	{
		key: "house", id: "house_hide",
		name:    [2]string{"Ni rastro", "Not a trace"},
		goal:    [2]string{"Esconde 3 cuerpos", "Hide 3 bodies"},
		special: [2]string{"Armarios y arbustos para esconder cuerpos", "Closets and bushes to hide bodies"},
		tip:     [2]string{"Carga un cuerpo y suéltalo en un armario", "Carry a body and drop it in a closet"},
		kind:    rkCount, need: 3,
		progress: func(g *Game) int { return g.objCount(objHid) },
		clash:    []string{"limpieza"},
	},
	{
		key: "eiffel", id: "paris_clean",
		name:    [2]string{"Sombra de París", "Paris shadow"},
		goal:    [2]string{"Consigue 5 bajas limpias", "Get 5 clean kills"},
		special: [2]string{"Mimos y gendarmes: unos callan, otros no", "Mimes and gendarmes: some keep quiet"},
		tip:     [2]string{"Limpia: que nadie te vea en unos segundos", "Clean: nobody sees you for a few seconds"},
		kind:    rkCount, need: 5,
		progress: func(g *Game) int { return g.run.cleanKills[0] + g.run.cleanKills[1] },
		clash:    []string{"sinrastro"},
	},
	{
		key: "hockey", id: "hockey_fair",
		name:    [2]string{"Juego limpio", "Fair play"},
		goal:    [2]string{"Sin trampas ni explosiones: todo a mano", "No traps or blasts: all by hand"},
		special: [2]string{"Hielo resbaladizo y discos que vuelan", "Slippery ice and flying pucks"},
		tip:     [2]string{"Los discos no son tuyos: esos sí valen", "The pucks are not yours: those are fine"},
		tag:     [2]string{"SIN TRAMPAS", "NO TRAPS"},
		kind:    rkNever,
		broken:  func(g *Game) bool { return g.run.total(kcTrap)+g.run.total(kcBlast) > 0 },
		clash:   []string{"trampero", "sincuchillo"},
	},
	// ---- TANDA 1 (v1.5.0): MIAMI BEACH, GLOW NEON, BARCELONA, ALCALÁ, CRUCERO, PARQUE DE ATRACCIONES, ESTADIO,
	// GUADALAJARA, CIRCUITO. Counters and helpers in levelobjectives_t1.go (objDeath, blackouts, petting zoo). ----
	{
		key: "beach", id: "beach_lifeguards",
		name:    [2]string{"Bandera roja", "Red flag"},
		goal:    [2]string{"Los 3 socorristas en 8 bajas", "The 3 lifeguards in 8 kills"},
		special: [2]string{"Tus 8 primeras bajas: los 3 socorristas", "Your first 8 kills: the 3 lifeguards"},
		tip:     [2]string{"Los socorristas miran el agua: ve por detrás", "Lifeguards watch the water: come from behind"},
		kind:    rkCount, need: objLifeNeed,
		progress: func(g *Game) int { _, d := g.objLifeguards(); return d },
		broken: func(g *Game) bool {
			_, d := g.objLifeguards()
			return d < objLifeNeed && g.retoKills() >= objLifeIn
		},
	},
	{
		key: "neon", id: bankObjID, // BANCO (bank_vip.go): it took the place of GLOW NEON and its blackouts
		name:    [2]string{"Atraco VIP", "VIP heist"},
		goal:    [2]string{"Elimina a los 2 VIP de la caja fuerte", "Eliminate the 2 VIPs in the vault"},
		special: [2]string{"Arcos de seguridad y guardias por todo el banco", "Security arches and guards all over the bank"},
		tip:     [2]string{"La cámara tiene dos puertas: usa la otra", "The vault has two doors: use the other one"},
		tag:     [2]string{"VIP", "VIP"},
		kind:    rkCount, need: bankVIPN,
		progress: func(g *Game) int { return g.bankDown() },
	},
	{
		key: "ranch", id: "bcn_poison",
		name:    [2]string{"Cava amargo", "Bitter cava"},
		goal:    [2]string{"Envenena a 3 invitados", "Poison 3 guests"},
		special: [2]string{"Terrazas con cava: siempre hay veneno cerca", "Café terraces: there is always poison around"},
		tip:     [2]string{"Dos botellas de veneno: 5 dosis cada una", "Two poison bottles: 5 doses each"},
		kind:    rkCount, need: 3,
		progress: func(g *Game) int { return g.run.total(kcPoison) },
	},
	{
		key: "alcala", id: "alcala_terrace",
		name:    [2]string{"Terraza mortal", "Deadly terrace"},
		goal:    [2]string{"3 bajas en las terrazas", "3 kills on the terraces"},
		special: [2]string{"Terrazas bajo los soportales, llenas de gente", "Terraces under the arcade, full of people"},
		tip:     [2]string{"Las terrazas están a la izquierda de la plaza", "The terraces are on the left of the square"},
		kind:    rkCount, need: 3,
		progress: func(g *Game) int { return g.objCount(objTerraceK) },
	},
	{
		key: "boat", id: "boat_stowaway",
		name:    [2]string{"Polizón", "Stowaway"},
		goal:    [2]string{"Visto matando: 3 veces máximo", "Seen killing: 3 times at most"},
		special: [2]string{"Guardias de ronda por cubierta y oleaje", "Guards patrol the deck, the sea rocks"},
		tip:     [2]string{"Mira que nadie te mire antes de atacar", "Check nobody is looking before you strike"},
		tag:     [2]string{"VISTO MÁX 3", "SEEN MAX 3"},
		kind:    rkNever,
		broken:  func(g *Game) bool { return g.run.seen[0]+g.run.seen[1] > 3 },
		clash:   []string{"fantasma"},
	},
	// (v1.7.0: the PARQUE DE ATRACCIONES left the campaign, campaign_retired.go; its objective "funfair_farm", the
	// petting zoo, went with it. A medal "funfair" in a save is kept and ignored: medalLevels skips retired parties.
	// g.objFarm and funFarmPen stay for the generator, which is kept inert.)
	{
		key: "stadium", id: "stadium_pitch",
		name:    [2]string{"Fuera de juego", "Offside"},
		goal:    [2]string{"5 primeras bajas en el césped", "First 5 kills on the pitch"},
		special: [2]string{"Campo abierto: en el césped te ve todo el mundo", "Open pitch: everyone sees you there"},
		tip:     [2]string{"Fuera del césped no mates hasta llevar 5", "No kills off the pitch until you have 5"},
		kind:    rkCount, need: objPitchN,
		progress: func(g *Game) int { return g.objCount(objPitchK) },
		broken:   func(g *Game) bool { return g.objCount(objOffK) > 0 },
	},
	{
		key: "guadalajara", id: "gdl_lastdance",
		name:    [2]string{"Último baile", "Last dance"},
		goal:    [2]string{"El DJ del templete, entre los 3 últimos", "The bandstand DJ is among the last 3"},
		special: [2]string{"Fuente, templete y miel: el DJ no para", "Fountain, bandstand, honey: the DJ never stops"},
		tip:     [2]string{"Ojo con las trampas cerca del templete", "Mind the traps near the bandstand"},
		tag:     [2]string{"DJ VIVO", "DJ ALIVE"},
		kind:    rkNever,
		broken:  func(g *Game) bool { return g.objDJDown() && g.aliveCount() > objDJLastN },
	},
	{
		key: "circuit", id: "circuit_fastlap",
		name:    [2]string{"Vuelta rápida", "Fast lap"},
		goal:    [2]string{"Gana la fiesta antes de 8:00", "Win the party before 8:00"},
		special: [2]string{"Coches de carreras cruzan sin frenar", "Race cars cross without braking"},
		tip:     [2]string{"Los coches también vacían la fiesta", "The race cars empty the party too"},
		kind:    rkFast, secs: objFastSecs,
		clash: []string{"expres"},
	},
	// ---- end of TANDA 1 ----
	// ---- TANDA 2 (v1.5.0): ESTACIÓN DE ESQUÍ, ROOFTOP PARTY, AUTOPISTA, ITALIA, ESTACIÓN DE TREN, FIESTA DE
	// CUMPLEAÑOS, DISCO SETENTERA, BARCO PIRATA, ESTACIÓN ESPACIAL. Counters, forced events and reloading traps in
	// levelobjectives_t2.go (objT2Begin, objT2Death, objT2Tick, the snowball). ----
	{
		key: "snow", id: "snow_avalanche",
		name:    [2]string{"Avalancha", "Avalanche"},
		goal:    [2]string{"Suelta la bola de nieve: atrapa a 3", "Roll the giant snowball: catch 3"},
		special: [2]string{"Una bola gigante espera en lo alto", "A giant snowball waits up the slope"},
		tip:     [2]string{"Empuja la bola cuando haya gente debajo", "Push the ball when people are below it"},
		kind:    rkCount, need: 3,
		progress: func(g *Game) int { return g.objCount(objBallK) },
	},
	{
		key: "roof", id: "roof_poolzap",
		name:    [2]string{"Piscinazo", "Pool zap"},
		goal:    [2]string{"Electrocuta a 3 en la piscina", "Zap 3 in the pool"},
		special: [2]string{"El cuadro de la piscina se rearma solo", "The pool fuse box resets itself"},
		tip:     [2]string{"Arma el cuadro con la piscina llena", "Arm the fuse box when the pool is full"},
		kind:    rkCount, need: 3,
		progress: func(g *Game) int { return g.objCount(objZapK) },
		clash:    []string{"trampero"},
	},
	{
		key: "highway", id: "highway_radar",
		name:    [2]string{"Bajo el radar", "Under the radar"},
		goal:    [2]string{"Nunca pases de 2 estrellas", "Never go over 2 stars"},
		special: [2]string{"Coches a toda velocidad junto a la fiesta", "Cars speeding right past the party"},
		tip:     [2]string{"Esconde los cuerpos: si los ven, sube", "Hide the bodies: if found, stars go up"},
		tag:     [2]string{"2 ESTRELLAS", "2 STARS"},
		kind:    rkNever,
		broken:  func(g *Game) bool { return g.objStarsOver() },
		clash:   []string{"estrellas"},
	},
	{
		key: "italy", id: "italy_arena",
		name:    [2]string{"Gladiador", "Gladiator"},
		goal:    [2]string{"4 bajas dentro del anfiteatro", "4 kills inside the amphitheatre"},
		special: [2]string{"Un anfiteatro romano con el DJ en la arena", "A Roman amphitheatre, the DJ in the arena"},
		tip:     [2]string{"Entra por el gran arco o por la brecha", "Go in by the big arch or the gap"},
		kind:    rkCount, need: 4,
		progress: func(g *Game) int { return g.objCount(objArenaK) },
	},
	{
		key: "train", id: "train_tracks",
		name:    [2]string{"Vía libre", "Clear track"},
		goal:    [2]string{"Deja 3 cuerpos en las vías", "Leave 3 bodies on the tracks"},
		special: [2]string{"Dos vías y trenes que no frenan", "Two tracks and trains that never brake"},
		tip:     [2]string{"Lleva el cuerpo por el paso a nivel", "Carry them over the level crossing"},
		kind:    rkCount, need: 3,
		progress: func(g *Game) int { return g.objCount(objRailK) },
	},
	{
		// "cake" is the OKTOBERFEZT (v1.5.x: it took the place of the birthday party, oktoberfest.go)
		key: "cake", id: "okto_lastround",
		name:    [2]string{"Última ronda", "Last round"},
		goal:    [2]string{"4 bajas que estén bebiendo", "4 kills while they drink"},
		special: [2]string{"Jarras, polka y cuero: se brinda o se muere", "Steins, polka and leather: drink up or die"},
		tip:     [2]string{"Espera junto a las barras y las mesas largas", "Wait by the bars and the long tables"},
		kind:    rkCount, need: objDrinkNeed,
		progress: func(g *Game) int { return g.objCount(objDrinkK) },
	},
	{
		key: "disco70", id: "disco70_fever",
		name:    [2]string{"Fiebre", "Fever"},
		goal:    [2]string{"Mata a 5 mientras bailan", "Kill 5 while they dance"},
		special: [2]string{"Una pista que se ilumina sola", "A dance floor that lights up by itself"},
		tip:     [2]string{"Solo cuentan los que estén bailando", "Only the ones dancing count"},
		kind:    rkCount, need: 5,
		progress: func(g *Game) int { return g.objCount(objDanceK) },
	},
	{
		key: "pirate", id: "pirate_cannons",
		name:    [2]string{"¡Fuego!", "Fire!"},
		goal:    [2]string{"3 bajas a cañonazos", "3 kills with the cannons"},
		special: [2]string{"Tres cañones en la borda que se recargan", "Three deck cannons that reload"},
		tip:     [2]string{"Arma un cañón y espera a que se acerquen", "Arm a cannon and wait for them to come"},
		kind:    rkCount, need: 3,
		progress: func(g *Game) int { return g.objCount(objCannonK) },
		clash:    []string{"trampero"},
	},
	{
		key: "station", id: "station_zerog",
		name:    [2]string{"Ingravidez", "Zero-g"},
		goal:    [2]string{"3 bajas en gravedad cero", "3 kills in zero gravity"},
		special: [2]string{"La gravedad se va varias veces", "Gravity goes away a few times"},
		tip:     [2]string{"Ataca cuando suene la alarma", "Strike when the alarm sounds"},
		kind:    rkCount, need: 3,
		progress: func(g *Game) int { return g.objCount(objZeroGK) },
	},
	// ---- end of TANDA 2 ----
	// ---- ESPECIAL TORO (v1.5.0): PLAZA DE TOROS. The wild bull and the guests who leave by the gates: bullwild.go.
	// v1.7.0 (user, 2026-11-17): NO KNIFE. Only a kill of a player's knife / hands breaks it (runStats.knifed: guests,
	// guards, officers, killers...); traps, poison, blasts, cars and the bull are fine. No time limit of any kind: the
	// RETO "calma" (2 minutes without kills) and "sincuchillo" (the same rule) are never drawn here. ----
	{
		key: "bull", id: "bull_clean",
		name:    [2]string{"Faena limpia", "Clean faena"},
		goal:    [2]string{"No mates a nadie con el cuchillo", "Kill nobody with the knife"},
		special: [2]string{"Un toro salvaje suelto por toda la plaza", "A wild bull loose all over the ring"},
		tip:     [2]string{"Trampas, veneno, explosiones y el toro valen", "Traps, poison, blasts and the bull are fine"},
		tag:     [2]string{"SIN CUCHILLO", "NO KNIFE"},
		kind:    rkNever,
		broken:  func(g *Game) bool { return g.run.knifed },
		clash:   []string{"calma", "sincuchillo"},
	},
	// ---- end of ESPECIAL TORO ----
	// ---- ESPECIAL COMISARIA-CEMENTERIO (v1.5.0): the staff of the COMISARÍA (icon "festival") and the five killers of
	// the CEMENTERIO. Hooks and counters in levelobjectives_sp1.go. ----
	{
		key: "festival", id: objComID,
		name:    [2]string{"Cadena de mando", "Chain of command"},
		goal:    [2]string{"Un agente de cada cuerpo", "One officer of each unit"},
		special: [2]string{"Diez agentes de cinco cuerpos de guardia", "Ten officers of five units on duty"},
		tip:     [2]string{"Por la espalda, sin testigos, o con trampas", "From behind, unseen, or with traps"},
		kind:    rkCount, need: objComN,
		progress: func(g *Game) int { return g.objComUnits() },
		broken:   func(g *Game) bool { return g.objComLost() },
	},
	{
		key: "grave", id: objGraveID,
		name:    [2]string{"Noche de cazadores", "Hunters' night"},
		goal:    [2]string{"Acaba con los 5 asesinos", "Take out all 5 killers"},
		special: [2]string{"Cinco asesinos rondan las tumbas a la vez", "Five killers prowl the graves at once"},
		tip:     [2]string{"Las trampas y la policía también valen", "Traps and the police count too"},
		kind:    rkCount, need: objGraveN,
		progress: func(g *Game) int { return g.objGraveDown() },
		clash:    []string{"expres"},
	},
	// ---- end of ESPECIAL COMISARIA-CEMENTERIO ----
	// ---- ESPECIAL CASINO-SKATE (v1.5.0): the five VIPs of the CASINO and the pig king of the SKATE PARK who gets up
	// once. VIPs, escorts, the rise and the hooks in levelobjectives_sp2.go. ----
	{
		key: "casino", id: objCasID,
		name:    [2]string{"Grandes apostadores", "High rollers"},
		goal:    [2]string{"Mata 5 VIP; máx. 3 extra", "Kill 5 VIPs; max. 3 extra"},
		special: [2]string{"Solo 5 VIP; de otros invitados, máx. 3 bajas", "Only the 5 VIPs; other guests: max. 3 kills"},
		tip:     [2]string{"Las escoltas no cuentan: solo los invitados", "Escorts don't count: only the guests"},
		tag:     [2]string{"VIP", "VIP"},
		kind:    rkCount, need: objCasN,
		progress: func(g *Game) int { return g.objCasDown() },
		broken:   func(g *Game) bool { return g.objCount(objCasOtherK) > objCasSpare },
	},
	{
		key: "skate", id: objTecnoID,
		name:    [2]string{"Nunca se rinde", "Never gives up"},
		goal:    [2]string{"Tumba 2 veces a Tecnoblade", "Down Tecnoblade twice"},
		special: [2]string{"Tecnoblade siempre viene... y se levanta una vez", "Tecnoblade always comes... and gets up once"},
		tip:     [2]string{"Tras levantarse, búscalo otra vez", "Once he is up, find him again"},
		tag:     [2]string{"TECNO", "TECNO"},
		kind:    rkCount, need: objTecnoN,
		progress: func(g *Game) int { return g.objCount(objTecnoK) },
		broken:   func(g *Game) bool { return g.objTecnoBroken() },
	},
	// ---- end of ESPECIAL CASINO-SKATE ----
}

// objective counters bumped by the game (g.objBump) and read by the objectives (g.objCount)
const (
	objHid = "hid" // bodies hidden by a player (closets, pools, the sea of the tide)
)

const objTipAfter = 3 // failed tries of the same objective before the plate shows its tip

func init() {
	for _, o := range levelObjectives {
		for _, p := range [][2]string{o.name, o.goal, o.special, o.tip, o.tag} {
			if p[0] != "" {
				if _, ok := langDataEN[p[0]]; !ok {
					langDataEN[p[0]] = p[1]
				}
			}
		}
	}
	for k, v := range map[string]string{
		"OBJ %d/%d": "OBJ %d/%d", "OBJ OK": "OBJ OK", "OBJ FALLADO": "OBJ FAILED", "OBJ %d:%02d": "OBJ %d:%02d",
		"OBJ %s": "OBJ %s", "OBJ ACTIVO": "OBJ ON", "OBJ %s %d/%d": "OBJ %s %d/%d", "OBJ %s %d/%d · extra %d/%d": "OBJ %s %d/%d · extra %d/%d",
		"Objetivo: %s":                    "Goal: %s",
		"Objetivo: gana la fiesta":        "Goal: win the party",
		"¡OBJETIVO CUMPLIDO!":             "GOAL DONE!",
		"Gana la fiesta para la medalla":  "Win the party to get the medal",
		"OBJETIVO FALLADO":                "GOAL FAILED",
		"Sin medalla esta vez: ¡otra!":    "No medal this time: again!",
		"Objetivo fallado: %s":            "Goal failed: %s",
		"Objetivo cumplido":               "Goal done",
		"Gana la fiesta antes de %d:%02d": "Win the party before %d:%02d",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// objLang: the column of a pair for the current language (tr() also works, this is for the pairs themselves).
func objLang(p [2]string) string {
	if uiLang == "en" && p[1] != "" {
		return p[1]
	}
	return p[0]
}

// objectiveFor: the objective of a level by its campaign icon (nil = none yet).
func objectiveFor(key string) *levelObjective {
	for i := range levelObjectives {
		if levelObjectives[i].key == key {
			return &levelObjectives[i]
		}
	}
	return nil
}

func objectiveIdx(o *levelObjective) int {
	for i := range levelObjectives {
		if &levelObjectives[i] == o {
			return i
		}
	}
	return -1
}

func (o *levelObjective) clashes(retoID string) bool {
	for _, c := range o.clash {
		if c == retoID {
			return true
		}
	}
	return false
}

// objRun: the objective of the party in progress (nil = none: no medal party, or not armed).
type objRun struct {
	o      *levelObjective
	state  int // rsActive, rsSafe, rsFailed (reto.go)
	n      map[string]int
	toastd bool         // the "met" toast was queued
	failed bool         // the "failed" toast was queued
	tried  bool         // this party already counted as a failed try
	demo   bool         // -leveldonedemo: shown as met (progress frozen)
	t2     *objT2State  // TANDA 2: victim, trap firing, reloads, bodies on the tracks (levelobjectives_t2.go)
	sp1    *objSP1State // CEMENTERIO: its five killers (levelobjectives_sp1.go)
	sp2    *objSP2State // CASINO: the five VIPs; SKATE PARK: the pig king (levelobjectives_sp2.go)
}

// objBegin: called by startLevel after loadLevel, before retoBegin. Arms the objective of a medal party.
func (g *Game) objBegin() {
	g.obj = nil
	if g.fromEditor || !g.partyMedalOn() {
		return
	}
	if o := objectiveFor(g.lvl.Def.Icon); o != nil {
		g.obj = &objRun{o: o, n: map[string]int{}}
		g.objT2Begin()       // TANDA 2: the cake, the zero gravity... always there (levelobjectives_t2.go)
		g.objSP1Begin()      // CEMENTERIO: the five killers (levelobjectives_sp1.go)
		g.objSP2Begin()      // CASINO: the five VIPs; SKATE PARK: the pig king (levelobjectives_sp2.go)
		g.lh.addObjective(g) // the hint plate shows it (levelhint.go)
	}
}

// objBump: the game counts an event an objective may read (safe without an objective).
func (g *Game) objBump(name string, n int) {
	if g.obj != nil {
		g.obj.n[name] += n
	}
}

func (g *Game) objCount(name string) int {
	if g.obj == nil {
		return 0
	}
	return g.obj.n[name]
}

func (g *Game) objProgress() int {
	if g.obj == nil || g.obj.o.progress == nil {
		return 0
	}
	return g.obj.o.progress(g)
}

func (g *Game) objBroken() bool {
	return g.obj != nil && g.obj.o.broken != nil && g.obj.o.broken(g)
}

// objTick: every frame of the party (updatePlay, next to retoTick).
func (g *Game) objTick() {
	r := g.obj
	if r == nil || g.mode != ModePlay {
		return
	}
	if medalToastDemo > 0 && g.time > 0.5 { // -medaltoast 1|2: the toast of the objective met / failed (progress frozen)
		if medalToastDemo == 2 {
			g.objFail()
		} else {
			g.objSafe()
		}
		medalToastDemo = 0
	}
	g.objT2Tick()  // TANDA 2: the traps that reload, the bodies on the tracks (levelobjectives_t2.go)
	g.objSP1Tick() // CEMENTERIO: the five killers come on time (levelobjectives_sp1.go)
	g.objSP2Tick() // CASINO: the VIPs at their sites; SKATE PARK: the pig king gets up (levelobjectives_sp2.go)
	if r.state == rsFailed || g.run.done {
		return
	}
	if g.objBroken() {
		g.objFail()
		return
	}
	o := r.o
	switch o.kind {
	case rkCount:
		if r.state == rsActive && g.objProgress() >= o.need {
			g.objSafe()
		}
	case rkFast:
		if g.time >= o.secs {
			g.objFail()
		}
	}
}

func (g *Game) objFail() {
	r := g.obj
	r.state = rsFailed
	g.objTry()
	if !r.failed {
		r.failed = true
		g.toasts = append(g.toasts, trophyToast{medal: medalGold, objFail: true, lvl: g.lvl})
		g.objSound()
	}
	g.say(fmt.Sprintf(tr("Objetivo fallado: %s"), tr(r.o.goal[0])))
}

func (g *Game) objSafe() {
	r := g.obj
	r.state = rsSafe
	if !r.toastd {
		r.toastd = true
		g.toasts = append(g.toasts, trophyToast{medal: medalGold, lvl: g.lvl})
		g.objSound()
	}
}

func (g *Game) objSound() {
	if g.snd != nil {
		g.medalSfx()
		g.snd.Play("medal")
	}
}

// objTry: one more failed try of this objective (in memory only: the plate shows its tip after objTipAfter).
func (g *Game) objTry() {
	r := g.obj
	if r == nil || r.tried {
		return
	}
	r.tried = true
	if g.objTries == nil {
		g.objTries = map[string]int{}
	}
	g.objTries[r.o.key]++
}

// objMet: at the end of a WON party, is the objective met? A medal party of a level with no objective yet: true.
func (g *Game) objMet() bool {
	if g.lvl == nil || g.lvl.Def == nil {
		return false
	}
	r := g.obj
	if r == nil {
		return objectiveFor(g.lvl.Def.Icon) == nil
	}
	if r.demo {
		return true
	}
	if r.state == rsFailed || g.objBroken() {
		return false
	}
	switch r.o.kind {
	case rkCount:
		return g.objProgress() >= r.o.need
	case rkFast:
		t := g.endTime
		if t <= 0 {
			t = g.clockTime()
		}
		return t < r.o.secs
	}
	return true
}

// objChip: the text and colour of the HUD chip ("" = none).
func (g *Game) objChip() (string, color.RGBA) {
	r := g.obj
	if r == nil || g.stealth || g.mode != ModePlay {
		return "", color.RGBA{}
	}
	gold, green, red := rgb(0xf0c030), rgb(0x60e090), rgb(0xff4a3a)
	switch {
	case r.state == rsFailed:
		return tr("OBJ FALLADO"), red
	case r.state == rsSafe:
		return tr("OBJ OK"), green
	}
	o := r.o
	switch o.kind {
	case rkCount:
		if o.tag[0] != "" { // a counter with its own word: "OBJ VIP 2/5" (levelobjectives_sp2.go)
			if o.key == "casino" { // "OBJ VIP 2/5 · extra 1/3": the kills of other guests still allowed (levelobjectives_sp2.go)
				left := maxI(0, objCasSpare-g.objCount(objCasOtherK))
				c := gold
				if left == 0 {
					c = rgb(0xff9030) // the next kill of another guest breaks the objective
				}
				return fmt.Sprintf(tr("OBJ %s %d/%d · extra %d/%d"), objLang(o.tag), minI(g.objProgress(), o.need), o.need, left, objCasSpare), c
			}
			return fmt.Sprintf(tr("OBJ %s %d/%d"), objLang(o.tag), minI(g.objProgress(), o.need), o.need), gold
		}
		return fmt.Sprintf(tr("OBJ %d/%d"), minI(g.objProgress(), o.need), o.need), gold
	case rkFast:
		left := maxI(0, int(o.secs-g.clockTime()))
		c := gold
		if left < 60 {
			c = red
		}
		return fmt.Sprintf(tr("OBJ %d:%02d"), left/60, left%60), c
	}
	if o.tag[0] != "" {
		return fmt.Sprintf(tr("OBJ %s"), objLang(o.tag)), gold
	}
	return tr("OBJ ACTIVO"), gold
}

// objGoalLine: "Objetivo: ..." for a level (party list and plate), translated.
func objGoalLine(key string) string {
	if o := objectiveFor(key); o != nil {
		return fmt.Sprintf(tr("Objetivo: %s"), objLang(o.goal))
	}
	return tr("Objetivo: gana la fiesta")
}

// objPlateLines: the lines of the objective on the hint plate (nil when the party has none armed).
func (g *Game) objPlateLines() []string {
	r := g.obj
	if r == nil {
		return nil
	}
	second := objLang(r.o.special)
	if r.o.tip[0] != "" && g.objTries[r.o.key] >= objTipAfter {
		second = objLang(r.o.tip)
	}
	return []string{objGoalLine(r.o.key), second}
}

// objToastLines: the two lines of the objective toast.
func (g *Game) objToastLines(tt trophyToast) (string, string) {
	if tt.objFail {
		goal := ""
		if g.obj != nil {
			goal = objLang(g.obj.o.goal)
		}
		if goal == "" {
			return tr("OBJETIVO FALLADO"), tr("Sin medalla esta vez: ¡otra!")
		}
		return tr("OBJETIVO FALLADO"), goal
	}
	return tr("¡OBJETIVO CUMPLIDO!"), tr("Gana la fiesta para la medalla")
}

// objToastW: the medal pill, as wide as its text needs.
func (g *Game) objToastW(tt trophyToast) float64 {
	a, b := g.objToastLines(tt)
	w := retoToastPadL + math.Max(g.textW(a, 1), g.textW(b, 1)) + retoToastPadR
	return float64(int(math.Max(medalToastW, w)+1) &^ 1)
}

// drawObjToast: the medal (grey when failed) in its circle and the two lines.
func (g *Game) drawObjToast(dst *ebiten.Image, tt trophyToast, x, y, h float64) {
	cx, cy := x+26, y+h/2
	filledEllipse(dst, cx, cy, 17, 17, rgb(0x2a2c3a))
	filledEllipse(dst, cx, cy, 14, 14, rgb(0x3a3c4e))
	head := rgb(0xf0c030)
	if tt.objFail {
		drawMedalEmpty(dst, cx-10, cy-14, 2)
		head = rgb(0xff4a3a)
	} else {
		drawMedalS(dst, cx-10, cy-14, medalGold, 2)
	}
	a, b := g.objToastLines(tt)
	g.drawText(dst, a, x+retoToastPadL, y+7, head, 1)
	g.drawText(dst, b, x+retoToastPadL, y+24, rgb(0xf4f6ff), 1)
}
