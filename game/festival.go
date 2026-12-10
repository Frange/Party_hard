package game

import (
	"flag"
	"image/color"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// MODOS POR FESTIVIDAD (v1.9.2+): a random special event. Some parties (festChance of them) come out in a festive
// variant: Navidad, Halloween, San Valentín, Carnaval or Año Nuevo. It is NOT a new level: same level index, same
// progress, trophies and completion. Rules:
//   - own dice (festDice, never g.rng): the rest of the party rolls exactly as before
//   - only the normal parties (festEligible): never the secret screens (island, hell), the boss parties, the final
//     station, the maze, the STEALTH mode, the editor test or the RETO DE HOY
//   - each festival brings: a decor over the map (festival_decor.go), a costume on the head of every guest and
//     player (festival_wear.go), one special NPC with gifts (festival_npc.go) and a short message at the start
//   - nobody is added to g.guests and g.total is never touched: the guest cap does not move
//   - `-festival <id>` (debug) forces it on the party of -level; the DEBUG screen has a row for the next party
//
// Files: festival.go (this: choice, state, hooks), festival_wear.go, festival_decor.go, festival_npc.go,
// festival_text.go.
// ---------------------------------------------------------------------------

// festChance: the share of the eligible parties that are a festival (adjust here).
const festChance = 0.22

const (
	festBannerLife = 7.0  // seconds the start message stays
	festImpT       = 6.0  // seconds of impunity of one gift
	festImpMax     = 8.0  // the most impunity a player can hold at once
	festGiftMax    = 4    // gifts per player and party
	festGiftGap    = 14.0 // seconds between two gifts of the same player
)

// festDef: one festival.
type festDef struct {
	id    string
	msg   string     // the message of the start (Spanish, translated by tr)
	col   color.RGBA // its colour (banner border)
	npc   string     // the NPC's name
	hello string     // what the NPC says when somebody comes close
}

// festDefs: in this order (the DEBUG row and the tests rely on it).
var festDefs = []*festDef{
	{id: "navidad", msg: "¡Es Navidad!", col: rgb(0xe03a3a), npc: "Papá Noer", hello: "¡Jo, jo, jo! ¡Un regalo!"},
	{id: "halloween", msg: "¡Es Halloween!", col: rgb(0xf08a20), npc: "Bruja Pirula", hello: "¿Truco o trato?"},
	{id: "valentin", msg: "¡Es San Valentín!", col: rgb(0xf06a9a), npc: "Cupito", hello: "¡Flechazo! Toma un regalo"},
	{id: "carnaval", msg: "¡Es Carnaval!", col: rgb(0x9a5ae0), npc: "Doña Comparsa", hello: "¡Baila con la comparsa!"},
	{id: "nuevo", msg: "¡Feliz Año Nuevo!", col: rgb(0xe8c840), npc: "Don Campanada", hello: "¡Doce uvas para ti!"},
}

func festByID(id string) *festDef {
	for _, d := range festDefs {
		if d.id == id {
			return d
		}
	}
	return nil
}

// festExcludedIcons: the parties that never get a festival (by their campaign icon): the final station, the secret
// screens and the new special parties of other teams (maze, scooter).
var festExcludedIcons = map[string]bool{
	"station": true, "jurassic": true, "hell": true, "maze": true, "labyrinth": true, "laberinto": true, "scooter": true, wallyIcon: true, royaleIcon: true, huntedIcon: true,
}

var (
	festForce string     // -festival <id>: forced on the party of -level (debug)
	dbgFest   int        // the DEBUG row: 0 = random (the normal), 1 = never, 2.. = that festival on the next parties
	festRng   *rand.Rand // own dice (never g.rng)
	festSeed  int64      // tests: non-zero = deterministic dice
)

func init() {
	flag.StringVar(&festForce, "festival", "", "force the festival <id> on the party of -level: navidad, halloween, valentin, carnaval, nuevo (festival.go, debug)")
}

func festDice() *rand.Rand {
	if festRng == nil {
		sd := festSeed
		if sd == 0 {
			sd = time.Now().UnixNano()
		}
		festRng = rand.New(rand.NewSource(sd))
	}
	return festRng
}

// festPick: the pure choice. eligible false -> never; otherwise the festival with probability chance (0 = none).
func festPick(r *rand.Rand, chance float64, eligible bool) *festDef {
	if !eligible || r == nil {
		return nil
	}
	if r.Float64() >= chance {
		return nil
	}
	return festDefs[r.Intn(len(festDefs))]
}

// festEligible: may party i (its def) be a festival?
func (g *Game) festEligible(i int, d *LevelDef) bool {
	if d == nil || i < 0 || i >= len(levelDefs) { // the island (1000) and hell (1001) live outside the list
		return false
	}
	if g.noRandomExtras() || g.stealth || g.fromEditor || g.dc != nil {
		return false
	}
	if bossDefForLevel(i) != nil || g.bossWants(i) || g.bossRun.on {
		return false
	}
	if festExcludedIcons[d.Icon] {
		return false
	}
	return true
}

// festRun: the festival of the party in play. A global (like twistCur): g tells whose party it is.
type festRun struct {
	g       *Game
	def     *festDef
	t       float64
	bannerT float64
	decor   []festDecor
	npc     *festNPC
	imp     [2]float64 // seconds of impunity left, per player
	gifts   [2]int
	cool    [2]float64
	heads   map[festHeadKey]festHeadBox
}

var festCur festRun

// festNow: the running festival of this game (nil: none).
func (g *Game) festNow() *festRun {
	if festCur.g != g || festCur.def == nil {
		return nil
	}
	return &festCur
}

// festID: the id of the running festival ("" none).
func (g *Game) festID() string {
	if f := g.festNow(); f != nil {
		return f.def.id
	}
	return ""
}

// festReset: a party begins (loadLevel): roll this party's festival with the own dice.
func (g *Game) festReset() {
	festCur = festRun{g: g}
	if g.lvl == nil || g.lvl.Def == nil {
		return
	}
	var d *festDef
	forced := festByID(festForce)
	if dbgFest >= 2 && dbgFest-2 < len(festDefs) {
		forced = festDefs[dbgFest-2]
	}
	ok := g.festEligible(g.levelIdx, g.lvl.Def)
	switch {
	case !ok || dbgFest == 1:
	case forced != nil:
		d = forced
	default:
		d = festPick(festDice(), festChance, true)
	}
	if d == nil {
		return
	}
	festCur.def = d
	festCur.bannerT = festBannerLife
	festCur.heads = map[festHeadKey]festHeadBox{}
	rng := rand.New(rand.NewSource(festDice().Int63()))
	g.festPlaceDecor(rng)
	g.festSpawnNPC(rng)
}

// festTick: every frame of play.
func (g *Game) festTick(dt float64) {
	f := g.festNow()
	if f == nil {
		return
	}
	f.t += dt
	if f.bannerT > 0 {
		f.bannerT -= dt
	}
	for i := range f.imp {
		if f.imp[i] > 0 {
			f.imp[i] = math.Max(0, f.imp[i]-dt)
		}
		if f.cool[i] > 0 {
			f.cool[i] -= dt
		}
	}
	g.festNPCTick(f, dt)
}

// festHides: nobody sees the player standing at q while a gift of impunity runs (called from sees(), like the gold suit).
func (g *Game) festHides(q Vec) bool {
	f := g.festNow()
	if f == nil {
		return false
	}
	for _, p := range g.players() {
		if p != nil && p.pos == q {
			if i := g.playerIndex(p); i >= 0 && i < 2 && f.imp[i] > 0 {
				return true
			}
		}
	}
	return false
}

// festDrawBack / festDrawFront / festDrawItems: the hooks of draw.go.
func (g *Game) festDrawBack(dst *ebiten.Image) {
	if f := g.festNow(); f != nil {
		g.festDecorBack(dst, f)
	}
}

func (g *Game) festDrawFront(dst *ebiten.Image) {
	if f := g.festNow(); f != nil {
		g.festDecorFront(dst, f)
		g.festImpMarks(dst, f)
		g.festNPCBubble(dst, f)
	}
}

// festDrawBanner: the message of the start under the title of the party (HUD layer).
func (g *Game) festDrawBanner(dst *ebiten.Image) {
	f := g.festNow()
	if f == nil || f.bannerT <= 0 || g.mode != ModePlay {
		return
	}
	a := math.Min(1, f.bannerT)
	w, h := g.bubbleFor(f.def.msg, 2, 12, 6, true)
	x := math.Round((screenW - w) / 2)
	y := math.Round(g.levelTitleBottom() + 16 + 2) // 16 px under the box of the party card (leveltitle.go); its frame is 2 px
	if y < 16 {
		y = 16
	}
	fillRect(dst, x-2, y-2, w+4, h+4, fa(f.def.col, a))
	fillRect(dst, x, y, w, h, fa(color.RGBA{14, 10, 24, 255}, a))
	c := fa(color.RGBA{255, 244, 214, 255}, a)
	g.textInBox(dst, f.def.msg, x, y, w, h, c, 2, true)
}

// festDbgName: the value of the DEBUG row (Spanish, translated by tr).
func festDbgName() string {
	switch {
	case dbgFest <= 0:
		return "al azar"
	case dbgFest == 1:
		return "ninguna"
	case dbgFest-2 < len(festDefs):
		return festTitle(festDefs[dbgFest-2].id)
	}
	return "al azar"
}

// festTitle: the name of the festival, for menus.
func festTitle(id string) string {
	switch id {
	case "navidad":
		return "Navidad"
	case "halloween":
		return "Halloween"
	case "valentin":
		return "San Valentín"
	case "carnaval":
		return "Carnaval"
	}
	return "Año Nuevo"
}
