package game

import (
	"flag"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// LABERINTONTO, the fog and what goes with it (v1.9.3).
//
// THE FOG: the whole map is dark except a circle of light round every player (two circles with two players). It is drawn
// as a layer of the size of the screen filled with the fog colour and then ERASED with a prepared picture of the circle
// (BlendDestinationOut): the circle is made of a few concentric bands of whole pixels (no smoothing, no scaling: nearest,
// 1:1), so the edge is soft but crisp. The layer goes over the world (hedges, guests, objects, bubbles, effects) and UNDER
// the HUD, the hearts, the news line and every text (draw.go calls mazeFog right before drawHoverName): nothing of the
// interface is ever covered. Guests, the DJ and the objects of the floor only show inside a circle.
//
// HINTS: a hunter that is out of the light but close shows as a red pip on the edge of the circle, towards him
// (the red "!" of the shouts), and the hearts of every player are drawn top right in a box like the HUD's.
// ---------------------------------------------------------------------------

const (
	mazeFogBands = 5    // concentric bands of the edge
	mazeFogEdge  = 18.0 // width of the soft edge, in pixels (inside the radius)
	mazeFogAlpha = 251  // how dark the fog is (0..255)
)

var mazeFogRGB = color.RGBA{4, 8, 6, mazeFogAlpha}

// mazeCircleImg: the picture of a circle of light of radius r: opaque (alpha 255 = fully erased from the fog) in the middle
// and in `mazeFogBands` bands towards the edge. Built once per radius.
var mazeCircles = map[int]*ebiten.Image{}

func mazeCirclePix(r int) *image.RGBA {
	n := 2*r + 1
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := math.Hypot(float64(x-r)+0.0, float64(y-r))
			var a uint8
			switch {
			case d <= float64(r)-mazeFogEdge:
				a = 255
			case d < float64(r):
				t := (float64(r) - d) / mazeFogEdge // 1 at the inner side, 0 at the rim
				k := int(math.Ceil(t * mazeFogBands))
				a = uint8(255 * k / (mazeFogBands + 1))
			}
			img.SetRGBA(x, y, color.RGBA{a, a, a, a})
		}
	}
	return img
}

func mazeCircle(r int) *ebiten.Image {
	if im := mazeCircles[r]; im != nil {
		return im
	}
	im := ebiten.NewImageFromImage(mazeCirclePix(r))
	mazeCircles[r] = im
	return im
}

// mazeFogLayer: the layer is kept between frames (one per game).
var mazeFogImg *ebiten.Image

// mazeFogCentre: where the circle of a player is on the screen (whole pixels, at his chest).
func (g *Game) mazeFogCentre(p *Player) (float64, float64) {
	return math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y - 10))
}

// -mazenofog switches the fog off (debug: captures and thumbnails that must show the whole maze).
var mazeNoFogF = flag.Bool("mazenofog", false, "debug: no fog in the LABERINTONTO")

// -mazeat places the players: "dj" (next to the DJ), "mid" (the middle of the maze) or "x,y" (pixels).
var mazeAtF = flag.String("mazeat", "", "debug: where the LABERINTONTO starts: dj | mid | x,y")

// -mazep2at x,y puts the second player there (debug: two separate circles of fog in a capture).
var mazeP2AtF = flag.String("mazep2at", "", "debug: where player 2 starts in the LABERINTONTO: x,y")

// -mazewaves wakes every wave at once (debug).
var mazeWavesF = flag.Bool("mazewaves", false, "debug: every wave of the LABERINTONTO is awake from the start")

// mazeFogOn: is the fog shown now? (not in the thumbnails of the party list)
func (g *Game) mazeFogOn() bool {
	return g.mazeOn() && !thumbMode && !*mazeNoFogF && g.mode != ModeMenu && g.mode != ModeLevelSelect
}

// mazeFog paints the fog and then the hints that live on its edge. Called by draw.go over the world and under the HUD.
func (g *Game) mazeFog(dst *ebiten.Image) {
	if !g.mazeFogOn() {
		return
	}
	if mazeFogImg == nil {
		mazeFogImg = ebiten.NewImage(screenW, screenH)
	}
	mazeFogImg.Fill(mazeFogRGB)
	for _, p := range g.players() {
		if p == nil {
			continue
		}
		r := int(g.mazeRadius(p))
		if p.dead {
			r = int(mazeLightR) / 2
		}
		cx, cy := g.mazeFogCentre(p)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(cx-float64(r), cy-float64(r))
		op.Blend = ebiten.BlendDestinationOut
		mazeFogImg.DrawImage(mazeCircle(r), op)
	}
	dst.DrawImage(mazeFogImg, nil)
	g.mazeRimHints(dst)
}

// mazeRimHints: a red pip on the rim of the circle towards each hunter that is out of the light but near.
func (g *Game) mazeRimHints(dst *ebiten.Image) {
	s := g.maze
	if s == nil || g.mode != ModePlay {
		return
	}
	n := 0
	for _, hp := range s.crowd.huntingAt() {
		p := g.chaseTarget(hp)
		if p == nil {
			continue
		}
		cx, cy := g.mazeFogCentre(p)
		d := dist(Vec{g.wx(hp.X), g.wy(hp.Y)}, Vec{cx, cy})
		r := g.mazeRadius(p)
		if d <= r+4 || d > r+170 {
			continue
		}
		ux, uy := (g.wx(hp.X)-cx)/d, (g.wy(hp.Y)-cy)/d
		px, py := math.Round(cx+ux*(r-8)), math.Round(cy+uy*(r-8))
		a := uint8(150 + 90*math.Abs(math.Sin(g.time*6+float64(n))))
		fillRect(dst, px-2, py-2, 5, 5, color.RGBA{20, 0, 0, a})
		fillRect(dst, px-1, py-1, 3, 3, color.RGBA{255, 70, 50, a})
		if n++; n >= 10 {
			break
		}
	}
}

// ---- the world pieces that live under the fog (draw.go calls mazeItems with the others) -----------------------------

// mazeItems adds what the maze draws in the world: the closed gates (flat, under everybody), the pickups, the red rings
// of the blows that are about to land and the life bar of the DJ.
func (g *Game) mazeItems(dst *ebiten.Image, items []drawItem) []drawItem {
	s := g.maze
	if s == nil || !g.mazeOn() {
		return items
	}
	items = append(items, drawItem{-1000, func() {
		for _, gt := range s.gates {
			if !gt.open && gt.img != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(g.wx(gt.r.X), g.wy(gt.r.Y))
				dst.DrawImage(gt.img, op)
			}
		}
		for _, pk := range s.picks {
			if !pk.got {
				g.mazeDrawPick(dst, pk)
			}
		}
		s.crowd.drawTelegraph(g, dst)
	}})
	if s.dj != nil && !s.dj.out() && s.djHP < s.djMax {
		items = append(items, drawItem{s.dj.pos.Y + 30, func() { g.mazeDJBar(dst) }})
	}
	return items
}

// mazeDJBar: the life of the DJ over his head (whole pixels).
func (g *Game) mazeDJBar(dst *ebiten.Image) {
	s := g.maze
	x, y := math.Round(g.wx(s.dj.pos.X))-16, math.Round(g.wy(s.dj.pos.Y))-44
	fillRect(dst, x-1, y-1, 34, 6, color.RGBA{10, 6, 16, 220})
	w := math.Round(32 * float64(s.djHP) / float64(s.djMax))
	col := rgb(0xe83a58)
	if s.djHit > 0 {
		col = rgb(0xffffff)
	}
	fillRect(dst, x, y, w, 4, col)
}

// mazeDrawPick: a flashlight (yellow) or a medikit (white with a red cross), 12x9 pixels, with a pulsing glow.
func (g *Game) mazeDrawPick(dst *ebiten.Image, pk *mazePick) {
	x, y := math.Round(g.wx(pk.pos.X))-6, math.Round(g.wy(pk.pos.Y))-5
	a := uint8(60 + 50*math.Abs(math.Sin(g.time*3)))
	fillRect(dst, x-3, y-3, 18, 15, color.RGBA{255, 240, 160, a})
	switch pk.kind {
	case mpFlash:
		fillRect(dst, x, y+2, 8, 5, rgb(0x3a3a44))
		fillRect(dst, x+8, y+1, 3, 7, rgb(0xf0d85a))
		fillRect(dst, x+1, y+3, 5, 1, rgb(0x8a8a9a))
	default:
		fillRect(dst, x, y, 12, 9, rgb(0xf4f0e8))
		fillRect(dst, x+5, y+1, 2, 7, rgb(0xd83a3a))
		fillRect(dst, x+3, y+3, 6, 2, rgb(0xd83a3a))
	}
}

// ---- the hearts ------------------------------------------------------------------------------------------------

const (
	mazeHeartW   = 9.0 // the heart is 9x8 pixels, drawn at scale 2
	mazeHeartS   = 2.0
	mazeHeartGap = 4.0
	mazeBoxPad   = 6.0
	mazeBoxGap   = 6.0 // between the two boxes
)

var mazeHeartRows = [8]string{
	".##...##.",
	"#####.###",
	"#########",
	"#########",
	".#######.",
	"..#####..",
	"...###...",
	"....#....",
}

// mazeHeartsRect: the box of the hearts of player i (0 or 1): bottom right, 16 px from the edges (the top right corner
// has the trophy counter, the top left the HUD panel and the bottom middle the help line), the second one above it.
func mazeHeartsRect(i int) Rect {
	w := mazeHearts*mazeHeartW*mazeHeartS + (mazeHearts-1)*mazeHeartGap + 2*mazeBoxPad
	h := 8*mazeHeartS + 2*mazeBoxPad
	return R(screenW-16-w, screenH-16-h-float64(i)*(h+mazeBoxGap), w, h)
}

// mazeHearts draws the hearts of every player (over the fog, with the HUD).
func (g *Game) mazeHearts(dst *ebiten.Image) {
	s := g.maze
	if s == nil || !g.mazeFogOn() || g.bandOn() { // in the band: the hearts of each player
		return
	}
	for i, p := range g.players() {
		if p == nil {
			continue
		}
		b := mazeHeartsRect(i)
		fillRect(dst, b.X, b.Y, b.W, b.H, rgba(0x08060f, 175))
		edge := rgba(0x6a5a9a, 190)
		if i == 1 {
			edge = rgba(0xc85a6a, 190)
		}
		fillRect(dst, b.X, b.Y, b.W, 1, edge)
		fillRect(dst, b.X, b.Y+b.H-1, b.W, 1, edge)
		fillRect(dst, b.X, b.Y, 1, b.H, edge)
		fillRect(dst, b.X+b.W-1, b.Y, 1, b.H, edge)
		for k := 0; k < mazeHearts; k++ {
			x := b.X + mazeBoxPad + float64(k)*(mazeHeartW*mazeHeartS+mazeHeartGap)
			col := rgb(0xe83a58)
			if k >= s.hp[minI(i, 1)] {
				col = rgb(0x3a2a3a)
			} else if s.imm[minI(i, 1)] > 0 && int(g.time*10)%2 == 0 {
				col = rgb(0xffb0c0)
			}
			for r, row := range mazeHeartRows {
				for c := 0; c < len(row); c++ {
					if row[c] == '#' {
						fillRect(dst, x+float64(c)*mazeHeartS, b.Y+mazeBoxPad+float64(r)*mazeHeartS, mazeHeartS, mazeHeartS, col)
					}
				}
			}
		}
	}
}
