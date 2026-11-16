package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// INVITADO SECRETO (v1.4.1): in some parties (1 in 3, with its OWN dice, never g.rng) one ordinary guest of the party
// is the secret guest: a small golden star floats over his head. Find him and ELIMINATE him (the core of the game: he
// is one more kill of the party, counted like any other in BAJAS x/N, stars and police; nothing is added there) and
// the party pays secretGuestPts when it is WON, like the RETO (levelscore.go previewFinish, after the x5; never
// multiplied). One short line at the start ("Hoy hay un invitado secreto...") and one toast when he falls by your hand;
// the newspaper shows the points in the score table and may print a small news about him (newspaper_party.go).
//
//   - who: an ordinary guest (no VIP staff, no stage artist, no famous or named guest, no kid or quirk, no armed one,
//     no arsonist, no invitation carrier, no special group), chosen once the level hint plate is gone.
//   - which parties: campaign parties only (not the island, not STEALTH, not the RETO DE HOY, not the editor); the
//     debug flag -secretguest 1 forces him on the party of -level (2: also eliminates him at once, for captures).
//   - lost: if somebody else kills him (another killer, an animal...) or he leaves the party, he is gone for this party.
//
// Everything lives in memory (secretBook): nothing is saved in the progress.
// ---------------------------------------------------------------------------

const (
	secretGuestPts  = 300 // a RETO's size (300-700)
	secretGuestOdds = 3   // 1 in N parties
)

// secretDice: the own dice of the secret guest (tests replace it).
var secretDice = rand.New(rand.NewSource(time.Now().UnixNano() ^ 0x5ec2e7))

// secretForce: the debug flag -secretguest (1 = force him, 2 = force him and eliminate him at once).
var secretForce int

// secretRun: the secret guest of the party in progress.
type secretRun struct {
	g      *Game
	lvl    *Level
	armed  bool   // this party has one (decided at the start)
	gu     *Guest // nil until he is chosen
	said   bool   // the start line was shown
	got    bool   // eliminated by a player: the points come when the party is won
	lost   bool   // somebody else got him / he left
	name   string // his name as the game showed it (set when he falls)
	fem    bool
	toastd bool
}

var secretBook secretRun

// secretNow: the secret guest of g's party on screen (nil when this party has none).
func (g *Game) secretNow() *secretRun {
	s := &secretBook
	if g == nil || s.g != g || s.lvl != g.lvl || g.lvl == nil || !s.armed {
		return nil
	}
	return s
}

// secretBegin: called by startLevel after loadLevel (next to retoBegin). Rolls the dice for this party.
func (g *Game) secretBegin() {
	secretBook = secretRun{g: g, lvl: g.lvl}
	if g.lvl == nil || g.stealth || g.dc != nil || g.fromEditor || g.isIsland() || g.levelIdx < 0 || g.levelIdx >= campaignN {
		return
	}
	switch {
	case secretForce > 0:
		secretBook.armed = true
	default:
		secretBook.armed = secretDice.Intn(secretGuestOdds) == 0
	}
}

// secretCandidate: can this guest be the secret one? (an ordinary guest of the party)
func (g *Game) secretCandidate(gu *Guest) bool {
	if gu == nil || gu.out() || gu.perf != "" || gu.py != nil || gu.keep || gu.name != "" || gu.vipCard || gu.famousOK ||
		gu.quirk != "" || gu.armed || gu.leader != nil || gu.inside != nil || gu == g.suspect || gu.cs == nil || gu.cs.Spec == nil {
		return false
	}
	if g.personaOf(gu) != psUndecided || (g.badNow() != nil && badBook.gu == gu) { // one mark per head (personality.go)
		return false
	}
	return !g.isFamous(gu.cs.Spec.Name) && !isKidSlug(gu.cs.Spec.Name)
}

// secretPick: one candidate with the own dice (nil when there is none).
func (g *Game) secretPick(r *rand.Rand) *Guest {
	var pool []*Guest
	for _, gu := range g.guests {
		if g.secretCandidate(gu) {
			pool = append(pool, gu)
		}
	}
	if len(pool) == 0 {
		return nil
	}
	return pool[r.Intn(len(pool))]
}

// secretGuestTick: called every frame of the party (next to retoTick).
func (g *Game) secretGuestTick() {
	s := g.secretNow()
	if s == nil || g.mode != ModePlay || s.got || s.lost {
		return
	}
	if s.gu == nil {
		if g.time < 1 || g.sb.active() || g.levelHintActive() {
			return
		}
		if s.gu = g.secretPick(secretDice); s.gu == nil {
			s.armed = false // nobody fits: no secret guest in this party
			return
		}
		if secretForce > 0 {
			fmt.Printf("secretguest: at %.0f,%.0f\n", s.gu.pos.X, s.gu.pos.Y)
		}
	}
	if !s.said {
		s.said = true
		g.say(tr("Hoy hay un invitado secreto (estrella dorada)"))
	}
	if secretForce == 2 && g.time > 1.5 {
		g.credit = true
		g.killGuest(s.gu, false)
		g.credit = false
		return
	}
	if s.gu.gone && !s.gu.dead {
		s.lost = true
		g.say(tr("El invitado secreto se ha ido de la fiesta"))
		return
	}
	for _, gu := range g.guests { // still in the party? (the people limit may take a guest out)
		if gu == s.gu {
			return
		}
	}
	s.lost = true
}

// secretKilled: killGuest's hook (after the body got its name). credited = the kill is a player's.
func (g *Game) secretKilled(gu *Guest, credited bool) {
	s := g.secretNow()
	if s == nil || s.gu != gu || s.got || s.lost {
		return
	}
	if !credited {
		s.lost = true
		g.say(tr("El invitado secreto cayó por otra mano"))
		return
	}
	s.got = true
	s.name = paperFamousName(ensureNick(gu)) // he already has his name: the body label was set a moment ago
	s.fem = gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Female
	if !s.toastd {
		s.toastd = true
		g.toasts = append(g.toasts, trophyToast{secretGuest: secretGuestPts, name: s.name, lvl: g.lvl})
	}
}

// secretBonus: the points of the secret guest for the final total (0 when there is none or he was not found).
func (g *Game) secretBonus() int {
	if s := g.secretNow(); s != nil && s.got {
		return secretGuestPts
	}
	return 0
}

// secretFound: the name of the secret guest eliminated in this party ("" when none) for the newspaper.
func (g *Game) secretFound() ptPerson {
	if s := g.secretNow(); s != nil && s.got && s.name != "" {
		return ptPerson{name: s.name, fem: s.fem}
	}
	return ptPerson{}
}

// secretDemo: -leveldonedemo with -secretguest: the newspaper of the demo with the secret guest found (debug only).
func (g *Game) secretDemo() {
	if secretForce == 0 {
		return
	}
	secretBook = secretRun{g: g, lvl: g.lvl, armed: true}
	s := &secretBook
	if s.gu = g.secretPick(secretDice); s.gu != nil {
		s.got, s.toastd = true, true
		s.name = paperFamousName(ensureNick(s.gu)) // debug only: the demo may draw names
		s.fem = s.gu.cs != nil && s.gu.cs.Spec != nil && s.gu.cs.Spec.Female
	}
}

// ---- drawing ------------------------------------------------------------------------------------------------------

// secretStarMask: the 9x9 star over his head ('#' dark outline, 'o' gold, '*' light gold).
var secretStarMask = [9]string{
	"....#....",
	"...#*#...",
	"...#o#...",
	"####o####",
	"#*ooooo*#",
	".#ooooo#.",
	".#oo#oo#.",
	"#oo#.#oo#",
	"###...###",
}

var secretStarImg *ebiten.Image

func secretStarImage() *ebiten.Image {
	if secretStarImg == nil {
		b := newPix(9, 9)
		for y, row := range secretStarMask {
			for x, ch := range row {
				switch ch {
				case '#':
					b.set(x, y, rgb(0x3a2606))
				case 'o':
					b.set(x, y, rgb(0xf0c030))
				case '*':
					b.set(x, y, rgb(0xfff2a0))
				}
			}
		}
		secretStarImg = b.img()
	}
	return secretStarImg
}

// drawSecretGuest: the little golden star over the secret guest's head (screen overlay, next to the VIP tags).
func (g *Game) drawSecretGuest(dst *ebiten.Image) {
	s := g.secretNow()
	if s == nil || s.gu == nil || s.got || s.lost || g.mode != ModePlay || s.gu.out() || s.gu.inside != nil {
		return
	}
	if lk := g.lastKiller; lk.guest == s.gu && g.policeCalled { // the cuffs go there: no two marks on one head
		return
	}
	x := math.Round(g.wx(s.gu.pos.X)) - 4
	y := math.Round(g.wy(s.gu.pos.Y)) - 45 + math.Round(math.Sin(g.time*3)) // ~5 px over an ordinary guest's head
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	dst.DrawImage(secretStarImage(), op)
}

// ---- the toast ----------------------------------------------------------------------------------------------------

func secretToastLines(tt trophyToast) (string, string) {
	head := tr("¡INVITADO SECRETO!")
	if tt.name != "" {
		head += "  " + tt.name
	}
	return head, fmt.Sprintf(tr("+%d puntos al terminar la fiesta"), tt.secretGuest)
}

func (g *Game) secretToastW(tt trophyToast) float64 {
	a, b := secretToastLines(tt)
	w := retoToastPadL + maxF(g.textW(a, 1), g.textW(b, 1)) + retoToastPadR
	return float64(int(maxF(medalToastW, w)+1) &^ 1)
}

// drawSecretToast: the star in its circle and the two lines of the card (same pill as the RETO card).
func (g *Game) drawSecretToast(dst *ebiten.Image, tt trophyToast, x, y, h float64) {
	cx, cy := x+26, y+h/2
	filledEllipse(dst, cx, cy, 17, 17, rgb(0x2a2c3a))
	filledEllipse(dst, cx, cy, 14, 14, rgb(0x3a3c4e))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(2, 2)
	op.GeoM.Translate(math.Round(cx)-9, math.Round(cy)-9)
	dst.DrawImage(secretStarImage(), op)
	a, b := secretToastLines(tt)
	g.drawText(dst, a, x+retoToastPadL, y+7, rgb(0xf0c030), 1)
	g.drawText(dst, b, x+retoToastPadL, y+24, rgb(0xf4f6ff), 1)
}

func init() {
	for k, v := range map[string]string{
		"Hoy hay un invitado secreto (estrella dorada)": "There's a secret guest today (golden star)",
		"El invitado secreto se ha ido de la fiesta":    "The secret guest has left the party",
		"El invitado secreto cayó por otra mano":        "The secret guest fell by another hand",
		"¡INVITADO SECRETO!":                            "SECRET GUEST!",
		"Invitado secreto":                              "Secret guest",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
