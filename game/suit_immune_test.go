package game

import (
	"regexp"
	"strings"
	"testing"
)

// Gold suit (traje): while it lasts NOTHING kills the player; without it, the same sources still do.
// The suit is a per-player thing (safeFrom, powers.go), so it also holds for the second player.

var suitDeathReasons = []string{
	"Un zombi te ha mordido", "Te ha comido el T-Rex", "Te has achicharrado", "¡La policía te ha atrapado!",
	"Un asesino te ha dado caza", "Un caballo te ha dado una coz mortal", "Te ha explotado una tarta en la cara",
	"Un toro te ha embestido", "Te ha mordido una serpiente", "El Exterminador te ha disparado",
	"Los guardias VIP te han matado", "Los guardias de seguridad te han dado una paliza",
	"Te ha caído un piano encima", "Un cohete de tu trampa te ha dado", "Te ha arrollado una manada de toros",
	"Un T-Rex te ha pisoteado", "Has saltado por los aires con tu propia trampa",
}

func suitFresh(t *testing.T) *Game {
	g := peLoad(t, 2, false)
	g.events = nil
	g.p.dead, g.p.hidden = false, false
	g.mode = ModePlay
	return g
}

func TestSuitBlocksEveryDeath(t *testing.T) {
	for _, why := range suitDeathReasons {
		g := suitFresh(t)
		g.p.suitT = 30
		g.die(why)
		if g.p.dead || g.mode != ModePlay {
			t.Errorf("con el traje, %q mató al jugador", why)
		}
		g.p.suitT = 0
		g.die(why)
		if !g.p.dead {
			t.Errorf("sin traje, %q debería matar", why)
		}
	}
}

func TestSuitSurvivesZombieBiteAndCops(t *testing.T) {
	g := suitFresh(t)
	var z *Guest
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" {
			z = gu
			break
		}
	}
	g.makeZombie(z)
	for _, gu := range g.guests {
		if gu != z {
			gu.pos = Vec{gu.pos.X + 4000, gu.pos.Y}
		}
	}
	g.p.suitT = 30
	z.pos = g.p.pos
	for i := 0; i < 240; i++ {
		g.updateZombie(z, 1.0/60)
		g.time += 1.0 / 60
	}
	if g.p.dead || g.mode != ModePlay {
		t.Fatal("un zombi mató al jugador con el traje puesto")
	}
	g.copCatch(&Cop{pos: g.p.pos}, g.p)
	if g.p.dead {
		t.Fatal("la policía mató al jugador con el traje")
	}
	// sin traje el zombi sí muerde
	g2 := suitFresh(t)
	var z2 *Guest
	for _, gu := range g2.guests {
		if !gu.out() && gu.perf == "" {
			z2 = gu
			break
		}
	}
	g2.makeZombie(z2)
	for _, gu := range g2.guests {
		if gu != z2 {
			gu.pos = Vec{gu.pos.X + 4000, gu.pos.Y}
		}
	}
	z2.pos = g2.p.pos
	for i := 0; i < 240 && !g2.p.dead; i++ {
		g2.updateZombie(z2, 1.0/60)
	}
	if !g2.p.dead {
		t.Error("sin traje el zombi debería morder")
	}
}

// Every direct g.lose("...") of the code must be behind safeFrom/invulnerable (or be the daily clock).
func TestSuitNoUnguardedLose(t *testing.T) {
	files, _ := globSrc("*.go")
	re := regexp.MustCompile(`g\.lose\(`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "game.go" {
			continue
		}
		b, _ := readSrcOrDie(f)
		lines := strings.Split(string(b), "\n")
		for i, l := range lines {
			// daily.go: the daily clock. pause_debug.go: the DEBUG "lose the party" row, which on purpose clears every immunity first.
			if !re.MatchString(l) || f == "daily.go" || f == "pause_debug.go" {
				continue
			}
			ok := false
			for j := i; j >= 0 && j > i-8; j-- {
				if strings.Contains(lines[j], "safeFrom(") {
					ok = true
				}
			}
			if !ok {
				t.Errorf("%s:%d g.lose sin safeFrom: el traje no protegería", f, i+1)
			}
		}
	}
}
