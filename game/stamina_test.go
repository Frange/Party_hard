package game

import (
	"fmt"
	"math"
	"testing"
)

// Hiding rests the player: the sprint bar refills at double speed while he is hidden, and nothing changes outside a
// hiding place, nor for the other player in two-player games.
func TestStaminaHiddenRecoversDouble(t *testing.T) {
	for _, two := range []bool{false, true} {
		t.Run(fmt.Sprintf("2P=%v", two), func(t *testing.T) {
			g := hudPlay(t, two)
			ps := g.players()
			me := ps[0]
			if len(g.lvl.Props) == 0 {
				t.Skip("no props")
			}
			dt := 1.0 / 60
			g.perkStamina = 6
			start := 1.0
			for _, p := range ps {
				p.stamina = start
				p.moving, p.dead, p.knockT, p.hidden, p.hideProp = false, false, 0, false, nil
			}
			// outside: 0.9 per second, as always
			g.updatePlayer(dt)
			out := me.stamina - start
			if math.Abs(out-staminaRegenBase*dt) > 1e-9 {
				t.Fatalf("outside recovery %v, want %v", out, staminaRegenBase*dt)
			}
			// hidden: twice that
			me.stamina = start
			me.hidden, me.hideProp = true, g.lvl.Props[0]
			g.updatePlayer(dt)
			in := me.stamina - start
			if !me.hidden {
				t.Fatal("the hiding place must hold for the test")
			}
			if math.Abs(in-2*out) > 1e-9 {
				t.Fatalf("hidden recovery %v, want double of %v", in, out)
			}
			// it never goes over the maximum
			me.stamina = g.perkStamina - 0.001
			g.updatePlayer(dt)
			if me.stamina > g.perkStamina+1e-9 {
				t.Fatalf("stamina %v over the max %v", me.stamina, g.perkStamina)
			}
			// the other player, standing outside, keeps the normal rate
			if two {
				other := ps[1]
				other.stamina = start
				g.asPlayer(1, func() { g.updatePlayer(dt) })
				if d := other.stamina - start; math.Abs(d-out) > 1e-9 {
					t.Fatalf("the other player recovered %v, want %v", d, out)
				}
			}
		})
	}
}
