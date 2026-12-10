package game

// English texts of the HUD panel (hud.go). Merged into langDataEN without overwriting anything lang_data.go has.
func init() {
	for k, v := range map[string]string{
		"Franja superior (prototipo: casa, Barcelona, esquí)": "Top band (prototype: house, Barcelona, ski)",
		"GENTE":       "PEOPLE",
		"GUARDIAS %d": "GUARDS %d",
		"BAJAS %d/%d": "KILLS %d/%d",
		"BAJAS":       "KILLS", // the word of the kills row (hud.go), drawn apart from its figures
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
