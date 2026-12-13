package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// hudSizeRestore puts the size and its input hooks back after the test.
func hudSizeRestore(t *testing.T) {
	t.Helper()
	b2, two, dv := binds2, twoPlayerMode, devPref
	t.Cleanup(func() { binds2, twoPlayerMode, devPref = b2, two, dv })
	s, kf, pf, so := hudSmall, hudSizeKeyFn, hudSizePadFn, settingsFileOverride
	t.Cleanup(func() { hudSmall, hudSizeKeyFn, hudSizePadFn, settingsFileOverride = s, kf, pf, so })
}

func TestHUDSizeToggleAndSaved(t *testing.T) {
	oldCornerHUD(t)
	hudSizeRestore(t)
	g := hudPlay(t, true)
	settingsFileOverride = filepath.Join(t.TempDir(), "settings.json")
	read := func() (bool, bool) {
		var m map[string]json.RawMessage
		data, err := os.ReadFile(settingsFileOverride)
		if err != nil || json.Unmarshal(data, &m) != nil {
			return false, false
		}
		var b bool
		raw, ok := m["hud_small"]
		return b, ok && json.Unmarshal(raw, &b) == nil && b
	}
	hudSmall = false
	for _, src := range []string{"tab", "pad"} {
		hudSizeKeyFn = func(k ebiten.Key) bool { return src == "tab" && k == ebiten.KeyTab }
		hudSizePadFn = func() bool { return src == "pad" }
		g.updateHUDSize()
	}
	if hudSmall {
		t.Error("TAB and then the pad button did not bring the panel back to big")
	}
	hudSizeKeyFn = func(k ebiten.Key) bool { return k == ebiten.KeyTab }
	g.updateHUDSize()
	if _, saved := read(); !hudSmall || !saved {
		t.Errorf("small=%v, saved as small=%v", hudSmall, saved)
	}
	// loaded back; a file without the key means big
	hudSmall = false
	loadPlayerSettings()
	if !hudSmall {
		t.Error("hud_small was not loaded")
	}
	if err := os.WriteFile(settingsFileOverride, []byte(`{"controls_rev":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	loadPlayerSettings()
	if hudSmall {
		t.Error("an old settings.json must give the big panel")
	}
}

// The small panel: clearly smaller than the big one, every text inside it, whole scale 1, none over another.
func TestHUDSmallLayout(t *testing.T) {
	oldCornerHUD(t)
	hudSizeRestore(t)
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		for _, lang := range []string{"es", "en"} {
			t.Run(fmt.Sprintf("two=%v/%s", two, lang), func(t *testing.T) {
				g := hudPlay(t, two)
				gameLang, editorLang = lang, lang
				hudSmall = true
				g.challenge = true
				g.time = 6249
				g.points, g.hud.pts = 9999999, 9999999
				g.total = 95
				g.p.item = "poison"
				g.p.suitT = 30
				for _, k := range []int{unitPolice, unitFBI, unitMilitary, unitSWAT, unitRangers} {
					g.cops = append(g.cops, &Cop{kind: k, state: cChase})
				}
				rec := hudRecord(g)
				ph := g.hud.bottom - 3 - hudY
				for i, a := range rec.texts {
					if a.scale != 1 {
						t.Errorf("%q at scale %v", a.s, a.scale)
					}
					if a.x < hudX+4 || a.x+a.w > hudX+hudSmallW-4 || a.y+3 < hudY+4 || a.y+13 > hudY+ph-4 {
						t.Errorf("%q [%.0f,%.0f %.0fx%.0f] leaves the panel %.0fx%.0f", a.s, a.x, a.y, a.w, a.h, hudSmallW, ph)
					}
					for _, b := range rec.texts[i+1:] {
						if rectsHit(a.x, a.y+3, a.w, 10, b.x, b.y+3, b.w, 10) {
							t.Errorf("%q over %q", a.s, b.s)
						}
					}
				}
				for _, c := range g.hudChipBoxes() {
					if c.x < hudX || c.x+c.w > hudX+hudSmallW || c.y+c.h > hudY+ph {
						t.Errorf("chip %q leaves the small panel", c.c.s)
					}
				}
				g.cops, g.challenge, g.p.item, g.p.suitT = nil, false, "", 0
				hudRecord(g)
				small := (g.hud.bottom - 3 - hudY) * hudSmallW
				hudSmall = false
				hudRecord(g)
				if big := (g.hud.bottom - 3 - hudY) * hudW; small > 0.6*big {
					t.Errorf("small %v is not clearly smaller than big %v", small, big)
				}
			})
		}
	}
}

// A player near the panel hides it (well before touching it), it comes back only farther away, and meanwhile only the
// kill count shows, 16 px from the edges and off every player.
func TestHUDNearPlayerShowsOnlyKills(t *testing.T) {
	oldCornerHUD(t)
	hudSizeRestore(t)
	for _, small := range []bool{false, true} {
		for _, two := range []bool{false, true} {
			t.Run(fmt.Sprintf("small=%v/two=%v", small, two), func(t *testing.T) {
				g := hudPlay(t, two)
				hudSmall = small
				img := ebiten.NewImage(screenW, screenH)
				defer img.Deallocate()
				hudLoad(g, 1)
				hudFrames(g, img, 5)
				right, bottom := hudX+hudCurW(), g.hud.bottom-3
				who := g.players()[len(g.players())-1]
				at := func(x, y float64) { who.pos = Vec{(x - g.camI.X) / wk, (y - g.camI.Y) / wk}; hudFrames(g, img, 60) }
				at(right+50+14, bottom) // 50 px (and a bit) right of it: hidden already
				if a := g.hudAlpha(); a != 0 {
					t.Fatalf("a player 60 px away does not hide the panel (alpha %.2f)", a)
				}
				at(right+hudHideGap+24, bottom) // past the enter margin, inside the exit one
				if a := g.hudAlpha(); a != 0 {
					t.Errorf("no hysteresis: alpha %.2f", a)
				}
				at(right+hudHideOut+40, bottom)
				if a := g.hudAlpha(); a != 1 {
					t.Errorf("the panel did not come back (alpha %.2f)", a)
				}
				at(right+hudHideGap+24, bottom) // coming from far, the same spot does not hide it
				if a := g.hudAlpha(); a != 1 {
					t.Errorf("hidden from outside the enter margin (alpha %.2f)", a)
				}
				// on the corner itself: only the figures, off the player
				for _, spot := range [][2]float64{{hudX + 20, hudY + 40}, {hudX + 90, hudY + 50}, {right - 10, bottom}} {
					at(spot[0], spot[1])
					want := g.hudKillText()
					textRec = &textRecorder{}
					g.drawHUDPanel(img) // the boxes are those of the frame just drawn
					rec := textRec
					textRec = nil
					g.hud.boxes = g.hud.boxes[:0]
					sx, sy := g.wx(who.pos.X), g.wy(who.pos.Y)
					g.hud.boxes = append(g.hud.boxes, Rect{sx - 12, sy - 40, 24, 54})
					x, y, w, h := g.hudMiniRect()
					if len(rec.texts) != 1 || rec.texts[0].s != want {
						t.Fatalf("hidden: texts %v, want only %q", rec.texts, want)
					}
					if x < 16 || y < 16 || x+w > screenW-16 || y+h > screenH-16 {
						t.Errorf("the plate %v,%v is under 16 px from the edge", x, y)
					}
					if rectsHit(x, y, w, h, sx-12, sy-40, 24, 54) {
						t.Errorf("player at %v: the plate %v,%v %vx%v is over him", spot, x, y, w, h)
					}
				}
			})
		}
	}
}
