package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// BATTLE ROYAL, the MARKER of each player (v1.9.207). Among 600 people the player only had a small diamond under his
// feet. Now each living player wears, all the time and over everybody (it is drawn with the boxes of the mode, after the
// crowd): a big tag "J1" / "J2" (scale 2, crisp: g.bubbleFor + g.textInBox) in a dark box with a border of his colour,
// and a solid arrow of his colour that points at him. In the main fight and in the duel of the two players.
//
// Where: over his head. When that place would fall on a box of the screen (the HUD panel, the "?" and the trophy
// counter, the party card of the start, "QUEDAN n", the rounds of the duel) the marker goes UNDER his feet with the arrow
// pointing up, so it is always seen and never covers a text. It bobs two whole pixels, nothing else moves.
// ---------------------------------------------------------------------------

const (
	royMarkScale  = 2.0  // the tag
	royMarkPadX   = 5.0  // the tag inside its box
	royMarkPadY   = 3.0  //
	royMarkArrowW = 14.0 // the arrow: width...
	royMarkArrowH = 8.0  // ...and height
	royMarkGap    = 3.0  // arrow to the head (or the feet) and to the box
	royMarkEdge   = 16.0 // the box to the screen edges
)

// royMark: one marker as drawn (the tests cannot read pixels).
type royMark struct {
	player int
	box    Rect    // the box of the tag
	tipX   float64 // the point of the arrow
	tipY   float64
	below  bool // under the feet (the arrow points up)
	col    color.RGBA
}

var royMarks []royMark

// royaleMarkerShown: the markers are on (the party is being played and the mode is armed).
func (g *Game) royaleMarkerShown() bool {
	return g.royale != nil && g.mode == ModePlay && !thumbMode
}

// royaleMarkerAvoid: the boxes of the top of the screen a marker must not fall on.
func (g *Game) royaleMarkerAvoid() []Rect {
	out := []Rect{
		{hudX, hudY, hudW, math.Max(g.hud.bottom-hudY, hudBaseH)},     // the HUD panel
		{helpBtnX, helpBtnY, screenW - 16 - helpBtnX, trophyHudH + 4}, // the "?" and the trophy counter
		{0, 0, screenW, 16}, // the top edge
	}
	if g.titleT > 0 && g.lvl != nil && g.lvl.Def != nil { // the party card of the start (leveltitle.go)
		x, y, w, h := g.startCardRect()
		out = append(out, Rect{x, y, w, h})
	}
	if s := g.royale; s != nil && s.introT <= 0 {
		if s.duel.on {
			out = append(out, g.royaleDuelBox())
		} else {
			out = append(out, g.royaleCounterBox())
		}
	}
	return out
}

// royaleMarkerFor: where the marker of player i goes this frame; taken = the markers already placed (the other player's:
// two players side by side do not get one tag over the other).
func (g *Game) royaleMarkerFor(i int, p *Player, taken []royMark) royMark {
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	col := playerColor(i)
	w, h := g.bubbleFor(g.playerName(p), royMarkScale, royMarkPadX, royMarkPadY, true)
	cx, fy := math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y))
	bob := math.Floor(math.Mod(g.time*3, 2)) * 2 // whole pixels
	bx := clampF(math.Round(cx-w/2), royMarkEdge, screenW-royMarkEdge-w)
	lift := g.tagLift(p) // the stamina bar over his head (sprintbar.go)
	if g.is2P() {
		lift += 13 // ...and his small J1 / J2 tag (draw.go drawPlayerTag)
	}
	above := royMark{player: i, col: col, tipX: cx, tipY: fy - 40*sc - royMarkGap - lift - bob}
	above.box = Rect{bx, above.tipY - royMarkArrowH - royMarkGap - h, w, h}
	below := royMark{player: i, col: col, tipX: cx, tipY: fy + royMarkGap + 2 + bob, below: true}
	below.box = Rect{bx, below.tipY + royMarkArrowH + royMarkGap, w, h}
	parts := func(m royMark) [2]Rect { // the box and the arrow, each with a margin
		ay := m.tipY - royMarkArrowH
		if m.below {
			ay = m.tipY
		}
		return [2]Rect{
			{m.box.X - 4, m.box.Y - 4, m.box.W + 8, m.box.H + 8},
			{m.tipX - royMarkArrowW/2 - 2, ay - 2, royMarkArrowW + 4, royMarkArrowH + 4},
		}
	}
	hit := func(m royMark) (Rect, bool) { // the first box of the screen (or marker already placed) it falls on
		for _, r := range parts(m) {
			for _, o := range g.royaleMarkerAvoid() {
				if r.Hits(o) {
					return o, true
				}
			}
			for _, t := range taken {
				for _, o := range parts(t) {
					if r.Hits(o) {
						return o, true
					}
				}
			}
		}
		return Rect{}, false
	}
	fits := func(m royMark) bool {
		_, h := hit(m)
		return !h && m.box.Y+m.box.H <= screenH-royMarkEdge && m.box.Y >= royMarkEdge
	}
	if fits(above) {
		return above
	}
	if fits(below) {
		return below
	}
	// both places are taken (he stands under the party card of the start with "QUEDAN n" right below it, so he is behind
	// those boxes himself): the whole marker goes further down, under whatever it fell on, still pointing up at him
	for k := 0; k < 4; k++ {
		o, h := hit(below)
		if !h {
			break
		}
		below.tipY = math.Round(o.Y+o.H) + 4
		below.box.Y = below.tipY + royMarkArrowH + royMarkGap
	}
	if fits(below) {
		return below
	}
	return above
}

// royaleMarkers: the marker of every living player (called with the boxes of the mode: over the crowd and the HUD).
func (g *Game) royaleMarkers(dst *ebiten.Image) {
	royMarks = royMarks[:0]
	if !g.royaleMarkerShown() {
		return
	}
	for i, p := range g.players() {
		if p == nil || p.dead {
			continue
		}
		m := g.royaleMarkerFor(i, p, royMarks)
		royMarks = append(royMarks, m)
		dark := color.RGBA{m.col.R / 6, m.col.G / 6, m.col.B / 6, 255}
		b := m.box
		fillRect(dst, b.X-2, b.Y-2, b.W+4, b.H+4, m.col)
		fillRect(dst, b.X, b.Y, b.W, b.H, dark)
		g.textInBox(dst, g.playerName(p), b.X, b.Y, b.W, b.H, mixc(m.col, rgb(0xffffff), 0.45), royMarkScale, true)
		// the arrow: rows that narrow down to the point, with a dark rim
		for k := 0.0; k < royMarkArrowH; k++ {
			half := math.Round(royMarkArrowW / 2 * (1 - k/royMarkArrowH))
			y := m.tipY - royMarkArrowH + k // the wide end first: it points down
			if m.below {
				y = m.tipY + royMarkArrowH - 1 - k
			}
			fillRect(dst, m.tipX-half-1, y, 2*half+2, 1, dark)
			if half >= 1 {
				fillRect(dst, m.tipX-half, y, 2*half, 1, m.col)
			}
		}
	}
}
