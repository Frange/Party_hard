package game

import "strings"

// The big monuments (the Eiffel Tower, the leaning tower, the walls of the amphitheatre, the masts of the pirate ship)
// are almost always standing in front of somebody, so the usual "tall things turn see-through while somebody is behind them" made
// them look like ghosts. They stay solid while guests walk behind them and only turn a little see-through while a
// PLAYER is behind (so you never lose yourself). landmarkFadeAmp gives how much (0 = never).
func landmarkFadeAmp(name string) (float64, bool) {
	switch {
	case name == "eiffel":
		return 0.4, true
	case name == "pisa":
		return 0.4, true
	case strings.HasPrefix(name, "colos") && name != "colosfloor":
		return 0.4, true
	case name == "pmast": // the masts of the BARCO PIRATA (pirate_props.go)
		return 0.5, true
	case name == "alc_monument", name == "alc_kioskroof": // the statue and the bandstand roof of ALCALÁ (alcala_props.go)
		return 0.4, true
	case name == "gdl_fountain", name == "gdl_park", name == "gdl_pergola": // the fountain, the statue and the pergolas of
		// GUADALAJARA (guadalajara_props.go)
		return 0.4, true
	case name == "bcn_fountain", name == "bcn_pavilion": // the fountains and the park's pavilion of BARCELONA
		return 0.4, true
	case name == "vg_welcome", name == "vg_marquee", name == "vg_altar": // the signs and the chapel arch of LAS VEGAS (vegas_props.go)
		return 0.4, true
	case strings.HasPrefix(name, "vg_"): // the lake, the wheel, the sphere and the cars of LAS VEGAS: never see-through
		return 0, true
	case name == "space_console": // the floating console of DJ SUPERNOVA (boss_space_draw.go)
		return 0.4, true
	case name == "boss_booth": // the booth of the DJ boss (boss_barcelona.go): a little see-through while a player is behind
		return 0.4, true
	case name == "space_disc": // the floor of the console of DJ SUPERNOVA: flat ground under everybody
		return 0, true
	case name == "boss_stage": // its platform: flat ground under everybody
		return 0, true
	case name == "alc_kiosk", name == "bcn_mosaic": // flat ground under everybody: never see-through
		return 0, true
	case name == "mia_hotel", name == "mia_shell": // the hotels and the band shell of MIAMI BEACH: solid all over, nobody
		// can stand behind them (miami_props.go): never see-through
		return 0, true
	}
	return 0, false
}

// italyMonument: the pieces of ITALIA that are the party itself: no VIP carpet or overlap fix may remove them.
func italyMonument(name string) bool {
	switch name {
	case "bcn_fountain", "bcn_pavilion", "bcn_mosaic", "par_metro", "par_bakery": // BARCELONA and PARÍS (v1.4.0)
		return true
	}
	return name == "pisa" || name == "pisalawn" || strings.HasPrefix(name, "colos")
}

// playerBehind: like actorBehind, but only the players count.
func (g *Game) playerBehind(pr *Prop, pi PropImg) bool {
	w, h := float64(pi.img.Bounds().Dx()), float64(pi.img.Bounds().Dy())
	x0, y0 := pr.X-pi.ox, pr.Y-pi.oy
	for _, p := range g.players() {
		if p == nil || p.dead || p.hidden {
			continue
		}
		if p.pos.Y >= pr.Sort-1 || p.pos.Y < y0 {
			continue
		}
		if p.pos.X > x0+2 && p.pos.X < x0+w-2 && p.pos.Y-22 < y0+h {
			return true
		}
	}
	return false
}
