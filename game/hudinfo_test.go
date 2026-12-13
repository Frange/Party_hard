package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// hudInfoPlay: a party with a RETO (rkCount "En cadena") and the objective of the level armed, the pointer and the
// buttons of the box fed by the test (put back afterwards).
func hudInfoPlay(t *testing.T, two bool) (*Game, *[2]int, *bool, *bool) {
	t.Helper()
	g := hudPlay(t, two)
	pCur, pClick, pKey := hudInfoCursorFn, hudInfoClickFn, hudInfoKeyFn
	prevRt, prevObj, prevToasts, prevStars := g.rt, g.obj, g.toasts, g.stars
	t.Cleanup(func() {
		hudInfoCursorFn, hudInfoClickFn, hudInfoKeyFn = pCur, pClick, pKey
		g.rt, g.obj, g.toasts, g.stars = prevRt, prevObj, prevToasts, prevStars
		g.hud.info = hudInfoNone
	})
	cur := &[2]int{-100, -100}
	click, key := new(bool), new(bool)
	hudInfoCursorFn = func() (int, int) { return cur[0], cur[1] }
	hudInfoClickFn = func() bool { return *click }
	hudInfoKeyFn = func(k ebiten.Key) bool { return *key && k == hudInfoKey }
	i, _ := retoByID("cadena")
	g.rt = &retoRun{idx: i}
	o := objectiveFor(g.lvl.Def.Icon)
	if o == nil {
		t.Fatalf("level %q has no objective", g.lvl.Def.Icon)
	}
	g.obj = &objRun{o: o, n: map[string]int{}}
	g.toasts = nil
	g.stars = 0
	g.hud.info, g.hud.hide = hudInfoNone, 0
	return g, cur, click, key
}

func chipBoxOf(t *testing.T, g *Game, kind int) hudChipBox {
	t.Helper()
	for _, b := range g.hudChipBoxes() {
		if b.c.info == kind {
			return b
		}
	}
	t.Fatalf("no chip of kind %d in %v", kind, g.hudChips())
	return hudChipBox{}
}

// The hit box of each chip is where it is drawn, inside the HUD panel, and the two never share a pixel; with the
// chips on the TIME row and on their own rows; not clickable while the panel is hidden.
func TestHUDChipHitbox(t *testing.T) {
	oldCornerHUD(t)
	for _, crowded := range []bool{false, true} {
		t.Run(fmt.Sprintf("ownRow=%v", crowded), func(t *testing.T) {
			g, _, _, _ := hudInfoPlay(t, false)
			if crowded { // RETO DE HOY + chain: the chips go to their own rows
				g.challenge = true
				g.run.chainN[0], g.run.chainLast[0] = 12, g.time
				if !g.hudChipRow() {
					t.Fatal("the chips should need their own row")
				}
			}
			r, o := chipBoxOf(t, g, hudInfoReto), chipBoxOf(t, g, hudInfoObj)
			ph := hudPanelH(len(g.hudChipLines()) + len(g.hudForceLines(g.hudCounts().forces)))
			for _, b := range []hudChipBox{r, o} {
				if b.x-hudChipHitPX < hudX || b.x+b.w+hudChipHitPX > hudX+hudW || b.y-1 < hudY || b.y-1+hudChipHitH > hudY+ph {
					t.Errorf("hit box of %q out of the panel: %+v", b.c.s, b)
				}
				cx, cy := b.x+b.w/2, b.y+4
				if got := g.hudChipAt(cx, cy); got != b.c.info {
					t.Errorf("centre of %q gives %d, want %d", b.c.s, got, b.c.info)
				}
				if got := g.hudChipAt(b.x-hudChipHitPX-1, cy); got == b.c.info {
					t.Errorf("left of %q still hits", b.c.s)
				}
			}
			if rectsHit(r.x-hudChipHitPX, r.y-1, r.w+2*hudChipHitPX, hudChipHitH, o.x-hudChipHitPX, o.y-1, o.w+2*hudChipHitPX, hudChipHitH) {
				t.Errorf("the RETO and OBJ hit boxes overlap: %+v %+v", r, o)
			}
			if got := g.hudChipAt(600, 300); got != hudInfoNone {
				t.Errorf("the middle of the screen hits chip %d", got)
			}
			g.hud.hide = 1 // a player under the panel: it is hidden, nothing to click
			if got := g.hudChipAt(r.x+r.w/2, r.y+4); got != hudInfoNone {
				t.Errorf("hidden panel still clickable: %d", got)
			}
		})
	}
}

// Click on a chip opens its box, the same chip again closes it, a click elsewhere closes it, a click on the other chip
// switches; Q walks RETO -> OBJ -> closed; the party keeps running (no pause) and the box closes when its chip goes.
func TestHUDInfoOpenClose(t *testing.T) {
	g, cur, click, key := hudInfoPlay(t, false)
	r, o := chipBoxOf(t, g, hudInfoReto), chipBoxOf(t, g, hudInfoObj)
	press := func(x, y float64) {
		cur[0], cur[1] = int(x), int(y)
		*click = true
		g.updateHUD(1.0 / 60)
		*click = false
		g.updateHUD(1.0 / 60) // a frame without a click changes nothing
	}
	press(r.x+2, r.y+4)
	if g.hud.info != hudInfoReto {
		t.Fatalf("click on RETO: info=%d", g.hud.info)
	}
	if !g.hudInfoShown() || g.pause.open || g.mode != ModePlay {
		t.Fatalf("box not shown or the party paused: shown=%v pause=%v mode=%v", g.hudInfoShown(), g.pause.open, g.mode)
	}
	press(r.x+2, r.y+4)
	if g.hud.info != hudInfoNone {
		t.Fatalf("second click on RETO should close: %d", g.hud.info)
	}
	press(o.x+o.w-1, o.y+4)
	if g.hud.info != hudInfoObj {
		t.Fatalf("click on OBJ: info=%d", g.hud.info)
	}
	press(r.x+2, r.y+4)
	if g.hud.info != hudInfoReto {
		t.Fatalf("click on RETO with OBJ open should switch: %d", g.hud.info)
	}
	press(500, 400) // outside
	if g.hud.info != hudInfoNone {
		t.Fatalf("click outside should close: %d", g.hud.info)
	}
	// a click inside the open box is a click outside the chips: it closes it too
	press(o.x+2, o.y+4)
	lx, ly, lw, lh := g.hudInfoRect(g.hudInfoLines(hudInfoObj))
	press(lx+lw/2, ly+lh/2)
	if g.hud.info != hudInfoNone {
		t.Fatalf("click on the box should close it: %d", g.hud.info)
	}
	// the key
	for i, want := range []int{hudInfoReto, hudInfoObj, hudInfoNone, hudInfoReto} {
		*key = true
		g.updateHUD(1.0 / 60)
		*key = false
		if g.hud.info != want {
			t.Fatalf("Q press %d: info=%d want %d", i+1, g.hud.info, want)
		}
	}
	// the chip goes away (the RETO is gone): the box goes with it
	g.rt = nil
	g.updateHUD(1.0 / 60)
	if g.hud.info != hudInfoNone {
		t.Fatalf("RETO gone, box still open: %d", g.hud.info)
	}
	// Q skips a chip that is not there
	*key = true
	g.updateHUD(1.0 / 60)
	*key = false
	if g.hud.info != hudInfoObj {
		t.Fatalf("Q without RETO should open the OBJ box: %d", g.hud.info)
	}
	// stealth hides the chips: the box closes
	prevStealth := g.stealth
	t.Cleanup(func() { g.stealth = prevStealth })
	g.stealth = true
	g.updateHUD(1.0 / 60)
	if g.hud.info != hudInfoNone || g.hudInfoShown() {
		t.Fatalf("stealth: the box should close")
	}
	g.stealth = prevStealth
	// a key the player bound in the settings is not stolen
	prev := binds
	t.Cleanup(func() { binds = prev })
	binds[actDance].Keys[1] = hudInfoKey
	*key = true
	g.updateHUD(1.0 / 60)
	*key = false
	if g.hud.info != hudInfoNone {
		t.Fatalf("Q bound to an action must not open the box: %d", g.hud.info)
	}
}

// The box: every RETO and every objective, ES/EN, 1 and 2 players, with and without the police stars: inside the
// screen (>= 16 px), 12 px from the HUD panel and the stars, every text inside the box with its padding, no text over
// another, and the English box without Spanish.
func TestHUDInfoBoxLayout(t *testing.T) {
	oldCornerHUD(t)
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		for _, lang := range []string{"es", "en"} {
			for _, stars := range []int{0, 5} {
				t.Run(fmt.Sprintf("two=%v/%s/stars=%d", two, lang, stars), func(t *testing.T) {
					g, _, _, _ := hudInfoPlay(t, two)
					gameLang, editorLang, uiLang = lang, lang, lang
					g.stars = stars
					check := func(what string) {
						t.Helper()
						lines := g.hudInfoLines(g.hud.info)
						x, y, w, h := g.hudInfoRect(lines)
						if x < 16 || y < 16 || x+w > screenW-16 || y+h > screenH-16 {
							t.Errorf("%s: box out of the margins %v,%v %vx%v", what, x, y, w, h)
						}
						ph := hudPanelH(len(g.hudChipLines()) + len(g.hudForceLines(g.hudCounts().forces)))
						if rectsHit(x-12, y-12, w+24, h+24, hudX, hudY, hudW, ph) {
							t.Errorf("%s: box within 12 px of the HUD panel", what)
						}
						if sx, sy, sw, sh, ok := g.starsRect(); ok && rectsHit(x-12, y-12, w+24, h+24, sx, sy, sw, sh) {
							t.Errorf("%s: box within 12 px of the police stars", what)
						}
						textRec = &textRecorder{}
						img := ebiten.NewImage(screenW, screenH)
						g.drawHUDInfo(img)
						img.Deallocate()
						rec := textRec
						textRec = nil
						if len(rec.texts) != len(lines) {
							t.Fatalf("%s: drew %d texts, want %d", what, len(rec.texts), len(lines))
						}
						for i, tx := range rec.texts {
							if tx.x < x+6 || tx.y < y+6 || tx.x+tx.w > x+w-6 || tx.y+tx.h > y+h-6 {
								t.Errorf("%s: %q not inside the box with 6 px", what, tx.s)
							}
							if tx.scale != 1 || tx.x != float64(int(tx.x)) || tx.y != float64(int(tx.y)) {
								t.Errorf("%s: %q not at whole pixels / scale 1", what, tx.s)
							}
							for _, u := range rec.texts[i+1:] {
								if rectsHit(tx.x, tx.y, tx.w, tx.h, u.x, u.y, u.w, u.h) {
									t.Errorf("%s: %q over %q", what, tx.s, u.s)
								}
							}
							if lang == "en" && strings.ContainsAny(strings.ReplaceAll(tx.s, "Café", "Cafe"), "áéíóúñ¿¡Ñ") { // "café" is English too
								t.Errorf("%s: Spanish in English: %q", what, tx.s)
							}
						}
					}
					for i, d := range retoBank {
						g.rt = &retoRun{idx: i}
						for _, st := range []int{rsActive, rsSafe, rsFailed} {
							g.rt.state = st
							g.hud.info = hudInfoReto
							check(fmt.Sprintf("reto %s state %d", d.id, st))
						}
					}
					for i := range levelObjectives {
						o := &levelObjectives[i]
						g.obj = &objRun{o: o, n: map[string]int{}}
						for _, st := range []int{rsActive, rsSafe, rsFailed} {
							g.obj.state = st
							g.hud.info = hudInfoObj
							check(fmt.Sprintf("obj %s state %d", o.id, st))
						}
					}
				})
			}
		}
	}
}

// v1.7.0: the messages of the party are in the bar at the bottom (msgbar.go): the open box keeps >= 12 px from it
// (news or card), and it is shown even while a card is on (it used to give way to the toast at the top).
func TestHUDInfoClearOfMessageBar(t *testing.T) {
	oldCornerHUD(t)
	g, _, _, _ := hudInfoPlay(t, false)
	prevMsgs, prevTitle, prevLh := g.msgs, g.titleT, g.lh
	t.Cleanup(func() { g.msgs, g.titleT, g.lh = prevMsgs, prevTitle, prevLh })
	barPlayersAway(t, g)
	g.titleT = 0
	g.lh.closed = true
	g.msgs = []HudMsg{{"Suenan las sirenas: viene la policía", 3}}
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	for _, card := range []bool{false, true} {
		g.toasts = nil
		if card {
			g.toasts = []trophyToast{{reto: g.rt.idx + 1, lvl: g.lvl}}
		}
		for _, kind := range []int{hudInfoReto, hudInfoObj} {
			g.hud.info = kind
			if !g.hudInfoShown() {
				t.Fatalf("card=%v kind %d: the box gives way to the messages", card, kind)
			}
			g.drawMsgBar(img)
			if !g.bar.drawn {
				t.Fatalf("card=%v: the bar is not drawn", card)
			}
			x, y, w, h := g.hudInfoRect(g.hudInfoLines(kind))
			r := g.bar.rect
			if rectsHit(x-12, y-12, w+24, h+24, r[0], r[1], r[2], r[3]) {
				t.Errorf("card=%v kind %d: the bar %v within 12 px of the box", card, kind, r)
			}
		}
	}
	g.hud.info = hudInfoNone
}
