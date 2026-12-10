package game

import (
	"fmt"
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// BATTLE ROYAL (v1.9.204, v1.9.205, bonus party, index royaleIdx, icon "royale"): 600 people on an open plaza, everybody against everybody
// and against you; the last one standing wins. This file is the map; the rules are royale_play.go, the way they fight
// royale_ai.go, the two-player duel royale_duel.go, the objective card royale_intro.go and the texts royale_text.go.
//
// The map (v1.9.205): an open plaza with NOTHING in it: no walls, no fence, no furniture, no props, no place to hide.
// The enclosure is not solid (royaleClamp, below, keeps everybody inside). Since v1.9.207 it is drawn as a real arena:
// a court with its lines, a striped kerb where the enclosure ends and a grandstand around it, all of it one picture
// painted once by code (royale_arena.go). The world is one screen (960x540) like every other party of the game.
// ---------------------------------------------------------------------------

const (
	royaleTitle = "BATTLE ROYAL"
	royaleSeed  = 4202
)

// royaleCount: the people of the party (an EXPLICIT exception of the user to the 65-70 guest cap, he asked for 600: a test).
// If the machines cannot take it lower it here (nothing else depends on the number); measured numbers are in the CHANGELOG.
const royaleCount = 600

// The enclosure: nothing is drawn (no walls, no fence), but nobody can leave this rectangle (royaleClamp). The top is
// under the HUD panel, the bottom above the help line.
const (
	royArenaX0 = 24.0
	royArenaY0 = 120.0
	royArenaX1 = 936.0
	royArenaY1 = 510.0
)

// royaleLevel: the definition the campaign keeps.
func royaleLevel() *LevelDef {
	d := genNamed("plaza", royaleSeed, royaleTitle)
	return royaleDress(d)
}

// royaleDress: the plaza turned into the arena (also used by the tests on any plaza).
func royaleDress(d *LevelDef) *LevelDef {
	d.Title = royaleTitle
	d.Intro = fmt.Sprintf("%d personas, todos contra todos. Solo uno queda en pie.", royaleCount)
	d.Police, d.Sky, d.Guests = "none", "none", 10
	d.Day, d.Tint = true, color.RGBA{}
	d.Performers, d.Guards, d.Animals, d.Dance = nil, nil, nil, nil
	d.CarFrom, d.CarTo = Vec{-80, 530}, Vec{-40, 530}
	// open ground all over, with a subtle line on the floor where the enclosure ends; no walls, no props: nowhere to hide
	d.Floors = []Floor{F(0, 0, 960, 540, "cobble")}
	x0, y0, w, h := royArenaX0, royArenaY0, royArenaX1-royArenaX0, royArenaY1-royArenaY0
	d.Floors = append(d.Floors, F(x0-6, y0-6, w+12, 2, "marble"), F(x0-6, y0+h+4, w+12, 2, "marble"),
		F(x0-6, y0-6, 2, h+12, "marble"), F(x0+w+4, y0-6, 2, h+12, "marble"))
	d.Walls = nil
	d.Props = nil
	d.Doors = nil
	d.PaintBG, d.BGImg = royaleBG, nil // the arena, painted once by code (royale_arena.go)
	d.Start = Vec{480, 430}
	d.Roam = []Rect{R(royArenaX0+16, royArenaY0+16, royArenaX1-royArenaX0-32, royArenaY1-royArenaY0-32)}
	d.Icon = royaleIcon
	return d
}

func init() { bonusBuild[royaleIcon] = royaleLevel }

// royTestNoClamp: the tests of the invisible solids alone (without the hard clamp).
var royTestNoClamp bool

var royWalledLvl *Level

// royaleWallOnce: royaleWall once per level built (the tests arm the same level more than once).
func (g *Game) royaleWallOnce() {
	if g.lvl != nil && g.lvl != royWalledLvl {
		royWalledLvl = g.lvl
		g.royaleWall()
	}
}

// royaleWall: the invisible solids all round the arena (added to the level when the party is armed): the walking code
// (players, guests, the nav grid) stops against them; the hard clamp of royaleClamp is the last word.
func (g *Game) royaleWall() {
	l := g.lvl
	const t = 80.0
	rs := []Rect{
		{-t, -t, 960 + 2*t, t + royArenaY0 - 3},               // north: walkable y >= royArenaY0
		{-t, royArenaY1 + 2, 960 + 2*t, 540 + t},              // south: walkable y <= royArenaY1
		{-t, -t, t + royArenaX0 - 4, 540 + 2*t},               // west: walkable x >= royArenaX0
		{royArenaX1 + 4, -t, 960 + t - royArenaX1, 540 + 2*t}, // east
	}
	l.solidsP = append(l.solidsP, rs...)
	l.solidsN = append(l.solidsN, rs...)
	l.initNav()
}

// royaleClamp: the last word, every frame (a deferred call of updatePlay): the feet of every player and every guest on his
// feet are inside the enclosure, whatever pushed them (a knock-back, a step too long, a teleport, a scooter, a dance).
func (g *Game) royaleClamp() {
	if g.royale == nil || royTestNoClamp {
		return
	}
	for _, p := range g.players() {
		if p != nil {
			p.pos = royClampVec(p.pos)
		}
	}
	for _, gu := range g.guests {
		if gu.roy != nil && !gu.out() {
			gu.pos = royClampVec(gu.pos)
		}
	}
}

func royClampVec(p Vec) Vec {
	if p.X != p.X || p.Y != p.Y { // NaN
		return Vec{(royArenaX0 + royArenaX1) / 2, (royArenaY0 + royArenaY1) / 2}
	}
	return Vec{math.Min(math.Max(p.X, royArenaX0), royArenaX1), math.Min(math.Max(p.Y, royArenaY0), royArenaY1)}
}

func royInside(p Vec) bool {
	return p.X >= royArenaX0 && p.X <= royArenaX1 && p.Y >= royArenaY0 && p.Y <= royArenaY1
}
