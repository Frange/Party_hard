package game

import (
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// v1.9.1: the mad doctor of the round belly and the big orange moustache ("doctor_huevo", shown as "Doctor Eggmon"),
// and the new look of the two lanky friends (slugs "beavis" / "butthead", shown as "Beabis" / "Butt-Hed", which were already
// guests: they are redrawn from the owner's picture, not duplicated).
//
// All three are ordinary guests of the character kit (every animation, view, skeleton and body works), with a few
// extra layers hooked into genChar (torso, head, hand) that only touch these slugs. The doctor is a normal famous guest
// of the special pool (album card, 3 kills, once per party, famousprio, charVisitors); the pair keeps its starGroups
// entry and its duet. Nothing new is saved.
// ---------------------------------------------------------------------------

const toonDoctor = "doctor_huevo"

var (
	toonStache   = hx(0xe8731a)
	toonStacheD  = hx(0xb4500e)
	toonGlove    = hx(0xf2f2f6)
	toonGloveD   = hx(0xb8bcc8)
	toonLens     = hx(0x2a4ee0)
	toonBrow     = hx(0x8a1c10)
	toonLapel    = hx(0xf4c830)
	toonRedSuit  = hx(0xd81c18)
	toonNoseRed  = hx(0xe03030)
	toonBlackBag = hx(0x101014)
)

func presetDoctorHuevo(*rand.Rand) CharSpec { // bald, round, red jacket with yellow lapels, black trousers
	return def(toonDoctor, skinc(0xf2b892), hairc(0x8a1c10, HairBald), hatc(HatNone, 0), glass(GlassNone), beardc(BeardNone),
		tops(TopSuit, 0xd81c18, 0xf4c830), accentc(0xf4c830), pantsc(0x101014), shoesc(0x16161a), bodyc(BodyObese), stat(3)).F(rand.New(rand.NewSource(1991)))
}

func toonIs(s *CharSpec, slug string) bool {
	return s != nil && s.Name == slug && s.hell == 0 && s.Mask.A == 0
}

// toonTorso: the doctor's jacket stops at the belly (black below), with two yellow lapels on the chest.
func toonTorso(b *pixBuf, s *CharSpec, vw, x0, x1, y0, y1, mid int, p Pose) {
	if !toonIs(s, toonDoctor) {
		return
	}
	b.cur = 2
	cut := y0 + (y1-y0)*6/10
	for y := cut; y <= y1+1; y++ {
		for x := x0 - 1; x <= x1+1; x++ {
			c := b.get(x, y)
			if c.A != 0 && c.R > 120 && int(c.R) > int(c.G)+60 && int(c.R) > int(c.B)+60 { // the red of the jacket (and its shade)
				b.set(x, y, toonBlackBag)
			}
		}
	}
	switch vw {
	case vFront:
		b.rect(mid-3, y0, 2, 3, toonLapel)
		b.rect(mid+2, y0, 2, 3, toonLapel)
		b.set(mid-2, y0+3, toonLapel)
		b.set(mid+2, y0+3, toonLapel)
		b.set(mid-2, cut, hx(0xc8d8f0)) // the two buttons of the belly
		b.set(mid+2, cut, hx(0xc8d8f0))
	case vSide:
		b.rect(x1-2, y0, 2, 3, toonLapel)
	}
}

// toonHand: the doctor's white gloves.
func toonHand(b *pixBuf, s *CharSpec, vw int, ex, ey float64, armW int, dark bool, id uint8) {
	if !toonIs(s, toonDoctor) {
		return
	}
	b.cur = id
	c, d := toonGlove, toonGloveD
	if dark {
		c, d = shade(c, 0.8), shade(d, 0.8)
	}
	x, y := int(math.Floor(ex)), int(math.Floor(ey))
	b.rect(x, y-1, armW, 3, c)
	b.set(x, y+1, d)
	b.set(x+armW-1, y+1, d)
}

// toonHead: the doctor's blue lenses, red nose, huge orange moustache and dark-red side tufts; the friends' long noses.
func toonHead(b *pixBuf, s *CharSpec, vw int, p Pose, hxp, hyp, rx, ry float64, ey int) {
	if s == nil || s.hell != 0 || s.Mask.A != 0 {
		return
	}
	ihx := int(math.Floor(hxp))
	rxi := int(math.Floor(rx))
	switch s.Name {
	case toonDoctor:
		b.cur = 1
		switch vw {
		case vFront:
			b.rect(ihx-rxi-1, ey-3, 2, 3, toonBrow) // the tufts that stick out over the temples
			b.rect(ihx+rxi, ey-3, 2, 3, toonBrow)
			b.set(ihx-rxi-1, ey-4, toonBrow)
			b.set(ihx+rxi+1, ey-4, toonBrow)
			b.rect(ihx-3, ey-1, 3, 2, toonLens)
			b.rect(ihx+1, ey-1, 3, 2, toonLens)
			b.set(ihx-2, ey-1, hx(0xf4f4ff))
			b.set(ihx+2, ey-1, hx(0xf4f4ff))
			b.rect(ihx-3, ey-2, 3, 1, toonBrow) // heavy brows
			b.rect(ihx+1, ey-2, 3, 1, toonBrow)
			b.rect(ihx, ey, 1, 2, toonNoseRed)
			w := 2*rxi + 5
			b.rect(ihx-w/2, ey+2, w, 2, toonStache)
			b.rect(ihx-w/2-1, ey+1, 1, 2, toonStache) // the curled ends
			b.rect(ihx-w/2+w, ey+1, 1, 2, toonStache)
			b.rect(ihx-w/2+1, ey+3, w-2, 1, toonStacheD)
			b.rect(ihx-1, ey+4, 3, 1, hx(0xf4f4f4)) // a wide grin under it
		case vSide:
			b.rect(ihx-rxi, ey-3, 2, 3, toonBrow)
			b.rect(ihx+rxi-3, ey-1, 3, 2, toonLens)
			b.rect(ihx+rxi-3, ey-2, 3, 1, toonBrow)
			b.rect(ihx+rxi, ey, 1, 2, toonNoseRed)
			b.rect(ihx+rxi-3, ey+2, 6, 2, toonStache)
			b.rect(ihx+rxi-3, ey+3, 5, 1, toonStacheD)
		case vBack:
			b.rect(ihx-rxi-1, ey-3, 2, 3, toonBrow)
			b.rect(ihx+rxi, ey-3, 2, 3, toonBrow)
		}
	case "beavis", "butthead":
		b.cur = 1
		nose := shade(s.Skin, 0.86)
		switch vw {
		case vFront:
			b.rect(ihx, ey+1, 1, 2, nose)
		case vSide:
			b.rect(ihx+rxi, ey+1, 2, 2, s.Skin)
			b.set(ihx+rxi+1, ey+2, nose)
		}
	}
}

func init() {
	famousPresets = append(famousPresets, presetDoctorHuevo)
	specialPool = append(specialPool, toonDoctor)
	displayNameOverrides[toonDoctor] = "Doctor Eggmon"
	properNameSlugs = append(properNameSlugs, toonDoctor)
	add := func(es, en string) {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	d := [2]string{"Sabio, bigotudo y siempre planeando dominar la fiesta", "Clever, moustached and always plotting to rule the party"}
	charDescs[toonDoctor] = d
	add(d[0], d[1])
	f := [2]string{"Su plan malvado: que le sirvan el último canapé.", "His evil plan: to be served the last canape."}
	funnyDesc["skin:"+toonDoctor] = f[0]
	add(f[0], f[1])
	for _, l := range [][2]string{
		{"¡Voy a dominar esta fiesta!", "I will rule this party!"},
		{"Mi plan es perfecto... casi.", "My plan is perfect... almost."},
		{"¡Mis bigotes, mi fiesta!", "My moustache, my party!"},
		{"¿Quién quiere ser mi robot?", "Who wants to be my robot?"},
		{"Ja, ja, ja. ¡Todo según lo previsto!", "Ha ha ha. All according to plan!"},
	} {
		catchphrases[toonDoctor] = append(catchphrases[toonDoctor], l[0])
		add(l[0], l[1])
	}
	// the doctor with the blue hedgehog, and the two lanky friends once more
	duetDefs = append(duetDefs,
		duetDef{toonDoctor, "sonic", []duetStep{
			ds(0, "¡Por fin te atrapo, erizo!", AnimPoint),
			ds(1, "Lento como siempre, doctor.", AnimTalk),
			ds(0, "¡Mis bigotes me frenan!", AnimPanic),
		}},
		duetDef{"butthead", "beavis", []duetStep{
			ds(0, "Huh huh, mira ese sofá.", AnimTalk),
			ds(1, "¡Heh heh! ¡Qué guay!", AnimLaugh),
			ds(0, "Huh huh. Eres un genio, tío.", AnimWave),
		}},
	)
	for _, l := range [][2]string{
		{"¡Por fin te atrapo, erizo!", "At last I caught you, hedgehog!"},
		{"Lento como siempre, doctor.", "Slow as ever, doctor."},
		{"¡Mis bigotes me frenan!", "My moustache slows me down!"},
		{"Huh huh, mira ese sofá.", "Huh huh, look at that couch."},
		{"¡Heh heh! ¡Qué guay!", "Heh heh! So cool!"},
		{"Huh huh. Eres un genio, tío.", "Huh huh. You're a genius, dude."},
	} {
		add(l[0], l[1])
	}
}
