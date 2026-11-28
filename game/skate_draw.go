package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Drawing of the boards (the hooks of drawPlayerOne and of the draw list are one line each in draw.go).

var skateSpinOrder = [4]Dir{DirDown, DirLeft, DirUp, DirRight}

// skatePose: the rider stands still on the board (no stride) and turns round in the spins (360, 540, 720). The swing of the
// board (the blow) keeps the idle pose: it is the board that moves (skateDrawOver).
func (g *Game) skatePose(p *Player, anim int, phase float64, pdir Dir) (int, float64, Dir) {
	r := g.skateRider(p)
	if r == nil || !r.on {
		return anim, phase, pdir
	}
	if p.danceT > 0 {
		return anim, phase, pdir
	}
	if r.spinT > 0 && r.spinDur > 0 {
		start := 0
		for i, d := range skateSpinOrder {
			if d == r.spinDir {
				start = i
			}
		}
		prog := 1 - r.spinT/r.spinDur
		pdir = skateSpinOrder[(start+int(prog*4*r.spinK))%4]
	}
	return AnimIdle, 0, pdir
}

func skView(d Dir) int {
	if d == DirLeft || d == DirRight {
		return skViewSide
	}
	return skViewFront
}

// skateTilt: the board of a rider as the tricks bend it (pure, for the drawing and the tests): tilt in radians (+ = nose up),
// the scale of the deck across (sx) and along its height (sy), the lift of the board over the feet and the sideways wobble.
type skateLook struct {
	tilt, sx, sy, lift, wob float64
	mastTilt, mastSx        float64
	front                   bool // the deck seen end-on (a boardslide)
}

func (r *skRider) look(t float64) skateLook {
	l := skateLook{sx: 1, sy: 1, mastSx: 1}
	prog := 0.0
	if r.trickD > 0 {
		prog = math.Max(0, math.Min(1, 1-r.trickT/r.trickD))
	}
	if r.hitT > 0 { // the blow: the nose of the board kicks up in front of him and back down
		l.tilt = 0.9 * math.Sin(math.Pi*(1-r.hitT/skateHitT))
	}
	switch {
	case r.grindT > 0:
		l.wob = math.Round(math.Sin(t*38) * 1)
		switch r.grindK {
		case stBoardslide:
			l.front = true
		case stTailslide:
			l.tilt = 0.32
		case stNosegrind:
			l.tilt = -0.32
		}
	case r.manualT > 0:
		if r.manualK == stNoseManual {
			l.tilt = -0.42
		} else {
			l.tilt = 0.42
		}
		l.wob = math.Round(math.Sin(t*14) * 1)
	case r.trickT > 0:
		switch r.trick {
		case stKickflip:
			if r.kind == 1 { // tailwhip: the deck swings round the stem
				l.sx = math.Cos(2 * math.Pi * prog)
			} else {
				l.sy = math.Cos(2 * math.Pi * prog)
			}
		case stHeelflip:
			if r.kind == 1 { // barspin: the handlebar turns
				l.mastSx = math.Cos(2 * math.Pi * prog)
			} else {
				l.sy = math.Cos(-2 * math.Pi * prog)
				l.tilt = -0.25 * math.Sin(2*math.Pi*prog)
			}
		case stGrab:
			if r.kind == 1 { // no hands: the handlebar tips back
				l.mastTilt = -0.4
			} else {
				l.lift, l.tilt = 5, 0.5
			}
		}
	}
	return l
}

// skateDrawUnder draws the deck (and the handlebar when it is behind the rider) and returns the jump height as yoff.
func (g *Game) skateDrawUnder(dst *ebiten.Image, p *Player, pos Vec, pdir Dir) float64 {
	r := g.skateRider(p)
	if r == nil || !r.on {
		return 0
	}
	cx, cy := g.wx(pos.X), g.wy(pos.Y)
	yoff := -r.height()
	if r.grindT > 0 {
		yoff -= 3 // on the edge of the bench
	}
	if r.manualT > 0 && r.manualK == stManual {
		yoff -= 1
	}
	l := r.look(g.time)
	view := skView(pdir)
	if l.front {
		view = 1 - view
	}
	skateDrawPieceT(dst, skateSprite(r.kind, view, skPartBase, r.col), cx+l.wob, cy+2+yoff-l.lift, pdir == DirLeft, l.tilt, l.sx, l.sy)
	if r.kind == 1 && pdir == DirUp {
		skateDrawPieceT(dst, skateSprite(r.kind, skViewFront, skPartMast, r.col), cx, cy-9+yoff, false, l.mastTilt, l.mastSx, 1)
	}
	return yoff
}

// skateDrawOver draws the handlebar in front of the rider and the swoosh of the blow.
func (g *Game) skateDrawOver(dst *ebiten.Image, p *Player, pos Vec, pdir Dir, yoff float64) {
	r := g.skateRider(p)
	if r == nil {
		return
	}
	cx, cy := g.wx(pos.X), g.wy(pos.Y)
	if r.on && r.kind == 1 {
		l := r.look(g.time)
		switch pdir {
		case DirDown:
			skateDrawPieceT(dst, skateSprite(r.kind, skViewFront, skPartMast, r.col), cx, cy-9+yoff, false, l.mastTilt, l.mastSx, 1)
		case DirLeft, DirRight:
			dx := 9.0
			if pdir == DirLeft {
				dx = -9
			}
			skateDrawPieceT(dst, skateSprite(r.kind, skViewSide, skPartMast, r.col), cx+dx, cy-1+yoff, pdir == DirLeft, l.mastTilt, l.mastSx, 1)
		}
	}
	if r.on && r.hitT > 0 { // the arc of the swing: white dots in front of him, growing with the blow
		prog := 1 - r.hitT/skateHitT
		v := dirVec(r.hitDir)
		base := math.Atan2(v.Y, v.X)
		for k := 0; k <= 5; k++ {
			if float64(k)/5 > prog+0.15 {
				break
			}
			a := base + (-0.9 + 1.8*float64(k)/5)
			rad := 17.0
			x, y := math.Round(cx+math.Cos(a)*rad), math.Round(cy-12+yoff+math.Sin(a)*rad*0.8)
			fillRect(dst, x-1, y-1, 2, 2, hx(0xffffff))
		}
	}
}

// skateDrawMsg: the sign of the trick (or the controls hint) over his head, crisp and centred, inside the screen.
func (g *Game) skateDrawMsg(dst *ebiten.Image, p *Player, pos Vec, yoff float64) {
	r := g.skateRider(p)
	if r == nil {
		return
	}
	cx, cy := g.wx(pos.X), g.wy(pos.Y)
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	switch {
	case r.msgT > 0 && r.msg != "":
		g.skateBubble(dst, r.msg, cx, cy-charH*sc-18+yoff, hx(0xffe060))
	case r.on && r.hintT > 0:
		i := g.playerIndex(p)
		h := fmt.Sprintf(tr("%s: truco · %s: golpe · %s: bajar"), actionHintFor(actInteract, i), actionHintFor(actAttack, i), actionHintFor(actDance, i))
		if int(r.hintT/3.5)%2 == 0 { // second half: how the tricks go
			e := actionHintFor(actInteract, i)
			h = fmt.Sprintf(tr("%s: ollie · en el aire: %s giros · CORRER+%s: flips"), e, e, e)
		}
		g.skateBubble(dst, h, cx, cy-charH*sc-18+yoff, hx(0xffffff))
	}
}

// skateFlipImg: the buffer a rider is drawn in while he does a loop (backflip / frontflip), screen sized, made once.
var skateFlipImg *ebiten.Image

// skateFlipTarget: where to draw the rider: the screen, or the buffer during a loop.
func (g *Game) skateFlipTarget(screen *ebiten.Image, p *Player) *ebiten.Image {
	r := g.skateRider(p)
	if r == nil || !r.on || r.trickT <= 0 || (r.trick != stBackflip && r.trick != stFrontflip) {
		return screen
	}
	b := screen.Bounds()
	if skateFlipImg == nil || skateFlipImg.Bounds().Dx() != b.Dx() || skateFlipImg.Bounds().Dy() != b.Dy() {
		skateFlipImg = ebiten.NewImage(b.Dx(), b.Dy())
	}
	skateFlipImg.Clear()
	return skateFlipImg
}

// skateFlipAngle: the angle of the loop at progress prog (12 steps, crisp), facing d. Backflip turns against the travel.
func skateFlipAngle(id int, d Dir, prog float64) float64 {
	a := 2 * math.Pi * math.Floor(prog*12) / 12
	if id == stBackflip {
		a = -a
	}
	if d == DirLeft {
		a = -a
	}
	return a
}

// skateFlipFlush draws the buffer rotated round his body onto the screen (no-op when tgt is the screen).
func (g *Game) skateFlipFlush(screen, tgt *ebiten.Image, p *Player, pos Vec, pdir Dir, yoff float64) {
	if tgt == screen {
		return
	}
	r := g.skateRider(p)
	px, py := math.Round(g.wx(pos.X)), math.Round(g.wy(pos.Y)-14+yoff)
	const half = 52
	rect := image.Rect(int(px)-half, int(py)-half, int(px)+half, int(py)+half).Intersect(tgt.Bounds())
	if rect.Empty() {
		return
	}
	prog := math.Min(1, 1-r.trickT/r.trickD)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-(px - float64(rect.Min.X)), -(py - float64(rect.Min.Y)))
	op.GeoM.Rotate(skateFlipAngle(r.trick, pdir, prog))
	op.GeoM.Translate(px, py)
	screen.DrawImage(tgt.SubImage(rect).(*ebiten.Image), op)
}

// skateBubble: a short message in a box above (cx, y), crisp and centred (bubbleFor + textInBox).
func (g *Game) skateBubble(dst *ebiten.Image, txt string, cx, y float64, col color.RGBA) {
	w, h := g.bubbleFor(txt, 1, 6, 4, true)
	x, y := math.Round(cx-w/2), math.Round(y-h)
	if sw := float64(dst.Bounds().Dx()); sw > w+32 { // 16 px of margin to the edges of the screen
		x = math.Max(16, math.Min(x, sw-16-w))
	}
	fillRect(dst, x-1, y-1, w+2, h+2, hx(0xf4f4f4))
	fillRect(dst, x, y, w, h, hx(0x1c1c26))
	g.textInBox(dst, txt, x, y, w, h, col, 1, true)
}

// skateItems adds the boards lying on the floor to the draw list.
func (g *Game) skateItems(dst *ebiten.Image, items []drawItem) []drawItem {
	for _, it := range g.skate.items {
		it := it
		items = append(items, drawItem{it.pos.Y, func() {
			if it.ttl < 10 && int(g.time*6)%2 == 0 {
				return // blinks before it vanishes
			}
			cx, cy := g.wx(it.pos.X), g.wy(it.pos.Y)
			fillShadow(dst, cx, cy, 1.2)
			skateDrawPiece(dst, skateSprite(it.kind, skViewSide, skPartBase, it.col), cx, cy+2, false)
			if it.kind == 1 {
				skateDrawPiece(dst, skateSprite(it.kind, skViewSide, skPartMast, it.col), cx+9, cy-1, false)
			}
			bob := math.Round(math.Sin(g.time*4) * 2)
			fillRect(dst, cx-1, cy-30+bob, 3, 3, hx(0xffe060))
			for _, pl := range g.players() {
				if !g.skateOn(pl) && !pl.dead && dist(pl.pos, it.pos) < 46 && g.skateNearest(pl) == it { // only the board he would take
					g.skateBubble(dst, fmt.Sprintf(tr("%s: coger"), actionHintFor(actInteract, g.playerIndex(pl))), cx, cy-36+bob, hx(0xffffff))
					break
				}
			}
		}})
	}
	return items
}

// skateNearest: the board a player would pick up with E (within skatePickR... or the nearest one for the hint).
func (g *Game) skateNearest(p *Player) *skItem {
	var best *skItem
	bd := 1e9
	for _, it := range g.skate.items {
		if d := dist(p.pos, it.pos); d < bd {
			best, bd = it, d
		}
	}
	return best
}
