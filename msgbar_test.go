package main

import (
	"fmt"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// barPlay: a party (1 or 2 players) for the message bar: fake clock of the news, the hint of the start closed, the
// players far from the bottom (put back afterwards).
func barPlay(t *testing.T, two bool) (*Game, *float64) {
	t.Helper()
	hintRestore(t)
	g := hudPlay(t, two)
	now := fakeSay(t)
	sayReset()
	prevMsgs, prevToasts, prevLh, prevSb, prevBar, prevTime := g.msgs, g.toasts, g.lh, g.sb, g.bar, g.time
	var prevPos []Vec
	for _, pl := range g.players() {
		prevPos = append(prevPos, pl.pos)
	}
	t.Cleanup(func() {
		g.msgs, g.toasts, g.lh, g.sb, g.bar, g.time = prevMsgs, prevToasts, prevLh, prevSb, prevBar, prevTime
		for i, pl := range g.players() {
			if i < len(prevPos) {
				pl.pos = prevPos[i]
			}
		}
		sayReset()
	})
	g.mode = ModePlay
	g.msgs, g.toasts, g.bar = nil, nil, msgBarState{}
	g.lh.closed = true
	g.sb.t = sbDur + 1
	g.time = 30 // past the key strips of the first seconds
	barPlayersAt(g, 120)
	return g, now
}

// barPlayersAway: the players far from the bar (screen height 120), put back at the end of the test.
func barPlayersAway(t *testing.T, g *Game) {
	t.Helper()
	pls := g.players()
	prev := make([]Vec, len(pls))
	for i, pl := range pls {
		prev[i] = pl.pos
	}
	t.Cleanup(func() {
		for i, pl := range pls {
			pl.pos = prev[i]
		}
	})
	barPlayersAt(g, 120)
}

// barPlayersAt puts the players at screen height sy (centre of the screen, side by side).
func barPlayersAt(g *Game, sy float64) {
	for i, pl := range g.players() {
		pl.pos = Vec{(screenW/2 - g.camI.X + float64(i)*30) / wk, (sy - g.camI.Y) / wk}
	}
}

// barStep: one update of the bar and of the clocks that wait for it (as updatePlay / Update do).
func barStep(g *Game, now *float64, dt float64) {
	*now += dt
	g.time += dt
	g.tickMsgBar(dt)
	g.updateLevelHint(dt)
	g.updateToasts(dt)
}

// barDraw draws the bar and returns what it wrote.
func barDraw(g *Game) *textRecorder {
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	textRec = &textRecorder{}
	defer func() { textRec = nil }()
	g.drawMsgBar(img)
	return textRec
}

// barCheckLayout: the margins of the bar as drawn (rec): inside the screen (16 px), clear of the minimap and of the key
// strips of the first seconds (12 px), at most two lines, every text 6 px inside, on whole pixels.
func barCheckLayout(t *testing.T, g *Game, rec *textRecorder, what string) {
	t.Helper()
	if !g.bar.drawn {
		t.Errorf("%s: the bar is not drawn", what)
		return
	}
	r := g.bar.rect
	x, y, w, h := r[0], r[1], r[2], r[3]
	if x < 16 || x+w > screenW-16 || y < screenH/2 || y+h > screenH-16 {
		t.Errorf("%s: the bar %v is not at the bottom with 16 px of margin", what, r)
	}
	mx, my, mw, mh := mmRect()
	if rectsHit(x-barGap, y-barGap, w+2*barGap, h+2*barGap, mx, my, mw, mh) {
		t.Errorf("%s: the bar %v is within %v px of the minimap", what, r, barGap)
	}
	if twoPlayerMode && g.time <= controlsHelpTime && rectsHit(x, y, w, h+barGap, 0, screenH-64, screenW, 40) {
		t.Errorf("%s: the bar %v is within 12 px of the controls of the two players", what, r)
	}
	if !twoPlayerMode && g.time < keyStripT && rectsHit(x, y, w, h+barGap, 0, screenH-26, screenW, 17) {
		t.Errorf("%s: the bar %v is within 12 px of the key strip", what, r)
	}
	if len(rec.panels) != 1 {
		t.Errorf("%s: %d boxes", what, len(rec.panels))
	}
	if len(rec.texts) == 0 || len(rec.texts) > barMaxLines {
		t.Errorf("%s: %d lines", what, len(rec.texts))
	}
	for _, tx := range rec.texts {
		if tx.x < x+6 || tx.x+tx.w > x+w-6 || tx.y < y+6 || tx.y+g.barTextH() > y+h-6+1 {
			t.Errorf("%s: %q (%v,%v %vx%v) not 6 px inside the bar %v", what, tx.s, tx.x, tx.y, tx.w, tx.h, r)
		}
		if tx.x != float64(int(tx.x)) || tx.y != float64(int(tx.y)) {
			t.Errorf("%s: %q at a fractional position", what, tx.s)
		}
	}
}

// ONE message at a time: three news at once show one by one in the bar, every one of them, never two together.
func TestMsgBarOneAtATime(t *testing.T) {
	for _, two := range []bool{false, true} {
		t.Run(fmt.Sprint("two=", two), func(t *testing.T) {
			g, now := barPlay(t, two)
			news := []string{"¡Alguien ha cogido un arma del suelo!", "Suenan las sirenas: viene la policía", "El invitado del sombrero ha caído al suelo muy borracho"}
			for _, s := range news {
				g.say(s)
			}
			seen := map[string]bool{}
			for i := 0; i < 60*20; i++ {
				barStep(g, now, 1.0/60)
				if len(g.msgs) > 1 {
					t.Fatalf("%d news on screen at once", len(g.msgs))
				}
				rec := barDraw(g)
				if len(rec.panels) > 1 {
					t.Fatalf("%d boxes drawn", len(rec.panels))
				}
				if len(g.msgs) == 1 {
					seen[g.msgs[0].text] = true
					if len(rec.texts) == 0 || rec.texts[0].y < screenH/2 {
						t.Fatalf("the news is not drawn at the bottom: %+v", rec.texts)
					}
				}
			}
			for _, s := range news {
				if !seen[s] {
					t.Errorf("%q never shown", s)
				}
			}
			if len(g.msgs)+len(sayState.queue) != 0 {
				t.Errorf("news left: %d shown, %d waiting", len(g.msgs), len(sayState.queue))
			}
		})
	}
}

// With many news waiting, the less important ones go: the queue keeps sayQueued and each one is shorter.
func TestMsgBarDropsWhenPilingUp(t *testing.T) {
	g, now := barPlay(t, false)
	for i := 0; i < 10; i++ {
		g.say(fmt.Sprintf("Suceso número %d de la fiesta", i))
	}
	if len(sayState.queue) > sayQueued {
		t.Fatalf("%d news waiting, at most %d", len(sayState.queue), sayQueued)
	}
	barStep(g, now, 1.0/60)
	if len(g.msgs) != 1 || g.msgs[0].t > barMsgBusy {
		t.Fatalf("with news waiting the shown one should last %v s at most: %+v", barMsgBusy, g.msgs)
	}
}

// The start of the party: the hint plate (goal of the party and objective of the level) has the bar first, even while
// the start marker blinks; the news said meanwhile wait for it (they do not go stale) and come afterwards; a card
// (RETO, objective met...) goes before a news line, and a news line already read is not shown again after a card.
func TestMsgBarObjectivesFirst(t *testing.T) {
	for _, two := range []bool{false, true} {
		t.Run(fmt.Sprint("two=", two), func(t *testing.T) {
			g, now := barPlay(t, two)
			g.loadLevel(campaignIdx("house"))
			g.mode = ModePlay
			g.objBegin()
			g.bar = msgBarState{}
			barPlayersAt(g, 120)
			if !g.levelHintPending() || g.sb.t > sbDur {
				t.Fatal("the hint should be pending while the start marker blinks")
			}
			g.say("Bienvenido a la fiesta. Que no quede nadie vivo.")
			if len(g.msgs) != 0 {
				t.Fatal("a news line took the bar before the objectives")
			}
			hint, after := 0, -1
			for i := 0; i < 60*30; i++ {
				g.sb.t += 1.0 / 60 // the start marker (startblink.go) runs on its own
				barStep(g, now, 1.0/60)
				switch g.bar.kind {
				case barHint:
					hint++
					if after >= 0 {
						t.Fatal("the hint came back after the news")
					}
				case barMsg:
					if after < 0 {
						after = i
					}
				}
			}
			if hint < int(60*(lhDur+lhObjExtra))-2 {
				t.Errorf("the objectives had the bar only %d frames", hint)
			}
			if after < 0 {
				t.Fatal("the news said at the start never came (dropped as stale while it waited)")
			}
			if len(g.lh.lines) < 4 {
				t.Error("no objective lines in the hint")
			}

			// a card goes before the news; the news already read (barMsgRead) is not shown again
			g.msgs, sayState.queue = nil, nil
			*now += sayCool
			g.say("Suenan las sirenas: viene la policía")
			for i := 0; i < 120; i++ {
				barStep(g, now, 1.0/60)
			}
			g.toasts = append(g.toasts, trophyToast{medal: medalGold, lvl: g.lvl})
			barStep(g, now, 1.0/60)
			if g.bar.kind != barToast {
				t.Fatalf("the card does not have the bar: kind %d", g.bar.kind)
			}
			rec := barDraw(g)
			if len(rec.texts) != 2 || len(rec.panels) != 1 {
				t.Fatalf("the card: %d lines in %d boxes", len(rec.texts), len(rec.panels))
			}
			if len(g.msgs) != 0 {
				t.Errorf("the news line already read should be gone, not wait under the card")
			}
		})
	}
}

// It never bothers the player: with a player under the bar (or right next to it) it is not drawn, its clock waits
// barHideHold seconds at most, and it comes back when he leaves (with some room, no blinking on the edge).
func TestMsgBarHidesUnderPlayer(t *testing.T) {
	for _, two := range []bool{false, true} {
		t.Run(fmt.Sprint("two=", two), func(t *testing.T) {
			g, now := barPlay(t, two)
			g.say("¡Alguien ha cogido un arma del suelo!")
			barStep(g, now, 1.0/60)
			barDraw(g)
			if !g.bar.drawn {
				t.Fatal("not drawn with the players far")
			}
			r := g.bar.rect
			pl := g.players()[len(g.players())-1] // the second player hides it too
			pl.pos = Vec{(r[0] + r[2]/2 - g.camI.X) / wk, (r[1] + r[3] - g.camI.Y) / wk}
			left := g.msgs[0].t
			for i := 0; i < 60; i++ {
				barStep(g, now, 1.0/60)
				if rec := barDraw(g); g.bar.drawn || len(rec.texts) > 0 {
					t.Fatal("drawn over the player")
				}
			}
			if !g.bar.hidden {
				t.Fatal("not marked hidden")
			}
			if g.msgs[0].t != left {
				t.Errorf("the clock of the hidden message ran: %v -> %v", left, g.msgs[0].t)
			}
			// right over the top edge of the bar (the head and his tag reach into it): hidden too
			pl.pos.Y = (r[1] - 2 - g.camI.Y) / wk
			barStep(g, now, 1.0/60)
			if barDraw(g); g.bar.drawn {
				t.Fatal("drawn under the head of the player")
			}
			// leaving a little (inside barHideOut): still hidden, no blinking on the edge
			pl.pos.Y = (r[1] - 16 - g.camI.Y) / wk // his feet 14 px over the bar: out of barHideIn, inside barHideOut
			barStep(g, now, 1.0/60)
			if !g.bar.hidden {
				t.Error("came back inside the hysteresis margin")
			}
			// gone: it comes back
			barPlayersAt(g, 120)
			barStep(g, now, 1.0/60)
			if barDraw(g); !g.bar.drawn {
				t.Fatal("did not come back when the player left")
			}
			// the clock waits barHideHold seconds at most
			pl = g.players()[0]
			pl.pos = Vec{(r[0] + r[2]/2 - g.camI.X) / wk, (r[1] + r[3] - g.camI.Y) / wk}
			g.msgs[0].t = 100
			for i := 0; i < 60*int(barHideHold+2); i++ {
				barStep(g, now, 1.0/60)
			}
			if g.msgs[0].t > 100-1.5 {
				t.Errorf("the clock of the message never ran again under the player: %v", g.msgs[0].t)
			}
		})
	}
}

// The bar keeps its margins with everything it can show, in Spanish and English, 1 and 2 players, with and without the
// key strips of the first seconds: every hint plate of the campaign, every card (objective met / failed, RETO, secret
// guest, trophy) and a long news line (two lines at most, cut with "...").
func TestMsgBarLayout(t *testing.T) {
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		for _, lang := range []string{"es", "en"} {
			t.Run(fmt.Sprintf("two=%v/%s", two, lang), func(t *testing.T) {
				g, _ := barPlay(t, two)
				gameLang, editorLang, uiLang = lang, lang, lang
				for _, tm := range []float64{1, 8, 30} {
					g.time = tm
					// a long news line
					g.msgs = []HudMsg{{"El invitado del sombrero ha caído al suelo muy borracho y alguien ha llamado a la policía otra vez porque la música estaba altísima y nadie quería irse a casa", 3}}
					g.bar = msgBarState{}
					barCheckLayout(t, g, barDraw(g), fmt.Sprintf("long news t=%v", tm))
					g.msgs = nil
					// cards
					cards := []trophyToast{{secretGuest: secretGuestPts, name: "Clara Croft"}}
					cards = append(cards, trophyToast{medal: medalGold}, trophyToast{medal: medalGold, objFail: true})
					for i := range retoBank {
						cards = append(cards, trophyToast{reto: i + 1, lvl: g.lvl}, trophyToast{reto: i + 1, retoDone: true, lvl: g.lvl})
					}
					for _, c := range cards {
						c.lvl = g.lvl
						g.toasts = []trophyToast{c}
						barCheckLayout(t, g, barDraw(g), fmt.Sprintf("card %+v t=%v", c, tm))
					}
					g.toasts = nil
				}
				// every hint plate of the campaign (both halves: goal + tip, objective + special line)
				checked := 0
				for i := range campaignLevels {
					if campaignRetired(i) {
						continue
					}
					g.loadLevel(i)
					g.mode = ModePlay
					g.objBegin()
					g.toasts, g.msgs = nil, nil
					barPlayersAt(g, 120)
					g.sb.t = sbDur + 1
					for _, ht := range []float64{0.5, lhDur/2 + 0.5} {
						g.lh.t, g.lh.closed, g.time = ht, false, ht+sbDur
						if !g.levelHintActive() {
							t.Fatalf("level %d: no hint", i)
						}
						barCheckLayout(t, g, barDraw(g), fmt.Sprintf("hint of %q at %v", g.lvl.Def.Title, ht))
						checked++
					}
				}
				if checked < 40 {
					t.Errorf("only %d hint plates checked", checked)
				}
			})
		}
	}
}
