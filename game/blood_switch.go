package game

import (
	"encoding/json"
	"image/color"
)

// ---------------------------------------------------------------------------
// THE BLOOD SWITCH (v1.9.207): SETTINGS > SANGRE > "Sangre: SÍ / NO" (settings.json "blood"; a file without it: YES).
// Children play this game too, and until now only the AMBIENT blood could be switched off.
//
// With NO, nothing of this is DRAWN:
//   - the pools, trails and spots of blood on the floor (the decals of kind 0) and the red drops that fly when somebody
//     falls (the particles of the blood colours, bloodParticle); the flying pieces of the T-Rex (rex.go);
//   - the ambient blood (drops and frame of the edges, blood_ambient.go): forced off, its row of SETTINGS is disabled;
//   - the blood transition of the gold menu (menu_blood.go): the fall into EL INFIERNO starts at once, without the red
//     screen and its last drips (hell_fall.go);
//   - the drips on the wall and the dark pools under the stakes of EL INFIERNO (hell_level.go); the rest of its look stays;
//   - the drops, splashes and hand prints of the newspaper (newspaper_wear.go) and the two splashes of the letter of the
//     space station (invite_wear.go).
//
// It is ONLY a matter of drawing. The bodies stay where they fall and everything that is state stays exactly the same:
// the decals and the particles are still created (with the same dice), the cleaners still find and mop their stains,
// witnesses, police, points and trophies do not know about the switch. bloodOn() must never be asked by the simulation
// (TestBloodSwitchOnlyInDrawing keeps the list of the places that may ask).
// ---------------------------------------------------------------------------

// bloodPref: the switch of SETTINGS (-noblood: off for this run, in memory only).
var bloodPref = true

// bloodOn: blood may be drawn.
func bloodOn() bool { return bloodPref }

// decalBlood: the kind of Decal that is blood (game.go: 0 blood, 1 scorch, 2 vomit...).
const decalBlood = 0

// bloodDrawn: how many pieces of blood the last frames of the party painted (the tests cannot read pixels).
var bloodDrawn struct{ decals, parts, gibs int }

var (
	bloodPartCol   = rgb(0xb01818) // every burst of blood of the party (a kill, a hit, an animal, the T-Rex...)
	bloodPartBite  = rgb(0xe03030) // the brighter drops of the T-Rex's bite (with bloodPartBiteG; the fireworks use the colour too)
	bloodPartDemon = rgb(0xd02a1c) // an imp of EL INFIERNO bursting
)

const bloodPartBiteG = 240.0

// bloodParticle: this particle is blood (by the colour its burst was made with).
func bloodParticle(c color.RGBA, grav float64) bool {
	return c == bloodPartCol || c == bloodPartDemon || (c == bloodPartBite && grav == bloodPartBiteG)
}

// bloodSkipDecal / bloodSkipPart: the party drawing asks these for every decal and particle (draw.go).
func bloodSkipDecal(kind int) bool {
	if kind != decalBlood {
		return false
	}
	if !bloodOn() {
		return true
	}
	bloodDrawn.decals++
	return false
}

func bloodSkipPart(c color.RGBA, grav float64) bool {
	if !bloodParticle(c, grav) {
		return false
	}
	if !bloodOn() {
		return true
	}
	bloodDrawn.parts++
	return false
}

// bloodPrefSet changes the switch: what was painted with (or without) blood and is kept is painted again.
func bloodPrefSet(on bool) {
	if bloodPref == on {
		return
	}
	bloodPref = on
	hellBGCache, hellBG2Cache = nil, nil // the back wall of EL INFIERNO (hell_level.go)
}

// bloodSettingsLoad / bloodSettingsPut: the entry of settings.json (players.go, input.go).
func bloodSettingsLoad(raw map[string]json.RawMessage) {
	on := true // a file without it: blood, as always
	if m, ok := raw["blood"]; ok {
		var b bool
		if json.Unmarshal(m, &b) == nil {
			on = b
		}
	}
	bloodPrefSet(on)
}

func bloodSettingsPut(put func(key string, v any)) { put("blood", bloodPref) }
