package game

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// One or two players: the switch of the main menu, who plays with what, and the
// rows of the settings screen for player 2. The rest of the two-player game lives
// in input2.go (how the keys and pads are read), wardrobe.go (the clothes of each
// player) and the core of the game.
//
//   twoPlayerMode   the 1 / 2 switch. Saved in settings.json ("players"); 1 by default.
//   devPref         what each player plays with: -2 automatic, -1 keyboard, n >= 0 the
//                   n-th gamepad. Automatic: two pads -> a pad each; one pad -> player 1 on
//                   the keyboard and player 2 on the pad; no pad -> both share the keyboard
//                   (player 1 W A S D, player 2 the arrow keys).
//   binds2          the keys and pad buttons of player 2 (input2.go): arrows, right Shift
//                   and . , / by default, and P N H U Y B T for back, confirm, the event key
//                   and the powers. Player 2 has every action player 1 has (same list, same
//                   rows in the settings); the party-wide ones (event key, powers, pause)
//                   fire when either player presses his own key (Action.justEither).
//   autoDevices()   the device of each player (input2.go): what the game uses when a party
//                   starts, and again each frame while two play, so a pad that is plugged in
//                   or pulled out takes effect at once.
//   wardrobeNumPlayers (wardrobe.go) answers 2 when this switch says so (twoPlayerMode).
// ---------------------------------------------------------------------------

// the actions each player has his own keys for: all of them (movement, run, stab, interact, dance, back,
// confirm, the event key and the powers), so player 2 rebinds exactly what player 1 does
const actPlayerCount = int(actCount)

const devAutoPref = -2 // "choose for me" in devPref

var (
	twoPlayerMode bool
	devPref       = [2]int{devAutoPref, devAutoPref}
)

type savedPlayers struct {
	Two  bool `json:"two"`
	Dev1 int  `json:"dev1"`
	Dev2 int  `json:"dev2"`
}

// loadPlayerSettings reads the player mode, the devices and the keys of player 2 (settings.json).
// A file written before there were two players has none of them: the defaults stay.
func loadPlayerSettings() {
	raw := readSettingsFile()
	binds2 = defaultBindings2()
	var saved [actCount]bool
	for i := 0; i < actPlayerCount; i++ {
		var sb savedBinding
		if m, ok := raw["p2_"+actionIDs[i]]; ok && json.Unmarshal(m, &sb) == nil {
			binds2[i], saved[i] = bindingFrom(sb, binds2[i]), true
		}
	}
	if settingsControlsRev(raw) < controlsRev { // old default pad buttons -> the new ones (input.go)
		migratePads(&binds2, saved)
	}
	dropTakenDefaults2(saved)
	resolveKeyClashes()
	ambientBloodPref, bloodNoticeSeen = true, false // an old file without them: blood ON when unlocked, notice not shown yet
	if m, ok := raw["ambient_blood"]; ok {
		var b bool
		if json.Unmarshal(m, &b) == nil {
			ambientBloodPref = b
		}
	}
	if m, ok := raw["blood_notice"]; ok {
		var b bool
		if json.Unmarshal(m, &b) == nil {
			bloodNoticeSeen = b
		}
	}
	hudSmall = false // "hud_small": the size of the HUD panel (hudsize.go); a file without it: big
	if m, ok := raw["hud_small"]; ok {
		var b bool
		if json.Unmarshal(m, &b) == nil {
			hudSmall = b
		}
	}
	fullscreenPref = true // "fullscreen" (fullscreen.go); a file without it (never chosen): full screen
	if m, ok := raw["fullscreen"]; ok {
		var b bool
		if json.Unmarshal(m, &b) == nil {
			fullscreenPref = b
		}
	}
	bloodSettingsLoad(raw) // "blood": the general blood switch (blood_switch.go); a file without it: YES
	volSettingsLoad(raw)   // "music_volume" / "sfx_volume" (audio_volume.go); a file without them: 100
	twoPlayerMode, devPref = false, [2]int{devAutoPref, devAutoPref}
	sp := savedPlayers{Dev1: devAutoPref, Dev2: devAutoPref}
	if m, ok := raw["players"]; ok && json.Unmarshal(m, &sp) == nil {
		twoPlayerMode = sp.Two
		for i, d := range [2]int{sp.Dev1, sp.Dev2} {
			if d >= devAutoPref && d < 8 {
				devPref[i] = d
			}
		}
	}
}

// resolveDevices turns the preferences into the device of each player, given the connected pads.
func resolveDevices(pref [2]int, pads int) [2]int {
	d, auto := pref, smartDevices(pads)
	for i := range d {
		if d[i] == devAutoPref {
			d[i] = auto[i]
		}
	}
	if d[0] == d[1] && d[0] >= 0 { // one pad cannot drive two people
		d[1] = -1
	}
	return d
}

// refreshPlayerDevices keeps playerDev up to date: pads can be plugged in or pulled out at any time.
func refreshPlayerDevices() {
	if twoPlayerMode {
		playerDev = autoDevices()
	}
}

func deviceName(d int) string {
	if d < 0 {
		return tr("Teclado")
	}
	return tr("Mando") + fmt.Sprintf(" %d", d+1)
}

func devPrefName(d int) string {
	if d == devAutoPref {
		return tr("Auto")
	}
	return deviceName(d)
}

// cycleDevPref moves a player's choice through Auto, Teclado, Mando 1, Mando 2.
func cycleDevPref(d, dir int) int {
	opts := []int{devAutoPref, -1, 0, 1}
	i := 0
	for k, o := range opts {
		if o == d {
			i = k
		}
	}
	return opts[(i+dir+len(opts))%len(opts)]
}

// togglePlayers is the 1 / 2 switch of the main menu.
func (g *Game) togglePlayers() {
	twoPlayerMode = !twoPlayerMode
	refreshPlayerDevices()
	saveBindings()
	g.snd.Play("spark")
}

// padConnectedFor says whether the pad a player plays with is plugged in.
func padConnectedFor(dev int) bool {
	return dev < 0 || dev < len(padList())
}

// ---- the help that appears at the start of a party with two players --------------------------------------

func keyShort(k ebiten.Key) string {
	if k == noKey {
		return "-"
	}
	return keyLabel(k)
}

// playerHelp is the line of controls of one player, for the help panel.
func playerHelp(p int, dev int) string {
	b := &binds
	if p == 1 {
		b = &binds2
	}
	if dev >= 0 {
		if !padConnectedFor(dev) {
			return tr("Mando desconectado") + " (" + deviceName(dev) + ")"
		}
		return strings.Join([]string{
			tr("Mando") + fmt.Sprintf(" %d", dev+1) + ": " + tr("palanca") + " " + tr("mover"),
			padLabel(b[actAttack].Pad) + " " + tr("golpear"),
			padLabel(b[actInteract].Pad) + " " + tr("usar"),
			padLabel(b[actDance].Pad) + " " + tr("bailar"),
			padLabel(b[actRun].Pad) + " " + tr("correr"),
		}, " · ")
	}
	move := strings.Join([]string{keyShort(b[actUp].Keys[0]), keyShort(b[actLeft].Keys[0]), keyShort(b[actDown].Keys[0]), keyShort(b[actRight].Keys[0])}, "/")
	if b[actUp].Keys[0] == ebiten.KeyArrowUp && b[actLeft].Keys[0] == ebiten.KeyArrowLeft && b[actDown].Keys[0] == ebiten.KeyArrowDown && b[actRight].Keys[0] == ebiten.KeyArrowRight {
		move = tr("Flechas")
	}
	return strings.Join([]string{
		move + " " + tr("mover"),
		keyShort(b[actAttack].Keys[0]) + " " + tr("golpear"),
		keyShort(b[actInteract].Keys[0]) + " " + tr("usar"),
		keyShort(b[actDance].Keys[0]) + " " + tr("bailar"),
		keyShort(b[actRun].Keys[0]) + " " + tr("correr"),
	}, " · ")
}

// controlsHelpTime is how long the help stays on screen at the start of a party.
const controlsHelpTime = 5.0

// drawControlsHelp: the controls of both players, in blue and red, at the start of a two-player party.
func (g *Game) drawControlsHelp(dst *ebiten.Image) {
	if !twoPlayerMode || g.mode != ModePlay || g.time > controlsHelpTime || !g.keyStripOn() { // only for the first parties (keystrip.go)
		return
	}
	a := 1.0
	if g.time > controlsHelpTime-1 {
		a = controlsHelpTime - g.time
	}
	devs := autoDevices()
	lines := []string{playerHelp(0, devs[0]), playerHelp(1, devs[1])}
	w := 0.0
	for _, s := range lines {
		w = math.Max(w, g.textW(s, 1))
	}
	w += 34
	x, y := math.Round(screenW/2-w/2), float64(screenH-64)
	fillRect(dst, x, y, w, 40, rgba(0x05070e, uint8(220*a)))
	for i, s := range lines {
		c := playerColor(i)
		c.A = uint8(255 * a)
		fillRect(dst, x+8, y+6+float64(i)*16, 8, 8, c)
		tc := rgb(0xe8e4f4)
		tc.A = uint8(255 * a)
		g.drawText(dst, s, x+24, y+4+float64(i)*16, tc, 1)
	}
}

// drawPlayersRow is the "JUGADORES  ◄ 1 ►" row of the main menu.
func (g *Game) drawPlayersRow(dst *ebiten.Image, label string, y float64, sel bool, col, hot color.RGBA) {
	c := col
	if sel {
		c = hot
	}
	g.drawText(dst, label, 110, y, c, 2.2)
	x := 110 + g.textW(label, 2.2) + 14
	val, note := "1", "tú solito"
	if twoPlayerMode {
		val, note = "2", "¡el doble de caos!"
	}
	arrow := rgb(0x8a86a0)
	if sel {
		arrow = rgb(0xffe060)
	}
	g.drawText(dst, "◄", x, y, arrow, 2.2)
	x += g.textW("◄", 2.2) + 8
	if twoPlayerMode {
		fillRect(dst, x, y+4, 8, 8, playerColor(0))
		fillRect(dst, x+10, y+4, 8, 8, playerColor(1))
		x += 24
	}
	g.drawText(dst, val, x, y, rgb(0xffe060), 2.2)
	x += g.textW(val, 2.2) + 8
	g.drawText(dst, "►", x, y, arrow, 2.2)
	if sel { // a funny line to the right of the row, level with the big text: never between two rows
		bedLeft := 1e9 // with two players the beds slide down clear of the row
		if !twoPlayerMode {
			bedLeft = menuBedsX(false)[0][0] - 14
		}
		lines, xs, ys := g.playersNoteLayout(note, x+g.textW("►", 2.2), y, bedLeft)
		for k, ln := range lines {
			g.drawText(dst, ln, xs[k], ys[k], rgb(0x8a86a0), 1)
		}
	}
}

// the slogan of the menu (draw.go), whose left end the note keeps 12 px away from
const menuSloganText = "Nadie te dejó dormir. Ahora nadie saldrá de la fiesta."

// playersNoteLayout: the lines of the funny note and where each goes. One line (playersNotePos) unless it would come within
// 12 px of the slogan of the menu (2 players with DEBUG and a save: the row is level with the slogan, 3 px away): then it is
// split in two short lines (at the space nearest the middle) that stack beside the big text of the row, 12 px apart.
func (g *Game) playersNoteLayout(note string, arrowEnd, y, bedLeft float64) (lines []string, xs, ys []float64) {
	w := g.textW(note, 1)
	nx, ny := playersNotePos(arrowEnd, y, w, bedLeft)
	sw := g.textW(menuSloganText, 1)
	sl, sr := menuModeAxis(twoPlayerMode)-sw/2, menuModeAxis(twoPlayerMode)+sw/2
	dx := math.Max(0, math.Max(sl-(nx+w+1), nx-sr))
	dy := math.Max(0, math.Max(menuSloganY+3-(ny+13), ny+3-(menuSloganY+13)))
	near := math.Hypot(dx, dy) < 12 && nx+w+4 <= bedLeft // (lifted over the bed in one player: it keeps its place, 5+ px from the slogan)
	rs := []rune(note)
	best := -1
	for i, r := range rs {
		if r == ' ' && (best < 0 || math.Abs(float64(i)-float64(len(rs))/2) < math.Abs(float64(best)-float64(len(rs))/2)) {
			best = i
		}
	}
	if !near || best < 0 {
		return []string{note}, []float64{nx}, []float64{ny}
	}
	a, b := string(rs[:best]), string(rs[best+1:])
	x := math.Floor(arrowEnd) + 12
	return []string{a, b}, []float64{x, x}, []float64{y + 1, y + 13}
}

// playersNotePos is where the funny line of the JUGADORES row goes, given the right end of the last arrow,
// the row's y, the width of the line and the x where the headboard of the bed starts: 12 px to the right of
// the arrow and 8 px below the row's y (small glyphs centred on the big ones). It is on the same line as the
// row, so it never touches the rows above or below (the gap between rows was too tight: 33 px with DEBUG and
// a save). If it would end over the bed (1 player, the row low because of DEBUG), it is lifted above the bed.
func playersNotePos(arrowEnd, y, w, bedLeft float64) (x, ny float64) {
	x, ny = math.Floor(arrowEnd)+12, y+8
	if x+w+4 > bedLeft {
		ny = math.Min(ny, menuBedTop-4-13) // its glyphs and shadow end 13 px below ny
	}
	return x, ny
}

// resolveKeyClashes drops, in memory only, the keys of player 1 that player 2 also has (an old settings.json
// could hold the same Shift for both). Player 2 keeps his. The only keys that may stay in both are the arrows
// as the SECOND key of a movement action of player 1: that is the old one-player alias, and in two players
// player 1 ignores whatever player 2 plays with (keyAllowed). Nothing is written to the file.
func resolveKeyClashes() {
	for a := 0; a < actPlayerCount; a++ {
		for s := 0; s < 2; s++ {
			k := binds[a].Keys[s]
			if k == noKey || (s == 1 && isArrowKey(k)) {
				continue
			}
			for b := 0; b < actPlayerCount; b++ {
				if binds2[b].Keys[0] == k || binds2[b].Keys[1] == k {
					binds[a].Keys[s] = noKey
				}
			}
		}
	}
}

// dropTakenDefaults2: an action of player 2 that the file does not hold (a file written when player 2 only
// had the movement, run, stab, interact and dance) gets its default keys, unless player 1 or another saved
// action of player 2 already uses that key: then that slot stays empty instead of taking the key from the
// player who chose it. Nothing is written to the file.
func dropTakenDefaults2(saved [actCount]bool) {
	taken := func(k ebiten.Key, slot int) bool {
		for a := 0; a < actPlayerCount; a++ {
			for s := 0; s < 2; s++ {
				if k1 := binds[a].Keys[s]; k1 == k && !(s == 1 && isArrowKey(k1)) {
					return true
				}
			}
			if slot == 0 && saved[a] && (binds2[a].Keys[0] == k || binds2[a].Keys[1] == k) { // the second key is an alias of his own (. confirms too)
				return true
			}
		}
		return false
	}
	for a := 0; a < actPlayerCount; a++ {
		if saved[a] {
			continue
		}
		for s := 0; s < 2; s++ {
			if k := binds2[a].Keys[s]; k != noKey && taken(k, s) {
				binds2[a].Keys[s] = noKey
			}
		}
	}
}

func isArrowKey(k ebiten.Key) bool {
	return k == ebiten.KeyArrowUp || k == ebiten.KeyArrowDown || k == ebiten.KeyArrowLeft || k == ebiten.KeyArrowRight
}
