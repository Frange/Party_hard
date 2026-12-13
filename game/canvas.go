package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE CANVAS (v1.9.214). The game is drawn on a canvas of 960x600 (16:10), which fills a MacBook screen completely:
//
//   - in a party: the band of the scoreboard (topband.go) is its top 60 px and the whole stage of 960x540 goes under
//     it, with its own coordinates (nothing of the scenery is lowered, covered or cut);
//   - everywhere else (menus, cinematics, the newspaper): the picture of 960x540 centred, black above and below.
//
// drawStage paints those 960x540 (its own image: the whole game draws in stage coordinates) and the band is painted
// on a second image of 960x60, both put together here. The mouse reaches the game in stage coordinates (stageCursor).
// ---------------------------------------------------------------------------

const (
	canvasW = screenW
	canvasH = 600
)

// partyScreen: the screen is a party (or a plate over it): the band is shown and the stage goes under it.
func (g *Game) partyScreen() bool {
	if g.lvl == nil || thumbMode {
		return false
	}
	switch g.mode {
	case ModePlay, ModeLose, ModeFinal:
		return true
	case ModeLevelDone:
		return g.stealth // the plate of STEALTH is over the party (the newspaper is a page of its own)
	}
	return false
}

// stageY: where the stage starts on the canvas.
func (g *Game) stageY() int {
	switch {
	case g.mode == ModeEditor:
		return 0
	case g.partyScreen():
		return canvasH - screenH
	}
	return (canvasH - screenH) / 2
}

// curStageY is the stageY of this frame (set by Update and Draw); stageCursor subtracts it.
var curStageY int

// stageCursor: the real mouse in the coordinates of the stage (in a party the band is at negative y).
func stageCursor() (int, int) {
	x, y := ebiten.CursorPosition()
	x, y = simCursor(x, y) // -sim169 (finalscreen.go)
	return x, y - curStageY
}

// bandLayer: the image of the band (960x60), made once.
func (g *Game) bandLayer() *ebiten.Image {
	if g.hudImg == nil {
		g.hudImg = ebiten.NewImage(screenW, int(bandH))
	}
	return g.hudImg
}

// Draw implements ebiten.Game. A picture of the size of the canvas gets the whole composition; any other one (the
// tests draw on 960x540) gets the stage.
func (g *Game) Draw(screen *ebiten.Image) {
	if b := screen.Bounds(); g.mode != ModeEditor && b.Dx() == canvasW && b.Dy() == canvasH {
		g.drawCanvas(screen)
	} else {
		g.drawStage(screen)
		if g.mode != ModeEditor && g.shot != "" && g.tick == g.shotTick {
			g.saveShot(screen)
		}
		return
	}
	if g.shot != "" && g.tick == g.shotTick {
		if thumbMode {
			g.saveShot(g.stagePic)
		}
		if w, h := shotScreen(); w > 0 {
			final := ebiten.NewImage(w, h)
			g.composeFinal(final, screen, shotGeom(canvasW, canvasH, w, h))
			g.saveShot(final)
		}
		g.hiFlushCanvas(screen)
		g.saveShot(screen)
	}
}

// drawCanvas: the stage in its place and, in a party, the band over it.
func (g *Game) drawCanvas(canvas *ebiten.Image) {
	if g.stagePic == nil {
		g.stagePic = ebiten.NewImage(screenW, screenH)
	}
	curStageY = g.stageY()
	if w, h := shotScreen(); w > 0 && g.shot != "" {
		g.edge.setSizes(shotGeom(canvasW, canvasH, w, h).barSizes(canvasW, canvasH))
	}
	g.bandLayer().Clear()
	g.hiRecs = g.hiRecs[:0]
	g.hiOn = hiEnabled && !(g.taunt.active || g.pause.open || g.helpOv || g.trophyOv || g.skip.active) // a window dims the band: its text stays on the canvas
	g.drawStage(g.stagePic)
	g.hiOn, g.hiBub = false, false
	canvas.Fill(color.Black)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, float64(curStageY))
	canvas.DrawImage(g.stagePic, op)
	if !g.partyScreen() {
		return
	}
	canvas.DrawImage(g.hudImg, nil)
	switch { // a window over the party dims its band too
	case g.taunt.active:
		fillRect(canvas, 0, 0, canvasW, bandH, rgb(0x000000))
	case g.pause.open || g.helpOv || g.trophyOv || g.skip.active:
		fillRect(canvas, 0, 0, canvasW, bandH, rgba(0x000000, 150))
	}
}
