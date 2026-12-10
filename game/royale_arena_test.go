package game

import (
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func royLuma(c color.RGBA) float64 { return lum255(c) }

// v1.9.207: the arena is a real picture: a court with grain all over the enclosure, its drawing in paint (border,
// half-way line, centre circle and spot, corner arcs, the two areas), a striped kerb right outside where the enclosure
// ends and people around it. Painted the same every time, every pixel opaque, and nothing of the kerb or the outside
// under anybody's feet.
func TestRoyaleArenaPicture(t *testing.T) {
	img := royaleBGImage()
	if b := img.Bounds(); b.Dx() != screenW || b.Dy() != screenH {
		t.Fatalf("the picture is %dx%d", b.Dx(), b.Dy())
	}
	again := royaleBGImage()
	for i := range img.Pix {
		if img.Pix[i] != again.Pix[i] {
			t.Fatalf("the picture is not the same every time (byte %d)", i)
		}
	}
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 255 {
			t.Fatalf("pixel %d is not opaque", i/4)
		}
	}
	// the court under every place the feet may be: floor or paint, never kerb nor outside; with grain
	tones := map[color.RGBA]int{}
	n, sum, paint := 0, 0.0, 0
	for y := int(royArenaY0); y <= int(royArenaY1); y++ {
		for x := int(royArenaX0); x <= int(royArenaX1); x++ {
			if !royInCourt(x, y) || royOnKerb(x, y) {
				t.Fatalf("(%d,%d) inside the enclosure is not court", x, y)
			}
			c := img.RGBAAt(x, y)
			if royOnLine(x, y) {
				paint++
				continue
			}
			tones[c]++
			n++
			sum += royLuma(c)
		}
	}
	if len(tones) < 20 {
		t.Errorf("the floor of the court has %d tones: flat", len(tones))
	}
	for c, k := range tones {
		if k > n/3 {
			t.Errorf("the tone %v covers %d of %d floor pixels: flat", c, k, n)
		}
	}
	mean := sum / float64(n)
	if mean < 60 || mean > 125 {
		t.Errorf("mean luma of the court %.0f: the people (dark outlines, bright clothes) need a middle tone", mean)
	}
	if paint < 3000 {
		t.Errorf("only %d painted pixels inside the enclosure", paint)
	}
	// the drawing: each piece reads clearly lighter than the floor next to it
	cx, cy := (royArenaX0+royArenaX1)/2, (royArenaY0+royArenaY1)/2
	isPaint := func(x, y float64) bool {
		return royLuma(img.RGBAAt(int(x), int(y))) > mean+45
	}
	hits := 0
	for a := 0.0; a < 2*math.Pi; a += math.Pi / 18 {
		if isPaint(cx+math.Cos(a)*royCentreR, cy+math.Sin(a)*royCentreR) {
			hits++
		}
	}
	if hits < 30 {
		t.Errorf("the centre circle: %d of 36 points painted", hits)
	}
	if !isPaint(cx, cy) {
		t.Errorf("no centre spot")
	}
	hits = 0
	for y := royArenaY0 + 10; y < royArenaY1-10; y += 10 {
		if isPaint(cx, y) || isPaint(cx-1, y) {
			hits++
		}
	}
	if hits < 30 {
		t.Errorf("the half-way line: %d points painted", hits)
	}
	for name, p := range map[string][2]float64{
		"left border": {royCourtX0 + 4, cy + 120}, "right border": {royCourtX1 - 4, cy + 120},
		"top border": {cx + 200, royCourtY0 + 4}, "bottom border": {cx + 200, royCourtY1 - 4},
		"left area": {royCourtX0 + 3 + royAreaW - 1, cy + 30}, "right area": {royCourtX1 - 3 - royAreaW + 1, cy + 30},
	} {
		if !isPaint(p[0], p[1]) && !isPaint(p[0]-1, p[1]) && !isPaint(p[0], p[1]-1) {
			t.Errorf("the %s line is not painted at (%.0f,%.0f)", name, p[0], p[1])
		}
	}
	// the edge of the enclosure: a striped kerb all round, outside the court, in its two colours on every side
	for name, s := range map[string][4]int{
		"top":    {int(royCourtX0), int(royCourtY0) - 3, 1, 0},
		"bottom": {int(royCourtX0), int(royCourtY1) + 2, 1, 0},
		"left":   {int(royCourtX0) - 3, int(royCourtY0), 0, 1},
		"right":  {int(royCourtX1) + 2, int(royCourtY0), 0, 1},
	} {
		yel, blk := 0, 0
		for k := 0; k < 380; k++ {
			x, y := s[0]+k*s[2]*2, s[1]+k*s[3]
			if royInside(Vec{float64(x), float64(y)}) {
				t.Fatalf("the %s kerb is inside the enclosure at (%d,%d)", name, x, y)
			}
			switch img.RGBAAt(x, y) {
			case royKerbY:
				yel++
			case royKerbK:
				blk++
			}
		}
		if yel < 80 || blk < 80 {
			t.Errorf("the %s kerb: %d yellow and %d black pixels of 380", name, yel, blk)
		}
	}
	// ambience round the limits: people over the top, lamps on the sides, heads at the bottom
	stand := map[color.RGBA]bool{}
	for y := 6; y < int(royCourtY0)-20; y++ {
		for x := 0; x < screenW; x += 3 {
			stand[img.RGBAAt(x, y)] = true
		}
	}
	if len(stand) < 40 {
		t.Errorf("the grandstand has %d colours: no people", len(stand))
	}
	lamps := 0
	for y := int(royCourtY0); y < int(royCourtY1); y++ {
		for _, x := range []int{0, 1, 2, 3, 4, 5, 6, 7, 953, 954, 955, 956, 957, 958} {
			if royLuma(img.RGBAAt(x, y)) > 190 {
				lamps++
			}
		}
	}
	if lamps < 20 {
		t.Errorf("no lamps on the sides (%d bright pixels)", lamps)
	}
	heads := map[color.RGBA]bool{}
	for x := 0; x < screenW; x++ {
		heads[img.RGBAAt(x, screenH-6)] = true
	}
	if len(heads) < 4 {
		t.Errorf("no front row at the bottom (%d colours)", len(heads))
	}
}

// The picture IS the background of the party (painted once, drawn as one image like the old floor), and the mode keeps
// its numbers: 600 people, the same enclosure, no wall, no prop, nothing solid inside.
func TestRoyaleArenaIsTheBackground(t *testing.T) {
	if royaleCount != 600 || royArenaX0 != 24 || royArenaY0 != 120 || royArenaX1 != 936 || royArenaY1 != 510 {
		t.Fatalf("the numbers of the mode changed: %d people, enclosure %v..%v x %v..%v", royaleCount, royArenaX0, royArenaX1, royArenaY0, royArenaY1)
	}
	g := royLoad(t, false, 30, 4)
	d := g.lvl.Def
	if d.PaintBG == nil || d.BGImg == nil || g.lvl.bg != d.BGImg {
		t.Fatalf("the arena is not the background of the party (PaintBG %v, BGImg %v)", d.PaintBG != nil, d.BGImg != nil)
	}
	if b := g.lvl.bg.Bounds(); b.Dx() != screenW || b.Dy() != screenH {
		t.Errorf("the background is %dx%d", b.Dx(), b.Dy())
	}
	first := d.BGImg
	g.renderBG()
	if g.lvl.bg != first {
		t.Errorf("the arena was painted again: it must be built once")
	}
	if len(d.Walls) != 0 || len(d.Props) != 0 {
		t.Errorf("%d walls and %d props in the arena", len(d.Walls), len(d.Props))
	}
	for y := royArenaY0 + 4; y < royArenaY1-4; y += 9 {
		for x := royArenaX0 + 6; x < royArenaX1-6; x += 9 {
			if g.lvl.SolidP(x, y) {
				t.Fatalf("solid inside the arena at (%.0f,%.0f)", x, y)
			}
		}
	}
}

// royMarkParts: the box and the arrow of a marker.
func royMarkParts(m royMark) [2]Rect {
	ay := m.tipY - royMarkArrowH
	if m.below {
		ay = m.tipY
	}
	return [2]Rect{m.box, {m.tipX - royMarkArrowW/2, ay, royMarkArrowW, royMarkArrowH}}
}

// royMarksHit: two markers share some place.
func royMarksHit(a, b royMark) bool {
	for _, r := range royMarkParts(a) {
		for _, o := range royMarkParts(b) {
			if r.Hits(o) {
				return true
			}
		}
	}
	return false
}

// royMarkOver: the marker falls on the box o.
func royMarkOver(m royMark, o Rect) bool {
	for _, r := range royMarkParts(m) {
		if r.Hits(o) {
			return true
		}
	}
	return false
}

func royDrawMarks(g *Game) ([]royMark, *textRecorder) {
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	textRec = &textRecorder{}
	defer func() { textRec = nil }()
	g.royaleMarkers(img)
	return append([]royMark(nil), royMarks...), textRec
}

// The marker of each player: big (scale 2, whole pixels), of his colour, with its arrow on him, always inside the screen
// with its margin and never over a box of the top (the HUD panel, the "?" and the trophies, the party card, "QUEDAN n",
// the rounds of the duel): there it goes under his feet. One and two players, the fight and the duel, wherever he stands.
func TestRoyaleMarkerAlwaysVisible(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := royLoad(t, two, 20, 6)
		prevTitle, prevTime, prevMode := g.titleT, g.time, g.mode
		var prevPos []Vec
		for _, p := range g.players() {
			prevPos = append(prevPos, p.pos)
		}
		t.Cleanup(func() {
			g.titleT, g.time, g.mode = prevTitle, prevTime, prevMode
			for i, p := range g.players() {
				p.pos, p.dead = prevPos[i], false
			}
			thumbMode = false
		})
		n := len(g.players())
		marks, rec := royDrawMarks(g)
		if len(marks) != n || len(rec.texts) != n {
			t.Fatalf("two=%v: %d markers and %d tags for %d players", two, len(marks), len(rec.texts), n)
		}
		for i, m := range marks {
			p := g.players()[i]
			tx := rec.texts[i]
			if m.player != i || m.col != playerColor(i) || tx.s != tr(g.playerName(p)) {
				t.Errorf("two=%v marker %d: player %d, colour %v, tag %q", two, i, m.player, m.col, tx.s)
			}
			if tx.scale != royMarkScale || tx.x != math.Round(tx.x) || tx.y != math.Round(tx.y) {
				t.Errorf("two=%v marker %d: tag at scale %.1f (%.2f,%.2f): not big and crisp", two, i, tx.scale, tx.x, tx.y)
			}
			if tx.x < m.box.X+2 || tx.x+tx.w > m.box.X+m.box.W+2 || tx.y+fontInkTop*tx.scale < m.box.Y+2 || tx.y+(fontInkTop+fontInkRows)*tx.scale > m.box.Y+m.box.H {
				t.Errorf("two=%v marker %d: the tag (%.0f,%.0f %.0fx%.0f) is not inside its box %v", two, i, tx.x, tx.y, tx.w, tx.h, m.box)
			}
			if m.box.H < 24 || m.box.W < 28 {
				t.Errorf("two=%v marker %d: box %vx%v, not big", two, i, m.box.W, m.box.H)
			}
		}
		if two && (marks[0].col == marks[1].col || royMarksHit(marks[0], marks[1])) {
			t.Errorf("two players side by side: markers %v and %v share colour or place", marks[0], marks[1])
		}
		// wherever the first player stands, with and without the party card of the start, at two moments of the bob
		checked, flipped := 0, 0
		for _, title := range []float64{0, 3} {
			for _, tm := range []float64{10, 10.4} {
				g.titleT, g.time = title, tm
				for y := royArenaY0; y <= royArenaY1; y += 15 {
					for x := royArenaX0; x <= royArenaX1; x += 19 {
						g.p.pos = Vec{x, y}
						m := g.royaleMarkerFor(0, g.p, nil)
						what := func() string {
							return "player at " + itoa(int(x)) + "," + itoa(int(y)) + " title=" + itoa(int(title))
						}
						for _, r := range royMarkParts(m) {
							if r.X < 16-royMarkArrowW || r.X+r.W > screenW-16+royMarkArrowW || r.Y < 16 || r.Y+r.H > screenH-16 {
								t.Fatalf("two=%v %s: the marker part %v leaves the screen margins", two, what(), r)
							}
						}
						if b := m.box; b.X < 16 || b.X+b.W > screenW-16 {
							t.Fatalf("two=%v %s: the tag %v is under 16 px from a side edge", two, what(), b)
						}
						for _, o := range g.royaleMarkerAvoid() {
							if royMarkOver(m, o) {
								t.Fatalf("two=%v %s: the marker %+v is over the box %v", two, what(), m, o)
							}
						}
						if m.tipX != math.Round(g.wx(x)) || m.tipY != math.Round(m.tipY) || m.box.X != math.Round(m.box.X) || m.box.Y != math.Round(m.box.Y) {
							t.Fatalf("two=%v %s: the marker is not on whole pixels on the player (%+v)", two, what(), m)
						}
						feet := math.Round(g.wy(y))
						if m.below && m.tipY < feet || !m.below && m.tipY > feet-38 {
							t.Fatalf("two=%v %s: the arrow (tip y %.0f, below=%v) does not point at the player (feet %.0f)", two, what(), m.tipY, m.below, feet)
						}
						if math.Abs(m.box.X+m.box.W/2-m.tipX) > m.box.W/2+1 && x > 60 && x < 900 {
							t.Fatalf("two=%v %s: the box %v is not over the arrow (x %.0f)", two, what(), m.box, m.tipX)
						}
						if gap := math.Min(math.Abs(m.box.Y-m.tipY), math.Abs(m.box.Y+m.box.H-m.tipY)); gap > 70 {
							t.Fatalf("two=%v %s: the tag %v is %.0f px away from its arrow (tip y %.0f)", two, what(), m.box, gap, m.tipY)
						}
						checked++
						if m.below {
							flipped++
						}
					}
				}
			}
		}
		if flipped == 0 || flipped > checked/3 {
			t.Errorf("two=%v: %d of %d places put the marker under the feet (want some: under the top boxes; and few)", two, flipped, checked)
		}
		// under the HUD panel: below the feet
		g.titleT = 0
		g.p.pos = Vec{60, royArenaY0}
		if m := g.royaleMarkerFor(0, g.p, nil); !m.below {
			t.Errorf("two=%v: under the HUD panel the marker stays over the head (%+v)", two, m)
		}
		// the duel of the two players: both markers, clear of the box of the rounds
		if two {
			g.p.pos, g.p2.pos = Vec{440, 300}, Vec{520, 300}
			g.royale.duel = royDuel{on: true, phase: 3, winner: -1}
			marks, _ := royDrawMarks(g)
			if len(marks) != 2 {
				t.Errorf("the duel: %d markers", len(marks))
			}
			for _, m := range marks {
				if royMarkOver(m, g.royaleDuelBox()) {
					t.Errorf("the duel: the marker %v is over the box of the rounds %v", m, g.royaleDuelBox())
				}
			}
			g.p.pos, g.p2.pos = Vec{480, 300}, Vec{484, 300} // one on top of the other
			marks, _ = royDrawMarks(g)
			if len(marks) != 2 || royMarksHit(marks[0], marks[1]) {
				t.Errorf("two players on the same spot: markers %v", marks)
			}
			g.royale.duel = royDuel{}
		}
		// who has none
		g.p.dead = true
		if marks, _ := royDrawMarks(g); len(marks) != n-1 {
			t.Errorf("two=%v: a dead player keeps his marker (%d)", two, len(marks))
		}
		g.p.dead = false
		g.mode = ModeLose
		if marks, _ := royDrawMarks(g); len(marks) != 0 {
			t.Errorf("two=%v: markers out of the party (%d)", two, len(marks))
		}
		g.mode = ModePlay
		thumbMode = true
		if marks, _ := royDrawMarks(g); len(marks) != 0 {
			t.Errorf("two=%v: markers in the miniature of the selector (%d)", two, len(marks))
		}
		thumbMode = false
	}
	// no marker in any other party
	g := hudPlay(t, false)
	if marks, _ := royDrawMarks(g); len(marks) != 0 || g.royale != nil {
		t.Errorf("the house has %d royale markers", len(marks))
	}
}
