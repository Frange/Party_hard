package game

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// THE PARTY CARD of the start (drawn by drawHUD while g.titleT > 0), top centre: since v1.9.207 a dark see-through BOX
// with a border (the style of the Battle Royal card, royale_intro.go) that holds the big name of the party, the small
// line with the kind of party and the style of its music and, in a medal party, the OBJECTIVE of the party in a full
// sentence (the one of the party list: "Objetivo: Esconde 3 cuerpos"; the HUD chip keeps its short form after it).
// Before the box the title fell over the neon sign of the house and the small line over the guests, with no paper.
// Rule of the margins: the box keeps >= startCardEdge px from the HUD panel on the left, from the "?" button (and the
// trophy counter) on the right and from the top edge, in Spanish and in English; the texts keep startCardPadX/Y px
// inside it. A name too long for the big size (scale 4) is drawn one size smaller.

const (
	levelTitleGap = 12.0 // (the news box of the bottom keeps this from the HUD panel: leveltitle_test.go)
	startCardEdge = 16.0 // the box to the HUD panel, to the "?" button and to the top edge
	startCardPadX = 14.0 // the texts inside the box, left and right
	startCardPadY = 10.0 // ...and top and bottom
	startCardRowH = 16.0 // the step of the small lines: the cell of the font, so two lines never share a row
)

// startCardMaxW: the widest the box may be: centred on the screen and startCardEdge px clear of the HUD panel (left)
// and of the "?" button (right, help.go).
func startCardMaxW() float64 {
	return 2 * math.Min(screenW/2-(hudX+hudW+startCardEdge), helpBtnX-startCardEdge-screenW/2)
}

// levelTitleRoom: the width a text of the card (the title with its outline, a small line) may take inside the box.
func levelTitleRoom() float64 { return startCardMaxW() - 2*startCardPadX }

// levelTitleSpan: the width the title takes at that scale, outline included (it reaches pxOff left, 2*pxOff right:
// counted on both sides, so the centred text is clear of the border whatever side is wider).
func (g *Game) levelTitleSpan(s string, scale float64) float64 {
	return g.textW(s, scale) + 4*pxOff(pxScale(scale))
}

// levelTitleScale: 4, or the biggest smaller size that fits in levelTitleRoom (never below 2).
func (g *Game) levelTitleScale(s string) float64 {
	for sc := 4.0; sc > 2; sc-- {
		if g.levelTitleSpan(s, sc) <= levelTitleRoom() {
			return sc
		}
	}
	return 2
}

// levelCardLines: the small line of the party card (the kind of party and the style of its music), split in two at
// " · " when it does not fit in levelTitleRoom in one line.
func (g *Game) levelCardLines() []string {
	line := g.partyCardLine()
	if line == "" || g.isHell() { // hell: only its name (the card stays short, clear of the throne)
		return nil
	}
	if g.textW(line, 1) <= levelTitleRoom() {
		return []string{line}
	}
	if i := strings.Index(line, " · "); i > 0 {
		return []string{line[:i], line[i+len(" · "):]}
	}
	return []string{line}
}

// startCardGoal: the objective line of the card ("Objetivo: Esconde 3 cuerpos", the same sentence as the party list,
// thumbs.go), only in a party that gives a medal; "" in every other one (RETO DE HOY, random, stealth, editor, bonus
// parties, the island, hell). Cut with "..." if a translation ever outgrows the box.
func (g *Game) startCardGoal() string {
	if !g.partyMedalOn() {
		return ""
	}
	return g.barCut(objGoalLine(g.lvl.Def.Icon), levelTitleRoom())
}

// startCard: where everything of the party card goes this frame.
type startCard struct {
	x, y, w, h float64 // the box
	title      string
	scale      float64 // of the title (whole)
	titleY     float64 // the y bigText gets
	lines      []string
	lineY      float64 // the y of the first small line (drawTextC), then every startCardRowH
	goal       string  // "" = none
	goalY      float64
}

// startCardLayout: the box sized to its texts (never wider than startCardMaxW), centred, its top at levelTitleY.
func (g *Game) startCardLayout() startCard {
	c := startCard{title: g.lvl.Def.Title, lines: g.levelCardLines(), goal: g.startCardGoal(), y: levelTitleY}
	if g.bandOn() {
		c.y = math.Max(c.y, bandH+12) // under the band (topband.go)
	}
	c.scale = pxScale(g.levelTitleScale(c.title))
	if g.isHell() && c.scale > 3 { // hell: one size smaller, so the box ends where the bare title used to (clear of Satan on his throne)
		c.scale = 3
	}
	off := pxOff(c.scale)
	inner := g.levelTitleSpan(c.title, c.scale)
	for _, l := range c.lines {
		inner = math.Max(inner, g.textW(l, 1)+1)
	}
	if c.goal != "" {
		inner = math.Max(inner, g.textW(c.goal, 1)+1)
	}
	c.w = math.Min(startCardMaxW(), float64(int(math.Ceil(inner)+1)&^1)+2*startCardPadX) // even: centred on whole pixels
	c.x = math.Round(screenW/2 - c.w/2)
	// the title: its outline starts startCardPadY under the top of the box (the ink of the font is rows 3..13 of its cell)
	c.titleY = c.y + startCardPadY + off - fontInkTop*c.scale
	y := c.titleY + 16*c.scale // the small lines start under the cell of the title (its outline ends over it)
	c.lineY = y
	y += float64(len(c.lines)) * startCardRowH
	if c.goal != "" {
		c.goalY = y
		y += startCardRowH
	}
	bottom := c.titleY + (fontInkTop+fontInkRows)*c.scale + 2*off // title only: the end of its outline and shadow
	if len(c.lines) > 0 || c.goal != "" {
		bottom = y - (16 - fontInkTop - fontInkRows) + 1 // the ink of the last small line and its shadow
	}
	c.h = math.Ceil(bottom + startCardPadY - c.y)
	return c
}

// startCardRect: the box of the party card (what else is drawn at the top keeps clear of it while g.titleT > 0).
func (g *Game) startCardRect() (x, y, w, h float64) {
	c := g.startCardLayout()
	return c.x, c.y, c.w, c.h
}

// drawLevelTitle: the party card, fading out with g.titleT: the box, the title (orange with a dark outline), the
// small line(s) and the objective in gold.
func (g *Game) drawLevelTitle(dst *ebiten.Image) {
	a := math.Min(1, g.titleT)
	c := g.startCardLayout()
	g.recPanel(c.x, c.y, c.w, c.h)
	fillRect(dst, c.x, c.y, c.w, c.h, rgba(0x08060f, uint8(215*a)))
	edge := fa(rgb(0xe040a0), a)
	fillRect(dst, c.x, c.y, c.w, 2, edge)
	fillRect(dst, c.x, c.y+c.h-2, c.w, 2, edge)
	fillRect(dst, c.x, c.y, 2, c.h, edge)
	fillRect(dst, c.x+c.w-2, c.y, 2, c.h, edge)
	g.bigText(dst, c.title, screenW/2, c.titleY, fa(color.RGBA{255, 150, 30, 255}, a), fa(color.RGBA{90, 30, 0, 255}, a), c.scale)
	y := c.lineY
	for _, line := range c.lines {
		g.drawTextC(dst, line, screenW/2, y, fa(color.RGBA{200, 190, 230, 255}, a), 1)
		y += startCardRowH
	}
	if c.goal != "" {
		g.drawTextC(dst, c.goal, screenW/2, c.goalY, fa(rgb(0xf0c030), a), 1)
	}
}

// levelTitleY: the top of the party card (level with the HUD panel and the "?" button).
const levelTitleY = startCardEdge

// levelTitleBottom: the lowest y the party card (its box) reaches; what is drawn under it at the top centre starts
// lower while it is up (the festival banner, the counter of the Battle Royal).
func (g *Game) levelTitleBottom() float64 {
	_, y, _, h := g.startCardRect()
	return y + h
}

// msgBox: the box of the news line of the party, as the message bar paints it.
type msgBox struct {
	x, y, w, h float64
	lines      []string // already translated when wrapped (one line: the text as given)
}

// msgBoxes: the news line on screen (v1.7.0, owner): ONE box at most, in the message bar at the very bottom
// (msgbar.go), and only while the news has the bar (the hint of the start and the cards go first). It used to be a
// pile of boxes under the party card at the top.
func (g *Game) msgBoxes() []msgBox {
	it := g.barItemNow()
	if it.kind != barMsg {
		return nil
	}
	x, y, w, h := g.barRect(it)
	b := msgBox{x: x, y: y, w: w, h: h}
	for _, l := range it.lines {
		b.lines = append(b.lines, l.s)
	}
	return []msgBox{b}
}

// drawMsgBoxes: the box of msgBoxes (the message bar, when it shows a news line).
func (g *Game) drawMsgBoxes(dst *ebiten.Image) {
	if len(g.msgBoxes()) > 0 {
		g.drawMsgBar(dst)
	}
}
