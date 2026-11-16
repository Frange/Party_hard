package main

import (
	"flag"
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// CUMPLEAÑOS INESPERADO (v1.4.1, idea 23 of the owner): now and then, in any party, one guest has his birthday. A small
// cake with a candle appears at his feet (and sometimes a balloon in his hand), 3-6 guests nearby gather round and
// sing ("¡Cumpleaños feliz!" and the like: only the generic phrase, never the lyrics of a song), he blows the candle and
// they clap. Then everybody goes back to the party and the cake goes.
//
//   - it is cut and cleaned at once if the honoree is killed or taken by anything (a fright, a fight...), if the
//     police arrive, or if one of the singers panics (flees, screams, runs to report): everybody is let go.
//   - the newspaper gets a small news of its own with his name (newspaper.go paperFacts.bday, nightwinner.go
//     paperSpecialBriefs), only when it really happened: sung to the end, or the honoree killed in the middle of it.
//     The name is the one the game shows when you point at him (ensureNick, its own dice).
//
// WHEN: any party with room to walk and 14+ guests except the birthday party itself (it already has its own cake):
// 10 % of them, from minute 1 to 4, once; group "bday". All the dice are partyDice(); g.rng is never moved.
// ---------------------------------------------------------------------------

const (
	bdGatherMax = 8.0
	bdSingLen   = 9.0
	bdBlowLen   = 2.0
	bdClapLen   = 3.5
)

const (
	bdGather = iota
	bdSing
	bdBlow
	bdClap
)

var (
	bdSongs = pevTexts("¡Cumpleaños feliz!", "¡Feliz cumpleaños!", "¡Felicidades!", "¡Que cumplas muchos más!")
	bdHonor = pevTexts("¡Pido un deseo!", "¡Gracias a todos!", "¡Qué sorpresa!")
	bdClaps = pevTexts("¡Bravo!", "¡Que hable!", "¡Un año más!")
	bdStart = pevTexts("¡Un invitado cumple años hoy!")
)

type cumpleState struct {
	honor    *pevMem
	crowd    pevCrowd
	phase    int
	t0       float64
	nextLine float64
	cake     Vec
	balloon  bool
	balCol   color.RGBA
	police   bool
	blown    bool
}

func (s *cumpleState) pevHas(gu *Guest) bool {
	return s.honor != nil && s.honor.gu == gu || s.crowd.pevHas(gu)
}

// bdayBook: the birthday of the party on screen, for the newspaper (memory only).
var bdayBook struct {
	g      *Game
	lvl    *Level
	who    ptPerson
	done   bool // sung to the end
	killed bool // the honoree died in the middle of it
}

func init() {
	registerPartyEvent(&partyEvent{ID: "cumple", Name: "Cumpleaños inesperado", Group: "bday",
		Prob: 0.10, AtMin: 60, AtMax: 240, Dur: 30,
		Eligible: func(g *Game, t partyTraits) bool { return t.roam && t.guests >= 14 && t.icon != "cake" },
		Start:    cumpleStart, Items: cumpleItems,
		Update: pevGuard(cumpleUpdate, func(g *Game, a *partyAct) { s, _ := a.D.(*cumpleState); cumpleEnd(g, s) })})
}

var bdBalloonCols = []color.RGBA{{0xf0, 0x40, 0x60, 255}, {0x40, 0xa0, 0xf0, 255}, {0xf0, 0xc8, 0x30, 255}, {0x70, 0xd0, 0x60, 255}}

func cumpleStart(g *Game, a *partyAct) bool {
	r := partyDice()
	if g.policeCalled && !pevDebugOn("cumple") {
		return false
	}
	var cand []*Guest
	for _, gu := range g.guests {
		if !g.pevFreeGuest(gu) || g.isFamous(guestSlug(gu)) || !g.pevClear(gu.pos, 14) {
			continue
		}
		cake := Vec{gu.pos.X, gu.pos.Y + 10}
		if !g.lvl.Free(cake) || g.lvl.InPool(cake) || g.lvl.SolidP(cake.X, cake.Y) {
			continue
		}
		near := 0
		for _, o := range g.guests {
			if o != gu && g.pevFreeGuest(o) && dist(o.pos, gu.pos) < 140 {
				near++
			}
		}
		if near >= 3 {
			cand = append(cand, gu)
		}
	}
	if len(cand) == 0 {
		return false
	}
	h := cand[r.Intn(len(cand))]
	st := &cumpleState{honor: &pevMem{gu: h}, t0: g.time, cake: Vec{h.pos.X, h.pos.Y + 10}, police: g.policeCalled,
		balloon: r.Intn(2) == 0, balCol: bdBalloonCols[r.Intn(len(bdBalloonCols))]}
	st.honor.hold(gIdle)
	h.dir = DirDown
	n := 3 + r.Intn(4)
	if st.crowd.gather(g, r, h.pos, n, 22, 34, func(gu *Guest) bool { return gu == h }) < 3 {
		st.crowd.release(g, r)
		pevRelease(st.honor, r)
		return false
	}
	// they stand BEHIND him and at his sides (a ring that opens to the front), so the cake at his feet stays in sight
	for i, m := range st.crowd.mem {
		off := float64((i+1)/2) * 0.62
		if i%2 == 0 {
			off = -off
		}
		a := -math.Pi/2 + off
		p := g.lvl.NearestFree(Vec{h.pos.X + math.Cos(a)*24, h.pos.Y + math.Sin(a)*16})
		if g.lvl.Free(p) && dist(p, h.pos) > 12 && g.lvl.PathG(m.gu.pos, p) != nil {
			m.pt = p
			g.pevSendTo(m, p)
		}
	}
	name := paperFamousName(ensureNick(h)) // the name shown when you point at him (own dice)
	bdayBook.g, bdayBook.lvl, bdayBook.done, bdayBook.killed = g, g.lvl, false, false
	bdayBook.who = ptPerson{}
	if name != "" {
		bdayBook.who = ptPerson{name: name, fem: h.cs != nil && h.cs.Spec != nil && h.cs.Spec.Female}
		g.say(fmt.Sprintf(tr("¡%s cumple años hoy!"), name))
	} else {
		g.say(bdStart[0])
	}
	g.snd.Play("spark")
	a.D = st
	if pevDebugOn("cumple") {
		pevDebugLog(g, "cumple", h.pos)
	}
	return true
}

// cumpleEnd: everybody goes back to the party; the cake goes with the event.
func cumpleEnd(g *Game, st *cumpleState) {
	if st == nil {
		return
	}
	r := partyDice()
	st.crowd.release(g, r)
	if st.honor != nil {
		if st.honor.mine() {
			pevRelease(st.honor, r)
		} else {
			pevForget(st.honor)
		}
	}
}

// cumpleDbg: with -pevent cumple, why it ended (for the captures; quiet in the tests).
func cumpleDbg(g *Game, why string) {
	if pevDebugOn("cumple") && flag.Lookup("test.v") == nil {
		fmt.Printf("cumple ends at %.1f s: %s\n", g.time, why)
	}
}

// bdPanic: a state of a guest that means fear or alarm (the song is over).
func bdPanic(gu *Guest) bool {
	if gu.dead {
		return true
	}
	switch gu.state {
	case gFlee, gRun, gScared, gAlarm, gReport, gToPhone, gCall:
		return true
	}
	return false
}

func cumpleUpdate(g *Game, a *partyAct, dt float64) bool {
	st, ok := a.D.(*cumpleState)
	if !ok || st == nil {
		return true
	}
	r := partyDice()
	h := st.honor.gu
	if !st.honor.mine() || g.policeCalled && !st.police {
		if h.dead && !st.blown && bdayBook.lvl == g.lvl {
			bdayBook.killed = true
		}
		cumpleDbg(g, "honoree taken or police")
		cumpleEnd(g, st)
		return true
	}
	for _, m := range st.crowd.mem {
		if !m.mine() && bdPanic(m.gu) { // one of them is scared: nobody sings any more
			cumpleDbg(g, "a singer panicked")
			cumpleEnd(g, st)
			return true
		}
	}
	st.crowd.update(g, r, nil, 0, nil)
	if len(st.crowd.mem) < 2 {
		cumpleDbg(g, "fewer than two singers")
		cumpleEnd(g, st)
		return true
	}
	st.honor.keep()
	h.dir = DirDown
	age := g.time - st.t0
	switch st.phase {
	case bdGather:
		all := true
		for _, m := range st.crowd.mem {
			if m.gu.state != gIdle || m.gu.timer < 1000 {
				all = false
			}
		}
		if all || age > bdGatherMax {
			st.phase, st.t0, st.nextLine = bdSing, g.time, g.time
		}
	case bdSing:
		if g.time >= st.nextLine {
			st.nextLine = g.time + 1.5
			k := int(age / 1.5)
			m := st.crowd.mem[k%len(st.crowd.mem)]
			if m.gu.icon == "" {
				m.gu.icon, m.gu.iconT = bdSongs[k%len(bdSongs)], 1.8
			}
		}
		if age > bdSingLen {
			st.phase, st.t0 = bdBlow, g.time
			h.icon, h.iconT = bdHonor[0], 1.8
		}
	case bdBlow:
		if !st.blown && age > 1.2 {
			st.blown = true
			pevPuff(g, Vec{st.cake.X, st.cake.Y - 8}, 5, r)
			g.snd.Play("spark")
		}
		if age > bdBlowLen {
			st.phase, st.t0 = bdClap, g.time
			if bdayBook.lvl == g.lvl {
				bdayBook.done = true
			}
			for _, m := range st.crowd.mem {
				if m.gu.icon == "" && r.Float64() < 0.4 {
					m.gu.icon, m.gu.iconT = pevPick(r, bdClaps), 1.8
				}
			}
		}
	case bdClap:
		if age > 1 && h.icon == "" {
			h.icon, h.iconT = pevPick(r, bdHonor[1:]), 1.8
		}
		if age > bdClapLen {
			cumpleDbg(g, "done")
			cumpleEnd(g, st)
			return true
		}
	}
	return false
}

// ---- the newspaper ------------------------------------------------------------------------------------------------

// paperBday: the birthday of the party as the paper tells it (who.name "" = nothing to tell).
type paperBday struct {
	who    ptPerson
	killed bool
}

// paperBdayNow: only when it happened in this very party and the honoree has a name.
func (g *Game) paperBdayNow() paperBday {
	b := &bdayBook
	if b.g != g || b.lvl != g.lvl || g.lvl == nil || b.who.name == "" || !b.done && !b.killed {
		return paperBday{}
	}
	return paperBday{who: b.who, killed: b.killed && !b.done}
}

const paperBdayHead = "CUMPLEAÑOS"

var paperBdayTexts = map[bool][][2]string{
	false: {
		{"{^G} celebró su cumpleaños en plena fiesta: tarta, canción y aplausos.",
			"{G} celebrated {G.his} birthday mid-party: cake, song and applause."},
		{"Cumpleaños sorpresa: los vecinos cantaron a {G}, que sopló la vela a la primera.",
			"Surprise birthday: the neighbours sang to {G}, who blew the candle out first go."},
	},
	true: {
		{"{^G} no llegó a soplar la vela de su cumpleaños. La tarta sigue intacta.",
			"{G} never got to blow out {G.his} birthday candle. The cake is untouched."},
		{"Triste cumpleaños para {G}: la canción se cortó a mitad y no hubo regalos.",
			"Sad birthday for {G}: the song stopped halfway and there were no presents."},
	},
}

// paperBdayBriefs: the small news of the birthday (none when it did not happen).
func paperBdayBriefs(f paperFacts) []paperBrief {
	if f.bday.who.name == "" {
		return nil
	}
	texts := paperBdayTexts[f.bday.killed]
	t := texts[int(paperTplHash(f.seed, "bday", 34)>>1)%len(texts)]
	v := ptVals{G: f.bday.who}
	return []paperBrief{{paperBdayHead, ptExpand(t[0], "es", &v), ptExpand(t[1], "en", &v)}}
}

// ---- drawing ------------------------------------------------------------------------------------------------------

var (
	bdCakePink  = color.RGBA{0xf4, 0x9a, 0xc0, 255}
	bdCakeCream = color.RGBA{0xfa, 0xf0, 0xe0, 255}
	bdCakeDark  = color.RGBA{0x9a, 0x5a, 0x3a, 255}
	bdPlate     = color.RGBA{0xd8, 0xdc, 0xe4, 255}
	bdFlame     = color.RGBA{0xff, 0xb0, 0x30, 255}
	bdFlameHot  = color.RGBA{0xff, 0xf0, 0x90, 255}
)

// drawBdayCakePix: a small cake on a plate with one candle; (x, y) is where the plate touches the floor.
func drawBdayCakePix(plot plotFn, x, y, px int, k func(float64) int, t float64, lit bool) {
	plot(x-k(7), y-px, k(14), px, bdPlate)
	plot(x-k(6), y-k(6), k(12), k(5), bdCakeDark)
	plot(x-k(6), y-k(6), k(12), k(2), bdCakePink)
	plot(x-k(6), y-k(4), px, px, bdCakePink) // a drip of icing
	plot(x+k(3), y-k(4), px, px, bdCakePink)
	plot(x-k(4), y-k(7), k(8), px, bdCakeCream)
	plot(x, y-k(11), px, k(4), pevWhite) // the candle
	if lit {
		h := 2
		if int(t*10)%2 == 0 {
			h = 3
		}
		plot(x-px/2, y-k(11)-h*px, 2*px-px/2, h*px, bdFlame)
		plot(x, y-k(11)-2*px, px, px, bdFlameHot)
	}
}

// drawBdayBalloonPix: a balloon on a string held at (hx, hy), bobbing with t.
func drawBdayBalloonPix(plot plotFn, hx, hy, px int, k func(float64) int, t float64, col color.RGBA) {
	bob := int(math.Round(math.Sin(t*2.2) * 1.5))
	top := hy - k(20) + bob*px
	for y := top + k(7); y < hy; y += px {
		plot(hx, y, px, px, pevInk)
	}
	plot(hx-k(3), top, k(6), k(7), col)
	plot(hx-k(2), top-px, k(4), px, col)
	plot(hx-k(2), top+k(7), k(4), px, col)
	plot(hx-k(2), top+px, px, k(2), pevWhite) // the shine
}

func cumpleItems(g *Game, dst *ebiten.Image, a *partyAct, items []drawItem) []drawItem {
	st, ok := a.D.(*cumpleState)
	if !ok || st == nil || st.honor == nil {
		return items
	}
	plot := g.plotter(dst)
	k := g.pevK()
	px := g.pevPx()
	items = append(items, drawItem{st.cake.Y, func() {
		x, y := g.pevXY(st.cake)
		drawBdayCakePix(plot, x, y, px, k, g.time, !st.blown)
	}})
	h := st.honor.gu
	if st.balloon && !h.out() {
		items = append(items, drawItem{h.pos.Y + 0.2, func() {
			cx, cy := g.pevXY(h.pos)
			drawBdayBalloonPix(plot, cx+k(7), cy-k(18), px, k, g.time, st.balCol)
		}})
	}
	if st.phase == bdSing {
		items = append(items, drawItem{h.pos.Y + 0.3, func() {
			cx, cy := g.pevXY(h.pos)
			drawNotesPix(plot, cx, cy-k(44), px, g.time, 3)
		}})
	}
	if st.phase == bdClap {
		for _, m := range st.crowd.mem {
			gu := m.gu
			if gu.state != gIdle || gu.timer < 1000 {
				continue
			}
			items = append(items, drawItem{gu.pos.Y + 0.3, func() {
				cx, cy := g.pevXY(gu.pos)
				drawClapPix(plot, cx, cy-k(34), px, g.time, int(math.Abs(gu.pos.X)))
			}})
		}
	}
	return items
}

func init() {
	for es, en := range map[string]string{
		"¡Cumpleaños feliz!":            "Happy birthday!",
		"¡Feliz cumpleaños!":            "Happy birthday to you!",
		"¡Felicidades!":                 "Congratulations!",
		"¡Que cumplas muchos más!":      "Many happy returns!",
		"¡Pido un deseo!":               "Making a wish!",
		"¡Gracias a todos!":             "Thanks, everyone!",
		"¡Qué sorpresa!":                "What a surprise!",
		"¡Bravo!":                       "Bravo!",
		"¡Que hable!":                   "Speech!",
		"¡Un año más!":                  "One more year!",
		"¡Un invitado cumple años hoy!": "It's a guest's birthday today!",
		"¡%s cumple años hoy!":          "It's %s's birthday today!",
		paperBdayHead:                   "BIRTHDAY",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	if _, ok := paperBriefHeads[paperBdayHead]; !ok {
		paperBriefHeads[paperBdayHead] = "BIRTHDAY"
	}
}
