package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE LEFT COLUMN OF SETTINGS (v1.9.207): under the logo, three boxes one under the other, 16 px apart, that end 16 px
// above the plant of the bedroom (the ATRÁS button is under the plant):
//
//	IDIOMA   the language (settings.go: drawSettingsLang), as before, 6 px shorter
//	SONIDO   Música   ◄ 100 % ►      row setRowMusic   (audio_volume.go)
//	         Efectos  ◄ 100 % ►      row setRowSfx
//	SANGRE   Mostrar sangre   ◄ SÍ ►  row setRowGore   the general switch (blood_switch.go)
//	         Sangre ambiental ◄ SÍ ►  row setRowBlood  (blood_ambient.go): while it is locked, a padlock and the hint in
//	         two lines; with "Mostrar sangre: NO" it reads NO, greyed, and cannot be selected.
//
// ↑↓ walk them between the language and the tabs (settingsRowAt), ←→ change the value, the confirm button raises the
// volume a step (100 -> 0) or flips a switch, the mouse picks the row under it and a click on the left / right half of a
// volume lowers / raises it. Everything is saved at once (saveBindings).
// ---------------------------------------------------------------------------

const (
	setLeftX, setLeftW = setLangX, setLangW
	setLeftGap         = 16.0 // between two boxes
	setLeftPad         = 6.0  // paper above the title and under the last row
	setLeftTitleH      = 16.0 // the title line (the cell of the font)
	setLeftRowH        = 18.0
	setLeftHintH       = 16.0 // a line of the padlock hint
	setLeftLabelX      = setLeftX + 10
	setLeftValueR      = setLeftX + setLeftW - 10 // the values end here
	setLeftHintX       = setLeftX + 24            // the hint lines are centred between this and the right padding

	setSoundY = setLangY + setLangH + setLeftGap
	setSoundH = setLeftPad + setLeftTitleH + 2*setLeftRowH + setLeftPad
	setGoreY  = setSoundY + setSoundH + setLeftGap
	// setLeftBottom: the boxes never go under this (the plant of the bedroom starts at decPlant.y, bedroom_decor.go)
	setLeftBottom = 404.0 - setLeftGap
)

const (
	setLeftSoundTitle = "SONIDO"
	setLeftGoreTitle  = "SANGRE"
	setLeftLockHint   = "Ambiental: se desbloquea ganando TODOS CONTRA TI"
)

var setLeftLabels = map[int]string{
	setRowMusic: "Música", setRowSfx: "Efectos", setRowGore: "Mostrar sangre", setRowBlood: "Sangre ambiental",
}

func init() {
	for es, en := range map[string]string{
		setLeftSoundTitle: "SOUND", setLeftGoreTitle: "BLOOD",
		"Música": "Music", "Efectos": "Effects", "Mostrar sangre": "Show blood",
		setLeftLockHint: "Ambient: unlocks by winning ALL AGAINST YOU",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// setLeftRows: the rows of the two boxes, top to bottom.
var setLeftRows = [...]int{setRowMusic, setRowSfx, setRowGore, setRowBlood}

// isLeftRow: a row of the SONIDO / SANGRE boxes.
func isLeftRow(r int) bool {
	return r == setRowMusic || r == setRowSfx || r == setRowGore || r == setRowBlood
}

// setLeftAmbLocked: the ambient blood row shows the padlock and its hint (two lines) instead of a value.
func (g *Game) setLeftAmbLocked() bool { return !g.bloodUnlocked() }

// setGoreH: the height of the SANGRE box (taller while the ambient blood is locked: the hint takes two lines).
func setGoreH(locked bool) float64 {
	h := setLeftPad + setLeftTitleH + 2*setLeftRowH + setLeftPad
	if locked {
		h += 2*setLeftHintH - setLeftRowH
	}
	return h
}

// setLeftRowRect: where a row of the left boxes is (the whole width of its box).
func setLeftRowRect(row int, locked bool) (x, y, w, h float64) {
	x, w, h = setLeftX, setLeftW, setLeftRowH
	top := setLeftPad + setLeftTitleH
	switch row {
	case setRowMusic:
		y = setSoundY + top
	case setRowSfx:
		y = setSoundY + top + setLeftRowH
	case setRowGore:
		y = setGoreY + top
	default:
		y = setGoreY + top + setLeftRowH
		if locked {
			h = 2 * setLeftHintH
		}
	}
	return
}

// setLeftRowAt: the row of the left boxes under the mouse, or -1.
func setLeftRowAt(mx, my float64, locked bool) int {
	for _, r := range setLeftRows {
		if x, y, w, h := setLeftRowRect(r, locked); mx >= x && mx < x+w && my >= y && my < y+h {
			return r
		}
	}
	return -1
}

// setLeftNav: the rows of the left boxes ↑↓ stop at (the ambient blood only when it can be changed).
func setLeftNav() []int {
	out := []int{setRowMusic, setRowSfx, setRowGore}
	if settingsBloodNav {
		out = append(out, setRowBlood)
	}
	return out
}

// setLeftValue: what a row shows on the right ("" for the locked ambient blood).
func (g *Game) setLeftValue(row int) string {
	yes := func(b bool) string {
		if b {
			return "◄ SÍ ►"
		}
		return "◄ NO ►"
	}
	switch row {
	case setRowMusic:
		return "◄ " + volText(musicVolPct) + " ►"
	case setRowSfx:
		return "◄ " + volText(sfxVolPct) + " ►"
	case setRowGore:
		return yes(bloodPref)
	}
	if g.setLeftAmbLocked() {
		return ""
	}
	return yes(ambientBloodPref && bloodOn()) // SANGRE: NO forces it off
}

// setLeftChange: ←→ (dir -1 / +1) or the confirm button / a click on the label (dir 0) on a row of the left boxes.
func (g *Game) setLeftChange(row, dir int) {
	switch row {
	case setRowMusic:
		if dir == 0 {
			musicVolPct = volCycled(musicVolPct)
		} else {
			musicVolPct = volStepped(musicVolPct, dir)
		}
		g.snd.SetReact(g.musicReact) // heard at once on the song that is playing
	case setRowSfx:
		if dir == 0 {
			sfxVolPct = volCycled(sfxVolPct)
		} else {
			sfxVolPct = volStepped(sfxVolPct, dir)
		}
		g.snd.Play("spark") // the new level, heard
	case setRowGore:
		bloodPrefSet(!bloodPref)
		g.snd.Play("spark")
	case setRowBlood:
		g.bloodToggle() // saves by itself; nothing while locked or with the blood off
		return
	default:
		return
	}
	saveBindings()
}

// setLeftClick: a click at mx on a row: on a volume, the left half of its value lowers it and the right half raises it.
func (g *Game) setLeftClick(row int, mx float64) {
	dir := 0
	if row == setRowMusic || row == setRowSfx {
		vw := g.textW(g.setLeftValue(row), 1)
		if left := setLeftValueR - vw; mx >= left-4 {
			dir = 1
			if mx < left+vw/2 {
				dir = -1
			}
		}
	}
	g.setLeftChange(row, dir)
}

// setLeftBox: the frame of a box of the left column (the same look as the language box).
func setLeftBox(dst *ebiten.Image, y, h float64, sel bool) {
	edge := rgba(0x6a4ab0, 200)
	fillRect(dst, setLeftX, y, setLeftW, h, rgba(0x05070e, 225))
	if sel {
		edge = rgb(0xff6a8a)
	}
	fillRect(dst, setLeftX, y, setLeftW, 1, edge)
	fillRect(dst, setLeftX, y+h-1, setLeftW, 1, edge)
	fillRect(dst, setLeftX, y, 1, h, edge)
	fillRect(dst, setLeftX+setLeftW-1, y, 1, h, edge)
}

// setLeftHintLines: the lines of the padlock hint (already translated) and the y of the first one.
func (g *Game) setLeftHintLines() (lines []string, y float64) {
	_, y, _, _ = setLeftRowRect(setRowBlood, true)
	return g.bloodWrap(setLeftLockHint, setLeftX+setLeftW-setLeftPad-2-setLeftHintX), y
}

// drawSettingsLeft: the SONIDO and SANGRE boxes.
func (g *Game) drawSettingsLeft(dst *ebiten.Image) {
	locked := g.setLeftAmbLocked()
	cx := setLeftX + setLeftW/2
	title := func(s string, y float64, sel bool) {
		c := rgb(0xffa030)
		if sel {
			c = rgb(0xff6a8a)
		}
		g.drawTextC(dst, s, cx, y+setLeftPad, c, 1)
	}
	row := func(r int, enabled bool) {
		x, y, w, h := setLeftRowRect(r, locked)
		sel := g.setSel == r && enabled
		lc, vc := rgb(0x3fb59a), rgb(0xffe060)
		if sel {
			lc = rgb(0xff6a8a)
			fillRect(dst, x+3, y, w-6, h-1, rgba(0x6a4ab0, 80))
		}
		if !enabled {
			lc, vc = rgb(0x6a7a78), rgb(0x8a86a0)
		}
		g.drawText(dst, setLeftLabels[r], setLeftLabelX, y+1, lc, 1)
		v := g.setLeftValue(r)
		g.drawText(dst, v, math.Round(setLeftValueR-g.textW(v, 1)), y+1, vc, 1)
	}
	// SONIDO
	selSound := g.setSel == setRowMusic || g.setSel == setRowSfx
	setLeftBox(dst, setSoundY, setSoundH, selSound)
	title(setLeftSoundTitle, setSoundY, selSound)
	row(setRowMusic, true)
	row(setRowSfx, true)
	// SANGRE
	selGore := g.setSel == setRowGore || (g.setSel == setRowBlood && settingsBloodNav)
	setLeftBox(dst, setGoreY, setGoreH(locked), selGore)
	title(setLeftGoreTitle, setGoreY, selGore)
	row(setRowGore, true)
	if !locked {
		row(setRowBlood, bloodOn())
		return
	}
	// the ambient blood, locked: a padlock (pixel art, 9 x 12) and the hint in two lines, greyed
	lines, y := g.setLeftHintLines()
	lx, ly := setLeftLabelX, math.Round(y+(float64(len(lines))*setLeftHintH-12)/2)
	lc := rgb(0xb0a070)
	fillRect(dst, lx+2, ly, 5, 1, lc)
	fillRect(dst, lx+1, ly+1, 1, 4, lc)
	fillRect(dst, lx+7, ly+1, 1, 4, lc)
	fillRect(dst, lx, ly+5, 9, 7, lc)
	fillRect(dst, lx+4, ly+7, 1, 3, rgb(0x2a2030))
	hcx := math.Round((setLeftHintX + setLeftX + setLeftW - setLeftPad - 2) / 2)
	for i, l := range lines {
		g.drawTextC(dst, l, hcx, y+float64(i)*setLeftHintH, rgb(0x8a86a0), 1)
	}
}
