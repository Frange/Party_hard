package game

import "sort"

// ---------------------------------------------------------------------------
// KENY (area C, C8): when the player kills Keny, the 2 or 3 guests closest to him cry out in a bubble ("¡Han matado a Keny!").
// Only text, through the usual bubble of the guests (gu.icon); no swearing; his own dice (the chat dice of Murrey), never g.rng.
// ---------------------------------------------------------------------------

const (
	murfxKenyReach = 260.0 // px: who is "near"
	murfxKenyShow  = 2.6   // seconds the cry stays
)

// murfxKenyKilled: Keny (the victim, already dead) just fell by the player's hand.
func (g *Game) murfxKenyKilled(victim *Guest) {
	if victim == nil || len(murfxKeny) == 0 {
		return
	}
	var near []*Guest
	for _, gu := range g.guests {
		if gu == nil || gu == victim || gu.out() || gu.dead || gu.cs == nil || gu.cs.Spec == nil {
			continue
		}
		if dist(gu.pos, victim.pos) <= murfxKenyReach {
			near = append(near, gu)
		}
	}
	sort.SliceStable(near, func(i, j int) bool { return dist(near[i].pos, victim.pos) < dist(near[j].pos, victim.pos) })
	c := &g.murChat
	n := 2 + c.murfxRnd(2) // 2 or 3
	if n > len(near) {
		n = len(near)
	}
	first := c.murfxRnd(len(murfxKeny))
	for k := 0; k < n; k++ {
		p := murfxKeny[(first+k)%len(murfxKeny)]          // different guests, different words
		near[k].icon, near[k].iconT = p[0], murfxKenyShow // Spanish: the bubble translates it (tr)
	}
}
