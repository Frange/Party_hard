package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The CARD OF TOTALS after the end of EL INFIERNO (the last stage of hell_end.go, hesStats): once the comic finale of Murrey, the
// card of the skins and the code are over, a short card shows the totals of the career with what the game already keeps:
// guests eliminated (Stats["kills"], careerKills), time played (Stats["secs"], careerTick) and trophies (trophyCount), plus the
// parties won, and a line of Murrey that depends on the kills. ENTER / a click (or hellStatsLen seconds) goes to the menu.
// ---------------------------------------------------------------------------

const (
	hellStatsLen  = 14.0 // it leaves by itself after this
	statsRowPitch = 44.0
	statsRowY0    = 190.0
	statsLblX     = 250.0 // label column (left); the value ends at statsValX
	statsValX     = 710.0
)

// statsMurreyLine: Murrey's line for n guests eliminated.
func statsMurreyLine(n int) string {
	i := 0
	switch {
	case n >= 1500:
		i = 3
	case n >= 500:
		i = 2
	case n >= 100:
		i = 1
	}
	return tr(statsCardMurrey[i][0])
}

// statsCardRows: label (Spanish) and value of each row.
func (g *Game) statsCardRows() [][2]string {
	return [][2]string{
		{"Invitados eliminados", fmt.Sprint(careerKills(&g.progress))},
		{"Tiempo jugado", careerTime(g.progress.Stats[careerSecsKey])},
		{"Trofeos", careerOf(g.trophyCount(), trophyMainTotal())},
		{"Fiestas ganadas", fmt.Sprint(g.progress.Stats["wins"])},
	}
}

// hellStatsUpdate: the stage hesStats.
func (g *Game) hellStatsUpdate(e *hellEnd) {
	if e.t >= hellStatsLen || (e.t > hellFinaleGuard && (actConfirm.just() || ebitenClick())) {
		g.hellEndLeave(e)
	}
}

// drawHellStats: the card (a black screen, a title, four rows and the line of Murrey).
func (g *Game) drawHellStats(dst *ebiten.Image, t float64) {
	fillRect(dst, 0, 0, screenW, screenH, rgb(0x000000))
	a := uint8(255 * math.Min(1, t/0.8))
	g.drawTextC(dst, statsCardTitle, 480, 96, alphaCol(rgb(0xff6a4a), a), 2.4)
	fillRect(dst, statsLblX-6, 150, statsValX-statsLblX+12, 1, alphaCol(rgb(0x6a4ab0), a))
	for i, r := range g.statsCardRows() {
		y := statsRowY0 + float64(i)*statsRowPitch
		if i%2 == 0 {
			fillRect(dst, statsLblX-6, y-8, statsValX-statsLblX+12, statsRowPitch-6, alphaCol(rgb(0x120c24), a))
		}
		g.drawText(dst, r[0], statsLblX, y+4, alphaCol(rgb(0xb8b0d0), a), 1.6)
		v := tr(r[1])
		g.drawText(dst, v, math.Round(statsValX-g.textW(v, 1.6)), y+4, alphaCol(rgb(0xf0e060), a), 1.6)
	}
	line := tr("Murrey") + ": " + statsMurreyLine(careerKills(&g.progress))
	if t > 1.2 {
		b := uint8(255 * math.Min(1, (t-1.2)/0.8))
		g.drawTextC(dst, line, 480, 392, alphaCol(rgb(0xff9a40), b), 1.6)
	}
	g.drawTextC(dst, tr("ENTER: continuar"), 480, 480, alphaCol(rgb(0xb8b0d0), a), 1)
}
