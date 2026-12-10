package game

import (
	"fmt"
	"testing"
)

// readtime_test.go: every timed phrase of the animations stays on the screen long enough to be read (readtime.go):
// at least readBase + readPerChar * letters seconds (the longer of ES / EN), never less than readMin. Real seconds =
// seconds of the scene's own clock / its rate.

type readCheck struct {
	t    *testing.T
	seen int
}

func (c *readCheck) slot(scene string, rate, from, to float64, text string) {
	c.slotC(scene, twoClock{base: rate}, from, to, text)
}

// slotC: the same for a scene with its own clock (the two player scenes: slow stretches, readtime.go).
func (c *readCheck) slotC(scene string, clk twoClock, from, to float64, text string) {
	if text == "" {
		return
	}
	c.seen++
	need, got := readNeed(text), clk.span(from, to)
	if got+1e-6 < need {
		c.t.Errorf("%s: %q stays %.2f s (needs %.2f s)", scene, text, got, need)
	}
}

// runs: samples a caption function over [0, end) and checks every run of one phrase.
func (c *readCheck) runs(scene string, rate, end float64, f func(t float64) string) {
	c.runsC(scene, twoClock{base: rate}, end, f)
}

func (c *readCheck) runsC(scene string, clk twoClock, end float64, f func(t float64) string) {
	const step = 1.0 / 120
	cur, start := "", 0.0
	for t := 0.0; t <= end+step; t += step {
		s := ""
		if t < end {
			s = f(t)
		}
		if s != cur {
			if cur != "" {
				c.slotC(scene, clk, start, t, cur)
			}
			cur, start = s, t
		}
	}
}

func (c *readCheck) slots(scene string, rate float64, tab []saySlot) {
	c.slotsC(scene, twoClock{base: rate}, tab, nil)
}

// slotsC: every window of a table of balloons. speaker maps the who of a slot to the one who talks (nil = the who is
// the speaker): the same speaker never has two balloons on the screen at once.
func (c *readCheck) slotsC(scene string, clk twoClock, tab []saySlot, speaker func(who int) int) {
	for i, sl := range tab {
		c.slotC(scene, clk, sl.a, sl.b, sl.text)
		for _, o := range tab[:i] {
			sp := func(w int) int {
				if speaker != nil {
					return speaker(w)
				}
				return w
			}
			if sp(o.who) == sp(sl.who) && o.a < sl.b-1e-9 && sl.a < o.b-1e-9 {
				c.t.Errorf("%s: %q and %q are on the screen at once", scene, o.text, sl.text)
			}
		}
	}
}

func TestReadTimeAnimations(t *testing.T) {
	snapshotGlobals(t)
	c := &readCheck{t: t}

	// intro (1 player): captions, the two bubbles, the sheep counter and the title card
	c.runs("intro caption", rateIntro, inCard, introCaptionAt)
	c.slot("intro bubble", rateIntro, inShout0, inShout1, "¡¡YA ESTÁ BIEN!!")
	c.slot("intro sheep", rateIntro, 0, 2.0, "3 ovejitas...")
	c.slot("intro card", rateIntro, 0, introLen-inCard-2.2, "AHORA NADIE SALDRÁ DE LA FIESTA.")

	// interludes (1 player; the bubbles of two players follow the same clock)
	c.runs("car caption", rateInterCar, interLen, func(t float64) string { return interCaptionShown(t, false) })
	c.runs("car mutter", rateInterCar, itIn, interMutterAt)
	c.runs("boat caption", rateInterBoat, boatLen, func(t float64) string { return boatCaptionShown(t, false) })
	c.slots("boat 1P", rateInterBoat, boatSay1P)
	c.slots("boat 2P", rateInterBoat, boatSay2P)
	c.runs("balloon caption", rateInterBal, balloonLen, func(t float64) string { return balloonCaptionShown(t, false) })
	c.slots("balloon 1P", rateInterBal, balloonSay1P)
	c.runs("rocket caption", rateInterRkt, rkSpace, func(t float64) string { return rocketCaptionShown(t, false) })
	c.runs("rocket flight", rateInterRkt, rocketLen, func(t float64) string {
		if t < rkSpace {
			return ""
		}
		return rocketFlightLine(t)
	})
	c.runs("rocket bubbles", rateInterRkt, rkBoard+1.2, func(t float64) string { sl, _ := rocketSayAt(t); return sl.text })

	// the endings: the street, the door, the bed (walk and bed captions of both endings)
	g := &Game{}
	for _, secret := range []bool{false, true} {
		for _, st := range []int{endWalk, endDoor, endBed} {
			e := &endState{stage: st, trueEnd: secret}
			name := fmt.Sprintf("ending stage %d secret=%v", st, secret)
			rate := endRate(e)
			f := func(tt float64) string {
				e.t = tt
				if st == endBed {
					return g.endCapShown(e, g.bedCaption)
				}
				return g.endCapShown(e, g.walkCaption)
			}
			c.runs(name, rate, endLenFor(st, secret), f)
		}
	}
	c.runs("home caption", rateEndHome, homeLen, homeCaptionShown)
	c.slot("stinger card", 1, 0.4, stingCardLen-0.4+0.4, "Tras los créditos...")

	// the letter and the two preludes
	for _, pre := range []struct {
		name  string
		lines []preLine
		kind  int
		n     float64
	}{
		{"prelude letter", preLetterLines, preLetter, preLetterLen},
		{"prelude bad", preBadLines, preBad, preBadLen},
		{"prelude island", preIslandLines, preIsland, preIslandLen},
	} {
		for _, l := range pre.lines {
			c.slot(pre.name, ratePrelude, l.a, l.b, l.s)
		}
		for _, two := range []bool{false, true} {
			kind, two := pre.kind, two
			c.runs(fmt.Sprintf("%s caption 2P=%v", pre.name, two), ratePrelude, pre.n, func(t float64) string { return preCaptionShown(kind, t, two) })
		}
	}
	for _, two := range []bool{false, true} {
		two := two
		c.runs("prelude alarm", ratePrelude, preBadLen, func(t float64) string { return preAlarmShown(t, two) })
	}

	// the helicopter ride
	for n := 1; n <= 2; n++ {
		for _, l := range arrLines(n) {
			c.slot(fmt.Sprintf("arrival %dP", n), rateArrival, l.from, l.to, l.text)
		}
		n := n
		c.runs(fmt.Sprintf("arrival %dP title", n), rateArrival, arrTotal, func(t float64) string { return arrChyronShown(t, n) })
	}

	// the party of the island
	for _, l := range append(append([]partyLine{}, partyLines...), djLines...) {
		c.slot("party bubble", rateParty, l.a, l.b, l.s)
	}
	for _, two := range []bool{false, true} {
		two := two
		c.runs("party balloons", rateParty, partyFlashAt+0.5, func(t float64) string { l, _ := partyBalloonAt(t, two); return l.s })
		c.runs("party caption", rateParty, partyFlashAt+0.5, func(t float64) string { return partyCaptionShown(t, two) })
	}
	c.slot("party photo", rateParty, 0, partyLen-(partyFlashAt+3.3), "*Casi nadie.")

	// the fall into hell and its last animation
	c.runs("hell fall", 1, hellFallLen, func(t float64) string {
		if i := hellFallCaptionAt(t); i >= 0 {
			return hellFallCaptions[i][0]
		}
		return ""
	})
	c.slot("hell end", 1, 0, hellSitT+hellTransformT*0.55, hellEndCaptions[0][0])
	c.slot("hell end", 1, 0, hellTransformT*0.45+hellHoldT+hellFadeT*0.6, hellEndCaptions[1][0])
	c.slot("hell end", 1, 0.8, hellFinaleCard, "¡Nuevos personajes en el VESTUARIO!")
	for _, cp := range hellFinaleCaps { // the comic finale of Murrey (hell_finale.go): readable and typed by the end
		c.slot("hell finale", 1, 0, cp.b-cp.a, cp.s[0])
		if cp.b-cp.a-finTypeLen(cp.s[0]) < 1.0 { // (it is read while it is typed: a full second must remain after the last letter)
			t.Errorf("hell finale: %q has %.2f s after it is typed", cp.s[0], cp.b-cp.a-finTypeLen(cp.s[0]))
		}
	}
	for _, l := range hellMurAll() { // Murrey's cameo in the fight (hell_murray.go)
		c.slot("hell Murrey", 1, 0, hellMurDur(l), l[0])
	}

	// Murray on the last cards: what is left of the 7 s of a line after it is typed
	for _, tab := range [][][2]string{finMurrayLines, finMurrayLinesNormal} {
		for _, l := range tab {
			c.slot("murray line", 1, finTypeLen(l[0]), finSayEvery, l[0])
			c.slot("murray line EN", 1, finTypeLen(l[1]), finSayEvery, l[0])
		}
	}

	// the invitation to the island (invite.go)
	for _, s := range inviteReadCues() {
		c.slot("invite", 1, 0, s.dur, s.text)
	}
	c.twoPlayers()
	if c.seen < 100 {
		t.Fatalf("only %d phrases were checked: the tables moved?", c.seen)
	}
}

// the formula itself
func TestReadNeedFormula(t *testing.T) {
	if readNeed("Hola") != readMin {
		t.Errorf("a short phrase needs %.2f s, not %.2f", readNeed("Hola"), readMin)
	}
	long := "Un texto de cincuenta y pico letras para la regla."
	if got, want := readNeed(long), readBase+readPerChar*float64(len([]rune(long))); got < want-1e-9 {
		t.Errorf("long phrase needs %.2f s, want >= %.2f", got, want)
	}
}

// oneVoice: every balloon of the table is of the same voice (they come one at a time).
func oneVoice(int) int { return 0 }

// twoPlayers: the scenes of two players (v1.9.1): the balloons and the captions go with the clock of each scene (slow
// stretches included) and nobody talks over himself or over the other.
func (c *readCheck) twoPlayers() {
	// intro: the two of them may talk at once, each one says one thing at a time
	c.runsC("intro 2P caption", introTwoClock, inCard, introTwoCaptionShown)
	c.slotsC("intro 2P bubble", introTwoClock, introTwoSays, func(w int) int {
		if w == isHead0 || w == isActor0 {
			return 0
		}
		return 1
	})
	// interludes
	c.runsC("car 2P caption", interTwoClock, interLen, func(t float64) string { return interCaptionShown(t, true) })
	c.slotsC("car 2P bubble", interTwoClock, carTwoSays(), oneVoice)
	c.runsC("boat 2P caption", boatTwoClock, boatLen, func(t float64) string { return boatCaptionShown(t, true) })
	c.slotsC("boat 2P bubble", boatTwoClock, boatSay2P, oneVoice)
	c.runsC("balloon 2P caption", balTwoClock, balloonLen, func(t float64) string { return balloonCaptionShown(t, true) })
	c.slotsC("balloon 2P bubble", balTwoClock, balloonSay2P, oneVoice)
	c.runsC("rocket 2P caption", rktTwoClock, rkSpace, func(t float64) string { return rocketCaptionShown(t, true) })
	c.runsC("rocket 2P flight", rktTwoClock, rocketLen, func(t float64) string {
		if t < rkSpace {
			return ""
		}
		return rocketFlightLine(t)
	})
	c.slotsC("rocket 2P bubble", rktTwoClock, rocketTwoSays(), func(w int) int { // the guard has his own windows
		if w == 1 {
			return 1
		}
		return 0
	})
	// endings: the street, the door and the bed of both
	g := &Game{stealth: true, stealth2: true}
	for _, secret := range []bool{false, true} {
		for _, st := range []int{endWalk, endDoor, endBed} {
			e := &endState{stage: st, trueEnd: secret, two: true}
			clk := endTwoClock(st, secret)
			name := fmt.Sprintf("ending 2P stage %d secret=%v", st, secret)
			c.runsC(name, clk, endLenFor(st, secret), func(tt float64) string {
				e.t = tt
				if st == endBed {
					return g.endCapShown(e, g.bedCaption)
				}
				return g.endCapShown(e, g.walkCaption)
			})
			c.slotsC(name+" bubble", clk, endTwoSays(st, secret), oneVoice)
		}
	}
}
