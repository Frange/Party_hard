package game

import (
	"image/color"
	"strings"
)

// ---------------------------------------------------------------------------
// MENU TIER: the main menu changes colour with the progress.
//   0 normal  1 bronze (the story is finished: every campaign party won)
//   2 silver (and every trophy, the legend included)  3 gold (EVERYTHING: COMPLETADO 100 %, completion.go)
// (the legend trophy comes by itself with the others, so "every trophy" is the silver step and gold needs the rest:
// characters, VIPs, killers, cops and the whole shop.)
// Pure functions + one method that reads Progress. Used by the menu colours, the slogan, the title under the
// logo, the completion block (completion.go) and the menu music.
// ---------------------------------------------------------------------------

const (
	tierNormal = iota
	tierBronze
	tierSilver
	tierGold
)

// menuTierOf: finished = every campaign party won; trophies = every trophy OR the whole shop (the callers pass
// "trophies || shop"); everything = completion 100 %. The user's definition: bronze = the campaign is finished,
// silver = it plus every trophy or the whole shop, gold = everything at 100 %.
func menuTierOf(finished, trophies, everything bool) int {
	switch {
	case !finished:
		return tierNormal
	case everything:
		return tierGold
	case trophies:
		return tierSilver
	}
	return tierBronze
}

// gameFinished: every campaign party was won at least once (the story is over).
func (g *Game) gameFinished() bool {
	return campaignN > 0 && g.careerLevelsDone() >= campaignShown()
}

// debugMenuTier: DEBUG row "Estado del menú" (0 = what the save says, 1..4 = normal/bronze/silver/gold). Never saved.
func (g *Game) menuTier() int {
	if g.dbg.tier > 0 {
		return g.dbg.tier - 1
	}
	t := menuTierOf(g.gameFinished(), g.allTrophies() || g.shopComplete(), g.complFull())
	if t > g.progress.MenuTier { // the best tier ever reached is kept (medals.go: a new trophy never takes it away)
		g.progress.MenuTier = t
	}
	return maxI(t, clampI(g.progress.MenuTier, tierNormal, tierGold))
}

var complFullCache struct {
	n int
	v bool
}

// complFull: completion is 100 % (re-read every 30 calls: it walks the album and the shop, and the menu asks every frame).
func (g *Game) complFull() bool {
	if complFullCache.n%30 == 0 {
		complFullCache.v = complPercent(g.complParts()) >= 100
	}
	complFullCache.n++
	return complFullCache.v
}

// menuTierColors: the normal and the highlighted colour of the menu rows.
func menuTierColors(tier int) (col, hot color.RGBA) {
	switch tier {
	case tierBronze:
		return rgb(0xc88048), rgb(0xf4b880)
	case tierSilver:
		return rgb(0x98aecf), rgb(0xe0ecff)
	case tierGold:
		return rgb(0xe0b030), rgb(0xfff0a0)
	}
	return rgb(0x3fb59a), rgb(0xff6a8a)
}

// menuTierTitle: the line under the logo (nothing before the story is finished); only gold is the legend.
func menuTierTitle(tier int) (s string, c color.RGBA) {
	switch tier {
	case tierBronze:
		return "★ PESADILLA DEL VECINDARIO ★", rgb(0xd89058)
	case tierSilver:
		return "★ TERROR DE LA FIESTA ★", rgb(0xd8e0ec)
	case tierGold:
		return "★ LEYENDA DE LA FIESTA ★", rgb(0xffe070)
	}
	return "", color.RGBA{}
}

// menuModeName: the name of the mode shown under the trophy case (Spanish; tr() translates it). The code calls the
// first mode "normal"; the player sees "Básico".
func menuModeName(tier int) string {
	switch tier {
	case tierBronze:
		return "MODO BRONCE"
	case tierSilver:
		return "MODO PLATA"
	case tierGold:
		return "MODO ORO"
	}
	return "MODO BÁSICO"
}

// menuModeNameShown: is the name of the mode drawn? (v1.9.207) Not while the basic mode is the only one the player has: a "MODO BÁSICO"
// with nothing to tell it from only raised the question. The other modes always show theirs, and the basic one shows it once some other
// mode was reached (it can only be seen then through the DEBUG row or -menumode, which never touch the save).
func (g *Game) menuModeNameShown(tier int) bool {
	if tier > tierNormal {
		return true
	}
	if g.dbg.tier == 0 { // the real mode is the basic one (menuTier never goes down): there is no other
		return false
	}
	return g.progress.MenuTier > tierNormal || menuTierOf(g.gameFinished(), g.allTrophies() || g.shopComplete(), g.complFull()) > tierNormal
}

// Where the name goes: centred under the window sill (the window is x 340-696, its sill ends at y 218), 8 px under it, over
// the bed (y 250) and clear of the 2P speech bubbles (x 700+ and x < 400, y 200-300) and of the menu message (y 262).
const menuModeNameX, menuModeNameY = 518.0, 228.0

// menuModeAxis: the vertical axis the name of the mode, its slogan and the menu message hang from (all three centred on
// it, so they read as one block): the middle of the window over the one bed, the middle of the two beds in 2 players
// (v1.9.2: the slogan used to hang from x=640 and the name from 518, so the block looked off-centre).
func menuModeAxis(two bool) float64 {
	if !two {
		return menuModeNameX
	}
	b := menuBedsX(true)
	return float64(int((b[0][0] + b[1][1]) / 2))
}

// parseMenuMode: the value of -menumode (normal|bronce|plata|oro, also bronze/silver/gold/0..3) as a tier.
func parseMenuMode(s string) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "normal", "0":
		return tierNormal, true
	case "bronce", "bronze", "1":
		return tierBronze, true
	case "plata", "silver", "2":
		return tierSilver, true
	case "oro", "gold", "3":
		return tierGold, true
	}
	return 0, false
}

// shopComplete: every buyable item of the shop is owned (the same list as the completion block and the trophy "toda la tienda").
func (g *Game) shopComplete() bool {
	got, all := 0, 0
	for _, p := range g.complParts() {
		if p.one == "1 de tienda" {
			got, all = p.got, p.all
		}
	}
	return all > 0 && got >= all
}

// menuLogoColors: the top and bottom colours of the logo letters in a mode (the same metal as the rows).
func menuLogoColors(tier int) (top, bot color.RGBA) {
	col, hot := menuTierColors(tier)
	return hot, col
}
