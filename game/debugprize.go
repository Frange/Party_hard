package game

import (
	"image/color"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The DEBUG secret (v1.8.2, retold in v1.9.1). The secret code (up, up, down, down, left, right, left, right) in the main menu offers
// the DEBUG row (konamiStep; nothing to win, it lasts until the game is closed and nothing is saved) on ANY save, even a new one
// (v1.9.1: the rule "only after beating Satan" was revoked, the developer needs it to test). At 100 % COMPLETED (the gold mode) with the secret island won (murreyReady) the player is
// told in the party to go back to the menu, where Murrey proposes the hell (menu_murray.go) WITHOUT telling the code; after beating
// Satan the first time Murrey shows the code on a card at the end of the hell (hell_end.go hesCode), which turns DEBUG on for that
// session; his icon stays fixed in the menu to recall it.
// Progress.DebugPrize: 0 = not yet, 1 = 100 % reached and Murrey has not spoken yet (saved so: if the game is closed before the
// player sees it, he comes out next time), 2 = he spoke (the icon shows). Old saves have 0 (omitempty: the signed save does
// not change until then); a save with 2 never repeats the sequence. Wiping the progress drops it. The talk waits for the
// celebration of the last trophy (alltrophiesfx.go) and for the ending: they never overlap.
// ---------------------------------------------------------------------------

const (
	debugPrizePending = 1
	debugPrizeSeen    = 2
)

// konamiSeq: the secret sequence of the main menu.
var konamiSeq = []Action{actUp, actUp, actDown, actDown, actLeft, actRight, actLeft, actRight}

// debugAvail: is the DEBUG row of the main menu offered? (the secret code, which konamiStep accepts on any save, a
// command line flag or the developer file)
func (g *Game) debugAvail() bool {
	return g.debugMenu || g.konamiOn || (!g.debugOff && debugFlagFile())
}

// konamiStep watches the main menu for the secret sequence; true when it has just been completed.
func (g *Game) konamiStep() bool {
	for _, a := range []Action{actUp, actDown, actLeft, actRight} {
		if !a.just() {
			continue
		}
		switch {
		case a == konamiSeq[g.konami]:
			g.konami++
		case a == actUp:
			g.konami = 1
		default:
			g.konami = 0
		}
		break
	}
	if g.konami < len(konamiSeq) {
		return false
	}
	g.konami = 0
	if !g.konamiOn {
		g.konamiOn, g.debugOff = true, false
		g.mainSel = 0 // the DEBUG row is the first
		g.menuMsg, g.menuMsgT = "MODO DEBUG DESBLOQUEADO", 3
		g.snd.Play("win")
	}
	return true
}

// debugFlagFile: developer shortcut. An empty file called debug.flag next to progress.json offers the DEBUG row without
// flags and without winning the island. Nothing is written anywhere, and the testers do not have the file (build.sh and
// mkpatch leave it out). Read every 2 s at most (the menu asks every frame).
func debugFlagFile() bool {
	if debugFlagForce != 0 {
		return debugFlagForce > 0
	}
	if now := time.Now(); now.Sub(debugFlagAt) > 2*time.Second {
		debugFlagAt, debugFlagVal = now, false
		if root := assetsRoot(false); root != "" && !noAssets {
			debugFlagVal = debugFlagIn(root)
		}
	}
	return debugFlagVal
}

// debugFlagIn: is there a debug.flag in this data folder?
func debugFlagIn(root string) bool {
	_, err := os.Stat(filepath.Join(root, "debug.flag"))
	return err == nil
}

var (
	debugFlagAt    time.Time
	debugFlagVal   bool
	debugFlagForce int // tests: 1 = file present, -1 = absent (0 = look at the disk)
)

// murreyReady: the condition of Murrey's offer (v1.9.1): EVERYTHING at 100 % (the gold menu: every party, every trophy that counts
// -the optional 2-player ones do not, trophies_opt.go-, every character, VIP, killer, cop and the whole shop) AND the secret island
// (Isla Nublada / Parque Fiestásico) won, with its ending seen. Never a DEBUG override.
func (g *Game) murreyReady() bool { return g.menuTier() == tierGold && g.islandWon() }

// grantDebugPrize: the save is at 100 % COMPLETED (menuTier() == tierGold: the whole campaign, every trophy and the whole shop, the
// same measure as the "COMPLETADO" block; the real state of the save, never a -menumode or DEBUG override). Only once, and never
// inside a DEBUG session (its progress is a copy). It runs in the menu and, every half second, inside a party: there the player is
// told with a notification of the queue of pop-ups (done100Toast) to go back to the menu, where Murrey waits (menu_murray.go).
func (g *Game) grantDebugPrize() {
	if g.progress.DebugPrize != 0 || debugSnap != nil || g.dbg.tier != 0 || !g.murreyReady() {
		return
	}
	g.progress.DebugPrize = debugPrizePending
	saveProgress(g.progress)
	if g.mode == ModePlay && !g.trophyQuiet {
		g.queueDone100Toast()
	}
	if g.mode == ModeLevelDone && !g.trophyQuiet && g.done100Res == 0 { // the last thing was won with this party: the result screen tells it
		g.done100Res = 0.001
		g.snd.Play("win")
	}
}

// updateDone100Result: on the end-of-party screen (the fireworks and the newspaper) the save may have just reached 100 % (the last
// trophy or medal arrived with the win, after the last check of the party). Every half second it asks the same question as the party
// does; when the answer is yes for the first time (grantDebugPrize writes the pending state: only once) the notification slides
// down over the screen for toastLife seconds (trophies.go drawToast), and Murrey waits in the menu as always.
func (g *Game) updateDone100Result(dt float64) {
	if g.done100Res > 0 {
		if g.done100Res += dt; g.done100Res > done100Life {
			g.done100Res = -1 // shown: never again until the next 100 % (it never comes: the prize is granted once)
		}
		return
	}
	if g.done100Res < 0 {
		return
	}
	if g.done100T++; g.done100T%30 == 0 {
		g.grantDebugPrize()
	}
}

// done100Life: how long the pop-up "100 % COMPLETADO" stays (v1.9.1: 4 s more than the other pop-ups, toastLife; it is the one
// that sends the player to Murrey, so it must be read in peace).
const done100Life = toastLife + 4.0

// toastLifeOf: the seconds a pop-up of the queue stays on screen.
func toastLifeOf(tt trophyToast) float64 {
	if tt.done100 {
		return done100Life
	}
	return toastLife
}

// queueDone100Toast: the pop-up "100 % COMPLETADO" joins the queue of the party (trophies.go draws it like a trophy).
func (g *Game) queueDone100Toast() {
	g.toasts = append(g.toasts, trophyToast{done100: true})
	g.snd.Play("win")
}

// checkDone100: inside a party: every 30 frames, is the save at 100 % now?
func (g *Game) checkDone100() {
	if g.done100T++; g.done100T%30 == 0 {
		g.grantDebugPrize()
	}
}

// done100Head / done100Sub: the texts of the pop-up (Spanish; tr() translates them).
const (
	done100Head = "¡100 % COMPLETADO!"
	done100Sub  = "Vuelve al menú: alguien te espera..."
)

// drawDone100Toast: the content of the pill (the dark rounded box is drawn by drawToast): a gold medal with "100" and two lines.
func (g *Game) drawDone100Toast(dst *ebiten.Image, x, y, w, h float64) {
	cx, cy := x+36, y+h/2
	filledEllipse(dst, cx, cy, 24, 24, rgb(0x2a2c3a))
	filledEllipse(dst, cx, cy, 20, 20, rgb(0xe8c040))
	g.drawTextC(dst, "100", cx, cy-7, rgb(0x5a3a08), 1.6)
	g.drawText(dst, g.fitText(tr(done100Head), 1.6, w-72-16), x+72, y+12, rgb(0xffe070), 1.6)
	g.drawText(dst, g.fitText(tr(done100Sub), 1, w-72-16), x+72, y+40, rgb(0xb8b0d0), 1)
}

// the arrows of the secret code in Murrey's bubble (menu_murray.go)
const prizeArrowSize, prizeArrowGap = 11, 26.0

// drawArrowDir: a solid arrow (head and stem, whole pixels) centred at cx, cy; dir 0 up, 1 down, 2 left, 3 right.
func drawArrowDir(dst *ebiten.Image, cx, cy float64, n int, dir int, col color.RGBA) {
	f := float64(n)
	put := func(u, v, w, h float64) { // u along the arrow (tip at +), v across; mapped to the direction
		switch dir {
		case 0:
			fillRect(dst, cx+v, cy-u-h, w, h, col)
		case 1:
			fillRect(dst, cx+v, cy+u, w, h, col)
		case 2:
			fillRect(dst, cx-u-h, cy+v, h, w, col)
		default:
			fillRect(dst, cx+u, cy+v, h, w, col)
		}
	}
	for k := 0; k < n; k++ { // the head: rows that get narrower towards the tip
		put(float64(k), -float64(n-1-k), float64(2*(n-1-k)+1), 1)
	}
	put(-f, -3, 6, f) // the stem, behind the head
}
