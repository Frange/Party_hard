package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// STEALTH mode in the LEVEL SELECTOR (v1.9.204).
//   - It is offered only in the parties listed in sthLevels (by icon, like campaignOrder: small, easy to extend) and
//     only once the SECOND BOSS of the campaign is beaten (sthUnlocked; v1.9.207: it used to ask for every party of the
//     campaign, so hardly anybody saw the mode). From then on it is open in the parties of the list that the player has
//     already won (sthOpenFor): a party reached but not won yet keeps its padlock.
//   - On those two cards a "SIGILO" button (the key S, or a click) starts the party in the mode: locked (padlock and
//     the reason) until then.
//   - While the mode runs from the selector the progress is FROZEN and given back when it ends (sthFrozen): nothing
//     is saved, no stat, trophy or unlock can come from it. The end goes back to the selector.
// ---------------------------------------------------------------------------

// sthLevels: the parties that offer the stealth mode, by icon. Chosen for the map (see CHANGELOG v1.9.204): corridors
// and cover for five patrols, no boss and no special mechanic. To offer it in another party, add its icon.
var sthLevels = []string{"house", "italy"}

// sthOffered: does the party at campaign index idx offer the stealth mode?
func sthOffered(idx int) bool {
	if idx < 0 || idx >= len(campaignLevels) {
		return false
	}
	ic := campaignLevels[idx].icon
	for _, s := range sthLevels {
		if s == ic {
			return true
		}
	}
	return false
}

// dbgSthUnlock: -sthunlock (debug): the selector counts the boss and every party as won.
var dbgSthUnlock bool

// sthGateIcon: the party whose win opens the mode: the second boss of the campaign (row 12, the ski resort: DJ VENTISCA + DJ CELLISCA).
const sthGateIcon = "snow"

// sthUnlocked: has the player beaten the second boss?
func (g *Game) sthUnlocked() bool {
	return dbgSthUnlock || g.levelWon(campaignIdx(sthGateIcon))
}

// sthOpenFor: is the mode open in party idx? It offers it, the second boss is beaten and the player has won this party (a party that
// Murrey passed for him is not won, murrey_skip.go).
func (g *Game) sthOpenFor(idx int) bool {
	return sthOffered(idx) && g.sthUnlocked() && (dbgSthUnlock || g.levelWon(idx))
}

// sthFreeze: the progress as it was before a stealth party started from the selector.
type sthFreeze struct {
	snap       Progress
	prevFrozen bool
}

// startStealthFromSelector: the stealth party of campaign party idx, from the selector. One player or two, as the
// 2 players switch of the menu says.
func (g *Game) startStealthFromSelector(idx int) bool {
	if !g.sthOpenFor(idx) || !g.partyReached(idx) {
		return false
	}
	if g.sthFrozen == nil {
		g.sthFrozen = &sthFreeze{snap: cloneProgress(g.progress), prevFrozen: progressFrozen}
		progressFrozen = true
	}
	g.startStealthN(idx, twoPlayerMode || dbgTwoPlayers)
	return true
}

// stealthFreezeWatch: every frame: once the stealth party is over (left from the pause window, the end of the party...)
// the progress is given back exactly as it was.
func (g *Game) stealthFreezeWatch() {
	if g.sthFrozen != nil && !g.stealth && !g.stealthNext {
		g.progress = g.sthFrozen.snap
		progressFrozen = g.sthFrozen.prevFrozen
		g.sthFrozen = nil
	}
}

// helpModeList: the lines of "MODOS Y OBJETOS" of the help window. The stealth mode lists only what it has: the box
// (and the decoy noise with two players); no traps, suits, VIP tags or hiding places.
func (g *Game) helpModeList() []helpModeLine {
	if !g.stealth {
		return helpModes
	}
	l := []helpModeLine{helpModes[0]}
	if g.stealth2 {
		l = append(l, helpModes[1])
	}
	return l
}

// ---- the SIGILO button of the card ---------------------------------------------------------------------------

const (
	sthBtnH       = 20.0 // the button, inside the card, over the line of records
	sthBtnReserve = sthBtnH + selCardGap
)

// sthCardIdx: the campaign party whose card (row sel) carries the stealth button, -1 if it has none.
func (g *Game) sthCardIdx(sel, shown int) int {
	if sel < 0 || sel >= shown {
		return -1
	}
	idx := campaignAtSlot(sel)
	if !sthOffered(idx) || !g.partyReached(idx) {
		return -1
	}
	return idx
}

// sthBtnRect: x, y, w, h of the button: the width of the card's text, 8 px over the divider of the records.
func sthBtnRect() (x, y, w, h float64) {
	divY, divX, divW, _, _, _ := recCardGeom()
	return divX, divY - selCardGap - sthBtnH, divW, sthBtnH
}

// sthBtnLabel: what the button of party idx says: the reason of its padlock, or the key that starts the mode.
func (g *Game) sthBtnLabel(idx int) string {
	switch {
	case !g.sthUnlocked():
		return sthLockBoss
	case !g.sthOpenFor(idx):
		return sthLockParty
	}
	if twoPlayerMode {
		return fmt.Sprintf("%s: MODO SIGILO (2J)", actKeyName(0, actDance))
	}
	return fmt.Sprintf("%s: MODO SIGILO", actKeyName(0, actDance))
}

func sthCursorIn(x, y, w, h float64) bool {
	if mouseMenuOff {
		return false
	}
	cx, cy := mouseCursorFn()
	return float64(cx) >= x && float64(cx) < x+w && float64(cy) >= y && float64(cy) < y+h
}

// drawStealthButton: over the records line of the card of an offered party: open (olive green, the key) or locked (padlock
// and the reason).
func (g *Game) drawStealthButton(dst *ebiten.Image, sel, shown int) {
	if g.sthCardIdx(sel, shown) < 0 {
		return
	}
	x, y, w, h := sthBtnRect()
	idx := g.sthCardIdx(sel, shown)
	open := g.sthOpenFor(idx)
	edge, bg, ink := rgb(0x46503a), rgb(0x16181a), rgb(0x8a8e80)
	if open {
		edge, bg, ink = rgb(0x8ab04a), rgb(0x1c2a14), rgb(0xe4f0c8)
		if sthCursorIn(x, y, w, h) {
			bg = rgb(0x2c4018)
		}
	}
	fillRect(dst, x, y, w, h, edge)
	fillRect(dst, x+1, y+1, w-2, h-2, bg)
	label := tr(g.sthBtnLabel(idx))
	iw := 12.0
	tw, _ := g.textInk(label, 1, false)
	left := math.Round(x + (w-tw-iw-6)/2)
	if open {
		sthHelmetIcon(dst, left, y+math.Round((h-10)/2))
	} else {
		g.drawLock(dst, left, y+math.Round((h-11)/2))
	}
	g.textInBox(dst, g.sthBtnLabel(idx), left+iw+6, y, tw+2, h, ink, 1, false)
}

// sthHelmetIcon: a tiny helmet (12 x 10), the badge of the soldiers.
func sthHelmetIcon(dst *ebiten.Image, x, y float64) {
	fillRect(dst, x+2, y, 8, 1, rgb(0x10140c))
	fillRect(dst, x+1, y+1, 10, 1, rgb(0x10140c))
	fillRect(dst, x+2, y+1, 8, 5, rgb(0x6a8a3a))
	fillRect(dst, x+3, y+2, 3, 2, rgb(0x8ab04a))
	fillRect(dst, x, y+6, 12, 2, rgb(0x10140c))
	fillRect(dst, x+1, y+6, 10, 1, rgb(0x56683a))
	fillRect(dst, x+3, y+8, 6, 2, rgb(0xd0a070))
}

// sthSelectorInput: the key (F, the pad's triangle) or a click on the button of the selected card. True when the
// stealth party started.
func (g *Game) sthSelectorInput(shown int) bool {
	idx := g.sthCardIdx(g.menuSel, shown)
	if idx < 0 {
		return false
	}
	x, y, w, h := sthBtnRect()
	click := mouseClickFn() && sthCursorIn(x, y, w, h)
	if !actDance.just() && !click {
		return false
	}
	switch {
	case !g.sthUnlocked():
		g.say(sthSayBoss)
		return false
	case !g.sthOpenFor(idx):
		g.say(sthSayParty)
		return false
	}
	return g.startStealthFromSelector(idx)
}

// the reasons of the padlock (the button) and what the game says when the locked button is pressed
const (
	sthLockBoss  = "SIGILO: vence al segundo jefe"
	sthLockParty = "SIGILO: gana antes esta fiesta"
	sthSayBoss   = "El modo sigilo se abre al vencer al segundo jefe"
	sthSayParty  = "El modo sigilo de una fiesta se abre al ganarla"
)

func init() {
	for es, en := range map[string]string{
		sthLockBoss:            "STEALTH: beat the second boss",
		sthLockParty:           "STEALTH: win this party first",
		"%s: MODO SIGILO":      "%s: STEALTH MODE",
		"%s: MODO SIGILO (2J)": "%s: STEALTH MODE (2P)",
		sthSayBoss:             "The stealth mode opens when you beat the second boss",
		sthSayParty:            "The stealth mode of a party opens when you win it",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}
