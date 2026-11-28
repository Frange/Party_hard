package game

import (
	"fmt"
	"os"
)

// recDemo: debug for captures (progress frozen, nothing saved): PH_RECORD_DEMO=streak|score|murrey shows that pop-up one second
// into a party. Only with the progress frozen (every capture flag freezes it).
var recDemo = os.Getenv("PH_RECORD_DEMO")

func (g *Game) recDemoTick() {
	if recDemo == "" || !progressFrozen || g.mode != ModePlay || g.time < 1 {
		return
	}
	d := recDemo
	recDemo = ""
	switch d {
	case "streak":
		g.recPush(recToast{head: tr(recHeadStreak), sub: fmt.Sprintf(tr("%d bajas seguidas · antes: %d"), 12, 9)})
	case "score":
		g.recPush(recToast{head: tr(recHeadScore), sub: fmt.Sprintf(tr("%d puntos · antes: %d"), 15320, 12340)})
	case "murrey":
		g.recPush(recToast{head: tr(recHeadScore), sub: fmt.Sprintf(tr("%d puntos · antes: %d"), 15320, 12340), murrey: recMurreyLine(), life: recToastLife + 1.5})
	}
}
