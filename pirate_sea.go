package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// The sea of the BARCO PIRATA moves (v1.4.0; v1.7.0 a stormy night): whitecaps rise and break on the open water (the
// dolphins, fins and the breaching shark are sealife.go's); the lightning, the ghost ship, the fog and the kraken are
// in pirate_night.go. Its own table (not in ambientPlan, which keeps 10-14 levels): built once per
// level like bgFor, drawn by drawBackAnim (ambient.go) right after the sea sky; nothing allocated per frame.

var pirSeaCur *bgLevel

// pirSeaCount: what the bay drew in the last frame (tests read it).
var pirSeaCount int

func pirSeaFor(def *LevelDef) *bgLevel {
	if pirSeaCur != nil && pirSeaCur.def == def {
		return pirSeaCur
	}
	b := &bgLevel{def: def, fx: bgCrests}
	rng := rand.New(rand.NewSource(titleSeed(def.Title) + 11))
	for try := 0; try < 1400 && len(b.crests) < 190; try++ {
		x, y, w := 6+rng.Float64()*930, pirHor+6+rng.Float64()*(540-pirHor-10), 8+rng.Float64()*10
		if pirateNotSea(x, y, 18) || pirateNotSea(x+w, y, 18) || pirateNotSea(x+w/2, y, 18) {
			continue
		}
		b.crests = append(b.crests, bgCrest{x, y, w, rng.Float64() * 6.28})
	}
	pirSeaCur = b
	return b
}

// drawPirateSea: the waves, the dolphin and the fin of the pirate bay (nothing on any other level).
func (g *Game) drawPirateSea(dst *ebiten.Image) {
	def := g.lvl.Def
	if !pirateBay(def) { // not def.Shape == nil: the pirate level that reaches the game has no Shape func (pirateNotSea does not need it)
		return
	}
	pirSeaCount = 0
	n0 := bgCount // like the sea sky (seasky.go) this is not part of the plan's count; pirSeaCount counts it instead
	b := pirSeaFor(def)
	t := g.time
	ox, oy := g.camI.X, g.camI.Y
	g.drawPirateSky(dst, t, ox, oy) // the lightning and the ghost ship (pirate_night.go)
	for _, c := range b.crests {    // the storm swell: whitecaps that rise, break and fade
		k := 0.5 + 0.5*math.Sin(t*0.9+c.ph)
		x := c.x + math.Round(6*math.Sin(t*0.45+c.ph))
		bgRect(dst, x+ox, c.y+oy, c.w, 1, bgCol(0xc8, 0xd4, 0xf0, 18+70*k))
		if k > 0.75 {
			bgRect(dst, x+2+ox, c.y-1+oy, c.w-4, 1, bgCol(0xe8, 0xf0, 0xff, 120*(k-0.75)*4))
		}
		bgRect(dst, x+2+ox, c.y+2+oy, c.w-3, 1, bgCol(0x04, 0x08, 0x18, 14+40*k))
		pirSeaCount++
	}
	// the dolphin, the fins and the breaching shark are in sealife.go (drawSeaLife), shared with the cruise
	g.drawPirateFog(dst, t, ox, oy)    // fog drifting over the water (pirate_night.go)
	g.drawPirateKraken(dst, t, ox, oy) // the kraken, when it comes (pirate_night.go)
	bgCount = n0
}

func boolSide(dir, w float64) float64 {
	if dir > 0 {
		return w - 1
	}
	return 0
}
