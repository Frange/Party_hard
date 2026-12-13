package game

import (
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// The canvas fills a 16:10 screen, leaves two side bars on a 16:9 one and the cursor of -sim169 follows it.
func TestFinalFit(t *testing.T) {
	mac := fitCanvas(960, 600, image.Rect(0, 0, 3360, 2100))
	if math.Abs(mac.s-3.5) > 1e-9 || mac.ox != 0 || mac.oy != 0 {
		t.Errorf("mac: %+v", mac)
	}
	for i, r := range mac.bars(960, 600) {
		if !r.Empty() {
			t.Errorf("mac: bar %d %v", i, r)
		}
	}
	hd := fitCanvas(960, 600, image.Rect(0, 0, 1920, 1080))
	bars := hd.bars(960, 600)
	if math.Abs(hd.s-1.8) > 1e-9 || bars[0] != image.Rect(0, 0, 96, 1080) || bars[1] != image.Rect(1824, 0, 1920, 1080) || !bars[2].Empty() || !bars[3].Empty() {
		t.Errorf("1080p: %+v %v", hd, bars)
	}
	if sz := hd.barSizes(960, 600); sz[0] != image.Pt(53, 600) {
		t.Errorf("1080p bar in canvas px: %v", sz[0])
	}
	if b := box169(3360, 2100); b != image.Rect(0, 105, 3360, 1995) {
		t.Errorf("16:9 box on the mac: %v", b)
	}
}

// A settings file without "fullscreen" (never chosen) means full screen; the chosen NO is kept.
func TestFullscreenDefault(t *testing.T) {
	oldPath, oldFS, oldNo := settingsFileOverride, fullscreenPref, noAssets
	oldB, oldB2 := binds, binds2
	t.Cleanup(func() {
		settingsFileOverride, fullscreenPref, noAssets = oldPath, oldFS, oldNo
		binds, binds2 = oldB, oldB2
		loadPlayerSettings()
	})
	noAssets = false
	settingsFileOverride = filepath.Join(t.TempDir(), "settings.json")
	for body, want := range map[string]bool{`{}`: true, `{"fullscreen":false}`: false, `{"fullscreen":true}`: true} {
		if err := os.WriteFile(settingsFileOverride, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		fullscreenPref = !want
		loadPlayerSettings()
		if fullscreenPref != want {
			t.Errorf("%s: fullscreen %v", body, fullscreenPref)
		}
	}
}

// The blood of the bars: grows with the deaths, stays, is cleaned with a new party and is nothing with SANGRE: NO.
func TestEdgeBlood(t *testing.T) {
	g := peLoad(t, 0, false)
	g.mode = ModePlay
	oldB, oldA := bloodPref, ambientBloodPref
	t.Cleanup(func() { bloodPref, ambientBloodPref = oldB, oldA; g.edge = edgeBlood{} })
	bloodPref, ambientBloodPref = true, true
	g.edge = edgeBlood{}
	g.edge.setSizes([edgeBars]image.Point{{53, 600}, {53, 600}})
	painted := func() (n int) {
		for i := range g.edge.bars {
			b := &g.edge.bars[i]
			if b.w == 0 {
				continue
			}
			b.compose()
			for k := 3; k < len(b.pic.Pix); k += 4 {
				if b.pic.Pix[k] > 0 {
					n++
				}
			}
		}
		return
	}
	run := func(sec float64) {
		for i := 0; i < int(sec*60); i++ {
			g.edgeTick(1.0 / 60)
		}
	}
	kill := func(n int) {
		for _, gu := range g.guests {
			if n > 0 && !gu.out() {
				gu.dead = true
				n--
			}
		}
	}
	run(2)
	if painted() != 0 {
		t.Fatal("blood without deaths")
	}
	kill(3)
	run(12)
	few := painted()
	kill(20)
	run(30)
	many := painted()
	if few == 0 || many <= few {
		t.Fatalf("few %d many %d", few, many)
	}
	if b := &g.edge.bars[0]; b.pool[0]+b.pool[26]+b.pool[52] == 0 {
		t.Error("no puddle at the foot")
	}
	bloodPref = false
	if g.edgeOn() {
		t.Error("SANGRE: NO")
	}
	bloodPref = true
	g.edge.restart()
	if painted() != 0 {
		t.Error("a new party starts clean")
	}
}
