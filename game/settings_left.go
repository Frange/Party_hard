package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE LEFT COLUMN OF SETTINGS (v1.9.207): under the logo, three boxes one under the other, 12 px apart, that end 12 px
// above the plant of the bedroom (the ATRÁS button is under the plant):
//
//	IDIOMA   the language (settings.go: drawSettingsLang), as before, 6 px shorter
//	SONIDO Y PANTALLA
//	         Música   ◄ 100 % ►      row setRowMusic   (audio_volume.go)
//	         Efectos  ◄ 100 % ►      row setRowSfx
//	         Pantalla completa ◄ NO ► row setRowFull   (fullscreen.go)
//	SANGRE   Mostrar sangre   ◄ SÍ ►  row setRowGore   the general switch (blood_switch.go)
//	         Sangre ambiental ◄ SÍ ►  row setRowBlood  (blood_ambient.go): with "Mostrar sangre: NO" it reads NO, greyed,
//	         and cannot be selected.
//
// ↑↓ walk them between the language and the tabs (settingsRowAt), ←→ change the value, the confirm button raises the
// volume a step (100 -> 0) or flips a switch, the mouse picks the row under it and a click on the left / right half of a
// volume lowers / raises it. Everything is saved at once (saveBindings).
// ---------------------------------------------------------------------------

const (
	setLeftX, setLeftW = setLangX, setLangW
	setLeftGap         = 12.0 // between two boxes
	setLeftPad         = 6.0  // paper above the title and under the last row
	setLeftTitleH      = 16.0 // the title line (the cell of the font)
	setLeftRowH        = 18.0
	setLeftLabelX      = setLeftX + 10
	setLeftValueR      = setLeftX + setLeftW - 10 // the values end here

	setSoundY = setLangY + setLangH + setLeftGap
	setSoundH = setLeftPad + setLeftTitleH + 3*setLeftRowH + setLeftPad
	setGoreY  = setSoundY + setSoundH + setLeftGap
	setGoreH  = setLeftPad + setLeftTitleH + 2*setLeftRowH + setLeftPad
	// setLeftBottom: the boxes never go under this (the plant of the bedroom starts at decPlant.y, bedroom_decor.go)
	setLeftBottom = 404.0 - setLeftGap // 12 px over the plant
)

const (
	setLeftSoundTitle = "SONIDO Y PANTALLA"
	setLeftGoreTitle  = "SANGRE"
)

var setLeftLabels = map[int]string{
	setRowMusic: "Música", setRowSfx: "Efectos", setRowFull: "Pantalla completa", setRowGore: "Mostrar sangre", setRowBlood: "Sangre ambiental",
}

func init() {
	for es, en := range map[string]string{
		setLeftSoundTitle: "SOUND AND SCREEN", setLeftGoreTitle: "BLOOD",
		"Música": "Music", "Efectos": "Effects", "Pantalla completa": "Full screen", "Mostrar sangre": "Show blood",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// setLeftRows: the rows of the two boxes, top to bottom.
var setLeftRows = [...]int{setRowMusic, setRowSfx, setRowFull, setRowGore, setRowBlood}

// isLeftRow: a row of the SONIDO / SANGRE boxes.
func isLeftRow(r int) bool {
	return r == setRowMusic || r == setRowSfx || r == setRowFull || r == setRowGore || r == setRowBlood
}

// setLeftRowRect: where a row of the left boxes is (the whole width of its box).
func setLeftRowRect(row int) (x, y, w, h float64) {
	x, w, h = setLeftX, setLeftW, setLeftRowH
	top := setLeftPad + setLeftTitleH
	switch row {
	case setRowMusic:
		y = setSoundY + top
	case setRowSfx:
		y = setSoundY + top + setLeftRowH
	case setRowFull:
		y = setSoundY + top + 2*setLeftRowH
	case setRowGore:
		y = setGoreY + top
	default:
		y = setGoreY + top + setLeftRowH
	}
	return
}

// setLeftRowAt: the row of the left boxes under the mouse, or -1.
func setLeftRowAt(mx, my float64) int {
	for _, r := range setLeftRows {
		if x, y, w, h := setLeftRowRect(r); mx >= x && mx < x+w && my >= y && my < y+h {
			return r
		}
	}
	return -1
}

// setLeftNav: the rows of the left boxes ↑↓ stop at (the ambient blood only when it can be changed).
func setLeftNav() []int {
	out := []int{setRowMusic, setRowSfx, setRowFull, setRowGore}
	if settingsBloodNav {
		out = append(out, setRowBlood)
	}
	return out
}

// setLeftValue: what a row shows on the right.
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
	case setRowFull:
		return yes(fullscreenPref)
	case setRowGore:
		return yes(bloodPref)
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
	case setRowFull:
		setFullscreen(!fullscreenPref) // saves by itself
		g.snd.Play("spark")
		return
	case setRowGore:
		bloodPrefSet(!bloodPref)
		g.snd.Play("spark")
	case setRowBlood:
		g.bloodToggle() // saves by itself; nothing with the blood off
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

// drawSettingsLeft: the SONIDO and SANGRE boxes.
func (g *Game) drawSettingsLeft(dst *ebiten.Image) {
	cx := setLeftX + setLeftW/2
	title := func(s string, y float64, sel bool) {
		c := rgb(0xffa030)
		if sel {
			c = rgb(0xff6a8a)
		}
		g.drawTextC(dst, s, cx, y+setLeftPad, c, 1)
	}
	row := func(r int, enabled bool) {
		x, y, w, h := setLeftRowRect(r)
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
	selSound := g.setSel == setRowMusic || g.setSel == setRowSfx || g.setSel == setRowFull
	setLeftBox(dst, setSoundY, setSoundH, selSound)
	title(setLeftSoundTitle, setSoundY, selSound)
	row(setRowMusic, true)
	row(setRowSfx, true)
	row(setRowFull, true)
	// SANGRE
	selGore := g.setSel == setRowGore || (g.setSel == setRowBlood && settingsBloodNav)
	setLeftBox(dst, setGoreY, setGoreH, selGore)
	title(setLeftGoreTitle, setGoreY, selGore)
	row(setRowGore, true)
	row(setRowBlood, bloodOn())
}
