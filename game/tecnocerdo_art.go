package game

import (
	"image/color"
	"math"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// A loving tribute (v1.4.1, owner's request): the pig king of the block-building videos, who left us in
// 2022. Shown as "Tecnoblade" (one letter changed, the same in Spanish and English; owner's policy
// 2026-11-11) and kept under the slug rey_cerdo (no real name in slugs, folders or progress keys).
// Nothing is copied: a pink pig head with a round snout and little ears, a gold crown, a red cape with
// a white fur collar, light armour and a steel sword with a gold hilt, all drawn by code in the usual
// 24x44 sprite and its three views. He is a famous guest of the special pool (a few of them visit each
// party, so he turns up only now and then; adding him does not raise the number of famous guests),
// he marches like a king (gait "march") and he is won like every famous guest: killing him 5 times
// in parties (PERSONAJES card, then he can be worn from the wardrobe). Friendly lines, never mocking.
// genChar calls tcHead / tcHeld next to the other own layers (chars.go).
// ---------------------------------------------------------------------------

// tcSlug: the slug of the pig king (new, after every other character; it moves nobody's key).
const tcSlug = "rey_cerdo"

// tcName: his visible name, one letter changed; a proper name (never translated).
const tcName = "Tecnoblade"

var (
	tcPink    = hx(0xf2a0b4) // the pig skin
	tcPinkD   = hx(0xd47890) // ears, shade
	tcSnout   = hx(0xe27c96) // the round snout, deeper pink so it reads at 1:1
	tcNostril = hx(0x5a1a2e)
	tcFur     = hx(0xf6f4ee) // the white fur collar of the cape
	tcFurDot  = hx(0x1a1a20) // the little black tails of the fur
	tcCape    = hx(0xb8182a)
	tcBlade   = hx(0xc8d4e0)
	tcBladeL  = hx(0xf4f8fc)
	tcBladeD  = hx(0x7a8698)
	tcGold    = hx(0xe8b830)
	tcGrip    = hx(0x5a3420)
)

func presetReyCerdo(*rand.Rand) CharSpec {
	return def(tcSlug, skinc(0xf2a0b4), hairc(0xf2a0b4, HairBald), hatc(HatCrown, 0xe8b830), glass(GlassNone), beardc(BeardNone),
		headc(HeadBig), earsn(0), tops(TopArmor, 0x8e96a4, 0xb8182a), pantsc(0x3a2a24), shoesc(0x2a1e18), capec(0xb8182a),
		bodyc(BodyNormal), stat(-1), carryc(HoldNone), patn(0)).F(rand.New(rand.NewSource(2022)))
}

func init() {
	famousPresets = append(famousPresets, presetReyCerdo)
	specialPool = append(specialPool, tcSlug) // his card in OBJETIVOS / PERSONAJES and his rare visits
	properNameSlugs = append(properNameSlugs, tcSlug)
	displayNameOverrides[tcSlug] = tcName
	if _, ok := gaitSlugs[tcSlug]; !ok {
		gaitSlugs[tcSlug] = "march" // walks like a king
	}
	add := func(es, en string) {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	d := [2]string{"Rey cerdo con corona, capa roja y espada", "Pig king with a crown, a red cape and a sword"}
	if _, ok := charDescs[tcSlug]; !ok {
		charDescs[tcSlug] = d
	}
	add(d[0], d[1])
	f := [2]string{"Un homenaje con cariño: su corona sigue brillando en cada fiesta.", "A loving tribute: his crown still shines at every party."}
	if _, ok := funnyDesc["skin:"+tcSlug]; !ok {
		funnyDesc["skin:"+tcSlug] = f[0]
	}
	add(f[0], f[1])
	if _, ok := catchphrases[tcSlug]; !ok {
		for _, l := range [][2]string{
			{"Los cerdos reales nunca se jubilan.", "Royal pigs never retire."},
			{"¡Saludos, plebeyos! Hoy invito yo.", "Greetings, peasants! Drinks are on me."},
			{"¿Patatas? Las cultivo yo mismo.", "Potatoes? I grow them myself."},
			{"Una corona, una espada y buen humor.", "A crown, a sword and good humour."},
		} {
			catchphrases[tcSlug] = append(catchphrases[tcSlug], l[0])
			add(l[0], l[1])
		}
	}
}

// tcVisitChance: how often one of the famous guests of a party is the pig king (own dice, so the shared g.rng of
// the party and the number of guests stay exactly as before: he takes the look of a famous guest already placed).
var tcVisitChance = 0.2

var tcDice = rand.New(rand.NewSource(time.Now().UnixNano()))

// specialPoolShuffled: the special pool spawnStars shuffles, without the pig king (same length as before him, so
// the party's dice do not move).
func specialPoolShuffled() []string {
	out := make([]string, 0, len(specialPool))
	for _, s := range specialPool {
		if s != tcSlug {
			out = append(out, s)
		}
	}
	return out
}

// tcMaybeVisit: now and then one of the famous guests just placed is the pig king instead (never twice in a party).
func (g *Game) tcMaybeVisit(placed []*Guest) {
	// the SKATE PARK medal party: always (the dice is still rolled, so it moves the same; levelobjectives_sp2.go)
	if len(placed) == 0 || (tcDice.Float64() >= tcVisitChance && !g.objTecnoForced()) {
		return
	}
	for _, gu := range g.guests {
		if gu.cs != nil && gu.name == tcName {
			return
		}
	}
	gu := placed[tcDice.Intn(len(placed))]
	spec := presetReyCerdo(nil)
	gu.cs, gu.name = newCharSet(&spec), nameFromSpec(&spec)
}

func isReyCerdo(s *CharSpec) bool { return s != nil && s.Name == tcSlug }

// tcHead paints the pig face (snout, eyes, ears) and the white fur collar of the cape over the shoulders
// (drawn with the head, so it stays over the cape seen from behind).
func tcHead(b *pixBuf, s *CharSpec, vw int, p Pose, hxp, hyp, rx, ry float64, ey int) {
	if !isReyCerdo(s) {
		return
	}
	b.cur = 1
	ihx := int(math.Floor(hxp))
	top := int(math.Floor(hyp - ry))
	chin := int(math.Floor(hyp + ry))
	rxi := int(math.Floor(rx))
	switch vw {
	case vFront:
		// the pointy ears at both sides, under the crown
		for _, sx := range []int{-1, 1} {
			ex := ihx + sx*(rxi+1)
			if sx > 0 {
				ex = ihx + rxi
			}
			b.set(ex, top+1, tcPinkD)
			b.set(ex, top+2, tcPinkD)
			b.set(ex+sx, top+1, tcPinkD)
		}
		// the round snout with two nostrils, under the eyes
		b.rect(ihx-2, ey+2, 5, 2, tcSnout)
		b.set(ihx-1, ey+2, tcNostril)
		b.set(ihx+1, ey+2, tcNostril)
		if p.Open { // singing or shouting: a little open mouth under the snout
			b.set(ihx, minI(ey+4, chin), tcNostril)
		}
	case vSide:
		// the snout sticks out in front, the ear points up at the back
		sx := ihx + rxi
		b.rect(sx-1, ey+1, 3, 2, tcSnout)
		b.set(sx+1, ey+1, tcNostril)
		b.set(sx-1, ey+2, tcPinkD)
		b.set(ihx-1, top+1, tcPinkD)
		b.set(ihx-1, top+2, tcPinkD)
		b.set(ihx-2, top+1, tcPinkD)
	case vBack:
		b.set(ihx-rxi-1, top+1, tcPinkD)
		b.set(ihx-rxi-1, top+2, tcPinkD)
		b.set(ihx+rxi+1, top+1, tcPinkD)
		b.set(ihx+rxi+1, top+2, tcPinkD)
	}
	// the white fur collar of the cape, round the neck and over the shoulders
	b.cur = 2
	tw := bodyWidth(s.Body)
	if vw == vSide {
		tw = maxI(3, tw-1)
	}
	cy := chin + 1
	half := tw/2 + 2
	switch vw {
	case vSide:
		b.rect(ihx-2, cy, 4, 2, tcFur)
		b.set(ihx-3, cy+1, tcCape)
		b.set(ihx-1, cy+1, tcFurDot)
	default:
		b.rect(ihx-half, cy, 2*half+1, 2, tcFur)
		for x := ihx - half + 1; x <= ihx+half; x += 3 {
			b.set(x, cy+1, tcFurDot)
		}
		if vw == vFront { // the cape's clasp in gold
			b.set(ihx, cy+1, tcGold)
			tcCapeBehind(b, s, cy+2)
		}
	}
	b.cur = 1
}

// tcCapeBehind: seen from the front the stock cape is only two thin strips at the sides; fill the empty pixels between
// them with the darker inside of the cape, so it reads as a full cape hanging behind the body and the legs.
func tcCapeBehind(b *pixBuf, s *CharSpec, y0 int) {
	inside := shade(s.Cape, 0.72)
	for y := maxI(y0, 0); y < b.h; y++ {
		l, r := -1, -1
		for x := 0; x < b.w; x++ {
			if b.get(x, y) == s.Cape {
				if l < 0 {
					l = x
				}
				r = x
			}
		}
		if l < 0 || r-l < 2 {
			continue
		}
		for x := l + 1; x < r; x++ {
			if i := (y*b.w + x) * 4; b.p[i+3] == 0 {
				b.set(x, y, inside)
			}
		}
	}
}

// tcHeld paints his sword when the hand is empty (a steel blade, a gold guard and a dark grip). True when it painted.
func tcHeld(b *pixBuf, s *CharSpec, kind, vw int, hx0, hy0 float64) bool {
	if !isReyCerdo(s) || kind != HoldNone {
		return false
	}
	x, y := int(math.Floor(hx0)), int(math.Floor(hy0))
	y = maxI(y, 11) // keep the whole blade inside the sprite box
	x = minI(maxI(x, 2), charW-4)
	if vw == vSide { // held forward and up
		b.line(x, y+1, x+1, y, tcGrip)
		b.rect(x, y-1, 3, 1, tcGold)
		for i := 1; i <= 7; i++ {
			c := tcBlade
			if i%3 == 0 {
				c = tcBladeL
			}
			b.set(x+1+i/3, y-1-i, c)
		}
		b.set(x+3, y-9, tcBladeL)
		return true
	}
	// upright beside the body: grip in the hand, guard, blade up with a bright edge and a point
	b.rect(x, y, 1, 2, tcGrip)
	b.set(x, y+2, tcGold) // pommel
	b.rect(x-1, y-1, 3, 1, tcGold)
	b.rect(x, y-9, 1, 8, tcBlade)
	b.rect(x+1, y-8, 1, 7, tcBladeD)
	if vw == vFront {
		b.rect(x, y-8, 1, 6, tcBladeL)
	}
	b.set(x, y-10, tcBladeL)
	return true
}

// tcColours: the key colours of the tribute (tests).
func tcColours() []color.RGBA { return []color.RGBA{tcSnout, tcNostril, tcFur, tcPinkD} }
