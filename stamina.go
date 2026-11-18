package main

// Sprint-bar recovery (stamina). Outside a hiding place it refills at staminaRegenBase per second; while the player is
// hidden (toilet, wardrobe, any hiding place) he rests and it refills at staminaHideMul times that: a reward for hiding.
const (
	staminaRegenBase = 0.9
	staminaHideMul   = 2.0
)

// staminaRegen: stamina seconds recovered per second by p (each player on his own, so nobody else is affected).
func staminaRegen(p *Player) float64 {
	if p != nil && p.hidden {
		return staminaRegenBase * staminaHideMul
	}
	return staminaRegenBase
}
