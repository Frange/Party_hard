package main

import (
	"image/color"
	"math/rand"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// HORA DEL DÍA (v1.4.1, idea approved by the owner): the same open-air party may be played by DAY, at DUSK or by
// NIGHT, depending on the party (own dice, todDice: never g.rng, so nothing else moves).
//
//   - WHICH PARTIES: only the open-air venues of todLevels (sky "none", floor almost all in the open). Never the
//     interiors (house, discos, casino, cinema, hockey, birthday house, train station), never the parties whose
//     night (or sunset) is baked in their art or their title (MIAMI BEACH sunset sky, the city sky of GLOW NEON and
//     ROOFTOP, the moon over PARÍS and its "París de noche" hint, CRUCERO NOCTURNO, CEMENTERIO), never the BARCO PIRATA (painted sea sky), the space station or the
//     secret island. Never in STEALTH, RETO DE HOY (the same for everybody) or the random-mode extras.
//   - HOW OFTEN: todNativeP of the parties keep their usual look; the rest are split half and half between the two
//     other times of day.
//   - THE LOOK (drawLighting, draw.go): DAY = the daylight wash of the day parties (the ITALIA one); DUSK = no night
//     layer, a soft warm orange wash (todDuskCol, todDuskA) and the lamps glow as by day; NIGHT = the night layer of the
//     night parties (nightWash, the SAME alpha limits 70..112 that keep every night level playable) with the lamps,
//     the neons, the DJ booth / stage and the dance floor as local lights (todLights). A party that keeps its own
//     time looks EXACTLY as before.
//   - EVENTS: the dawn (weather.go) only comes to a party played at night; a storm can come at any time of day (only
//     a 7 % shade); the blackout is as before (it already happened in the day parties). The torch guard
//     (pe_flashlight.go) only comes to a party played at night.
//   - GAMEPLAY: none. The sight of guests, guards and cameras, collisions and the rest are the same at any time of
//     day (decided on purpose: "afecta lo mínimo"); only the torch guard depends on it. Nothing is saved; no HUD mark.
//
// Debug: -timeofday day|dusk|night forces it in the parties of the list (freezes the progress, debugFlagsActive).
// ---------------------------------------------------------------------------

type todKind uint8

const (
	todDay todKind = iota + 1
	todDusk
	todNight
)

const (
	todNativeP = 0.5  // share of the parties of the list that keep their usual time of day
	todDuskA   = 0.26 // alpha of the warm wash of the dusk
)

// todLevels: the open-air parties (by Def.Icon) that can change their time of day.
var todLevels = map[string]bool{
	// daytime parties
	"ranch": true, "alcala": true, "guadalajara": true, "italy": true, "cake": true, // "cake": the OKTOBERFEZT (a fairground)
	// night parties
	"bull": true, "funfair": true, "stadium": true, "festival": true, "skate": true,
	"circuit": true, "snow": true, "highway": true,
}

// todNoNight: parties of the list that are never played at night (BARCELONA: its painted sky is a sunny one and its
// subtitle says "Sol, mar y mosaico"); a night roll keeps the party's own time.
var todNoNight = map[string]bool{"ranch": true}

var (
	todDuskCol   = rgb(0x3c1604)                 // the warm orange of the dusk wash
	todDayTint   = color.RGBA{10, 13, 20, 36}    // the daylight of ITALIA (draw.go keeps 0.75 of it)
	todNightTnt  = color.RGBA{4, 6, 30, 70}      // the night of ROOFTOP, for a day party played at night
	todStageCol  = color.RGBA{150, 110, 60, 120} // the DJ booth and the stage at night
	todDanceCol  = color.RGBA{120, 60, 140, 110} // the dance floor at night
	todRng       *rand.Rand                      // the own dice
	todSeed      int64                           // tests: fixed seed (0 = the clock)
	dbgTimeOfDay string                          // -timeofday day|dusk|night
	todInTests   bool                            // tests: let the dice change the time of day (off: the party keeps its own)
)

// todState: the time of day of the party in course (g.tod).
type todState struct {
	lvl    *Level
	kind   todKind
	native todKind
	lights []lightSrc // extra local lights of a day party played at night (world positions)
}

func todDice() *rand.Rand {
	if todRng == nil {
		sd := todSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x70d
		}
		todRng = rand.New(rand.NewSource(sd))
	}
	return todRng
}

func todNativeOf(def *LevelDef) todKind {
	if def != nil && def.Day {
		return todDay
	}
	return todNight
}

func todName(k todKind) string {
	switch k {
	case todDay:
		return "day"
	case todDusk:
		return "dusk"
	case todNight:
		return "night"
	}
	return ""
}

func todParse(s string) todKind {
	switch s {
	case "day", "dia", "día":
		return todDay
	case "dusk", "atardecer", "tarde":
		return todDusk
	case "night", "noche":
		return todNight
	}
	return 0
}

// todPlanFor: the time of day of a party. Always draws ONE number, so every party moves the dice the same way.
func todPlanFor(r *rand.Rand, icon string, nativeDay, campaign, stealth, daily bool) todKind {
	u := r.Float64()
	native := todNight
	if nativeDay {
		native = todDay
	}
	if !campaign || stealth || daily || !todLevels[icon] || u < todNativeP {
		return native
	}
	var other [2]todKind
	n := 0
	for _, k := range []todKind{todDay, todDusk, todNight} {
		if k != native {
			other[n] = k
			n++
		}
	}
	k := other[1]
	if u < todNativeP+(1-todNativeP)/2 {
		k = other[0]
	}
	if k == todNight && todNoNight[icon] {
		return native
	}
	return k
}

// todLevelReset: called when a level loads, before the party events (the torch guard reads it) and the weather.
func (g *Game) todLevelReset() {
	g.tod = todState{}
	if g.lvl == nil {
		return
	}
	def := g.lvl.Def
	campaign := g.levelIdx >= 0 && g.levelIdx < campaignN
	native := todNativeOf(def)
	k := todPlanFor(todDice(), def.Icon, def.Day, campaign, g.stealth, g.dc != nil)
	if testing.Testing() && !todInTests { // the other tests keep every party at its own time (as events_toro.go)
		k = native
	}
	if f := todParse(dbgTimeOfDay); f != 0 && todLevels[def.Icon] && !g.stealth && !(f == todNight && todNoNight[def.Icon]) {
		k = f
	}
	g.tod = todState{lvl: g.lvl, kind: k, native: native}
	if k == todNight && native != todNight {
		g.tod.lights = todLightsOf(g.lvl)
	}
}

// todLightsOf: the local lights of a day party played at night: the DJ booth, the stages and the dance floors.
func todLightsOf(l *Level) []lightSrc {
	var out []lightSrc
	for _, pr := range l.Props {
		switch pr.Name {
		case "dj", "stage":
			out = append(out, lightSrc{Vec{pr.X, pr.Y - 20}, 90, todStageCol, 0.9})
		}
	}
	for _, d := range l.Def.Dance {
		out = append(out, lightSrc{d.Center(), 80, todDanceCol, 0.8})
	}
	return out
}

// todNow: the time of day being played (the level's own one when nothing was decided for it).
func (g *Game) todNow() todKind {
	if g.lvl == nil {
		return todDay
	}
	if g.tod.lvl == g.lvl && g.tod.kind != 0 {
		return g.tod.kind
	}
	return todNativeOf(g.lvl.Def)
}

// todIsNight: the party is being played at night (night parties keep their night unless the dice changed it).
func (g *Game) todIsNight() bool { return g.lvl != nil && g.todNow() == todNight }

// todChanged: the party is played at another time of day than its own.
func (g *Game) todChanged() bool {
	return g.lvl != nil && g.todNow() != todNativeOf(g.lvl.Def)
}

// todDayLook: drawLighting paints no night layer (day or dusk).
func (g *Game) todDayLook() bool { return g.todNow() != todNight }

// todDayWash: the colour wash of a day-look frame (premultiplied). An unchanged day party: exactly the old formula.
func (g *Game) todDayWash() color.RGBA {
	t := g.lvl.Def.Tint
	if g.todChanged() && g.todNow() == todDay {
		t = todDayTint
	}
	if g.todNow() == todDusk {
		return premul(todDuskCol, todDuskA)
	}
	return color.RGBA{uint8(float64(t.R) * 0.75), uint8(float64(t.G) * 0.75), uint8(float64(t.B) * 0.75), uint8(float64(t.A) * 0.75)}
}

// todNightWash: the night layer (colour, alpha 0..255) of a night-look frame. An unchanged night party: exactly
// nightWash with its dawn; a day party at night: the ROOFTOP night (same limits, no dawn).
func (g *Game) todNightWash() (color.RGBA, float64) {
	if g.todChanged() {
		return nightWash(&LevelDef{Tint: todNightTnt}, 0)
	}
	return nightWash(g.lvl.Def, g.dawnE())
}

// todExtraLights: the extra local lights of this frame (nil unless a day party is played at night).
func (g *Game) todExtraLights() []lightSrc {
	if g.tod.lvl != g.lvl || g.todNow() != todNight {
		return nil
	}
	return g.tod.lights
}

// todNightFor: the party with this icon is played at night, for the rules that see only the traits of a party (the
// torch guard's Eligible). The level in course decides; another party (dice tests) keeps its own time (night unless
// it is a day party, which flashIcons never are).
func todNightFor(g *Game, icon string) bool {
	if g == nil || g.lvl == nil || g.lvl.Def.Icon != icon {
		return true
	}
	return g.todIsNight()
}
