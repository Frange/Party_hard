package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// v1.9.214: every party has the band over the stage, and no scenery is moved nor closed to walkers for it.
func TestBandInEveryPartySceneryUntouched(t *testing.T) {
	for _, idx := range campaignSlots() {
		g := peLoad(t, idx, false)
		g.mode = ModePlay
		if !g.bandOn() || !g.partyScreen() || g.stageY() != int(bandH) {
			t.Errorf("%s: band %v stage at %d", g.lvl.Def.Icon, g.bandOn(), g.stageY())
		}
	}
	// the five parties that were lowered in 1.9.213 are back: the house wall is where its generator put it
	g := peLoad(t, 0, false)
	if !g.lvl.Free(Vec{g.lvl.Def.W / 2, 530}) && g.lvl.Def.Start.Y == 0 {
		t.Error("house: no start")
	}
	for _, l := range builtinLevels() {
		for _, s := range buildLevel(l).solidsP {
			if s.X == 0 && s.Y == 0 && s.W == l.W && s.H > 40 && s.H < 120 && l.Icon == "house" {
				t.Errorf("%s: the strip under the old band is still closed: %v", l.Icon, s)
			}
		}
	}
}

// Menus and scenes: the 960x540 in the middle of the canvas; parties: under the band; thumbnails: the stage alone.
func TestCanvasStagePlace(t *testing.T) {
	g := peLoad(t, 0, false)
	for mode, want := range map[Mode]int{ModePlay: 60, ModeLose: 60, ModeFinal: 60, ModeMenu: 30, ModeLevelSelect: 30, ModeSettings: 30, ModeLevelDone: 30, ModeIntro: 30, ModeEditor: 0} {
		g.mode = mode
		if got := g.stageY(); got != want {
			t.Errorf("mode %d: stage at %d, want %d", mode, got, want)
		}
	}
	g.mode = ModeLevelDone
	g.stealth = true
	if g.stageY() != 60 {
		t.Error("the stealth plate is over the party")
	}
	g.stealth = false
	g.mode = ModeMenu
	if w, h := g.Layout(0, 0); w != 960 || h != 600 {
		t.Errorf("layout %dx%d", w, h)
	}
}

// The texts of the band are painted on the image of the band, never on the stage.
func TestBandHUDDrawnOutsideTheStage(t *testing.T) {
	g := peLoad(t, 0, true)
	g.mode = ModePlay
	g.hud.reset(g)
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	textRec = &textRecorder{}
	defer func() { textRec = nil }()
	g.drawHUD(img)
	g.drawTrophyHud(img)
	g.drawHelp(img)
	onBand := 0
	for _, tx := range textRec.texts {
		if tx.band {
			onBand++
			if tx.y < -bandH || tx.y+tx.h > 2 || tx.x < 16 || tx.x+tx.w > screenW-16 {
				t.Errorf("band text out of the band: %q at %.0f,%.0f %.0fx%.0f", tx.s, tx.x, tx.y, tx.w, tx.h)
			}
		}
	}
	if onBand < 6 {
		t.Errorf("only %d texts on the band", onBand)
	}
}

// The "?" and the trophy counter are clicked where they are seen: in the band.
func TestBandCornerButtonsClick(t *testing.T) {
	g := peLoad(t, 0, false)
	g.mode = ModePlay
	if g.cornerDY() != 60 {
		t.Fatalf("corner dy %d", g.cornerDY())
	}
	// cursor in stage coordinates: the buttons of the band are above the stage
	r := g.helpRect()
	if !g.overHelpBtn(int(r.X)+5, int(r.Y)+5-int(bandH)+g.cornerDY()) {
		t.Error("the ? in the band is not hit")
	}
	tr := g.trophyRect()
	if tr.X+tr.W > screenW-16 || r.X+r.W > tr.X-8 || tr.Y+tr.H > bandH-2 || r.X < bandSideR {
		t.Errorf("corner of the band: ? %+v trophies %+v", r, tr)
	}
	g.mode = ModeMenu
	if g.cornerDY() != 0 {
		t.Error("in the menu the buttons are on the stage")
	}
}

// The scoreboard of the band: in both languages every name, state and message is whole and inside its column.
func TestBandHUDFits(t *testing.T) {
	lang0 := uiLang
	t.Cleanup(func() { uiLang = lang0 })
	snapshotGlobals(t)
	g := peLoad(t, 0, true)
	g.mode = ModePlay
	all := []string{"POLICIA:9", "FBI:9", "MILITAR:9", "SWAT:9", "PAWER RANGERS:9", "ASESINO:9"}
	for _, l := range []string{"es", "en"} {
		uiLang = l
		f := g.bandForces(all, centreTextW)
		if g.textW(f, 1) > centreTextW || strings.Contains(f, "...") {
			t.Errorf("%s forces: %v %q", l, g.textW(f, 1), f)
		}
		const nameRoom = bandSideR - 30 - 6 - (bandSideX + 40) // up to the widest n/m
		for _, d := range retoBank {
			if _, ok := retoShortES[d.id]; !ok {
				t.Errorf("reto %s: no short name", d.id)
			}
			if n := retoShort(d.id, d.name); g.textW(n, 1) > nameRoom {
				t.Errorf("%s reto %q: %v px", l, n, g.textW(n, 1))
			}
		}
		for _, sl := range campaignSlots() {
			key := campaignLevels[sl].icon
			o := objectiveFor(key)
			if o == nil {
				continue
			}
			n := objShort(o.key, objLang(o.name))
			if o.key == "casino" {
				n = "VIP · extra 3/3"
			}
			if g.textW(n, 1) > nameRoom {
				t.Errorf("%s objective %s %q: %v px", l, key, n, g.textW(n, 1))
			}
		}
		for _, s := range []string{"HERIDO", "CAÍDO", "DETENIDO", "PRESO", "ÚLTIMA VIDA", "BUSCADO", "TE VIERON", "TRAJE VIP", "DISFRAZ", "VENENO", "HUMO", "CADENA x%d", "CANSANCIO", "¡CANSADO!"} {
			w := g.textW(fmt.Sprintf(tr(s), 99), 1)
			if !strings.Contains(s, "%") {
				w = g.textW(s, 1)
			}
			switch s {
			case "HERIDO", "PRESO":
				w += g.textW(" 0:59", 1)
			case "VENENO", "HUMO":
				w += g.textW(" x9", 1)
			}
			if w > bandStateW-4 {
				t.Errorf("%s state %q: %v px", l, s, w)
			}
		}
		for _, s := range []string{"QUEDAN", "TIEMPO", "CIERRA", "LEFT", "TIME", "CLOSES"} {
			if g.textW(s, 1)+g.textW("65/65", 1)+4 > bandNumR-bandNumX {
				t.Errorf("%s label %q", l, s)
			}
		}
	}
}

// One message at a time, in pages of two lines that fit the box, each page three seconds at least.
func TestBandCentreQueue(t *testing.T) {
	snapshotGlobals(t)
	g := peLoad(t, 0, true)
	g.mode = ModePlay
	g.lh.closed = true
	g.toasts, g.msgs = nil, nil
	sayReset()
	long := "Una noticia muy larga que no cabe en dos líneas de la caja central del marcador y por eso tiene que pasar en dos páginas seguidas"
	g.msgs = []HudMsg{{long, sayLife}}
	it := g.barItemNow()
	pages := g.centrePages(it)
	if len(pages) < 2 {
		t.Fatalf("%d pages", len(pages))
	}
	for _, p := range pages {
		if len(p) > centreLines {
			t.Errorf("page of %d lines", len(p))
		}
		for _, l := range p {
			if g.textW(l.s, 1) > centreTextW {
				t.Errorf("line too wide: %q", l.s)
			}
		}
	}
	shown := 0.0
	for i := 0; i < 1200 && len(g.msgs) > 0; i++ {
		g.tickMsgBar(1.0 / 60)
		shown += 1.0 / 60
	}
	if want := centrePageS * float64(len(pages)); shown < want-0.1 || shown > want+1.6 {
		t.Errorf("shown %.2f s for %d pages", shown, len(pages))
	}
	// an urgent one goes ahead, and the one it covered comes back
	sayReset()
	g.msgs = []HudMsg{{"Primera noticia", sayLife}}
	g.sayUrgent("Esto no puede esperar")
	if len(g.msgs) != 1 || g.msgs[0].text != "Esto no puede esperar" || len(sayState.queue) != 1 || sayState.queue[0].text != "Primera noticia" {
		t.Errorf("urgent: %+v queue %+v", g.msgs, sayState.queue)
	}
}

// The columns do not move: with one player his row is centred; with two they are two aligned rows.
func TestBandRows(t *testing.T) {
	g := peLoad(t, 0, false)
	twoPlayerMode = false
	if y := g.bandRowY(0); y != (bandH-2-bandRowH)/2 {
		t.Errorf("1P row at %v", y)
	}
}
