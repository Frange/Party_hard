package game

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------------------------------------------------------
// Area C tests (murfx_*.go): Murrey by your progress, hints, goodbye, advice on the way, the budgie, Keny's friends.
// ---------------------------------------------------------------------------------------------------------------------------

// murfxRestore puts the clocks and switches of area C back when the test ends (they are package state).
func murfxRestore(t *testing.T) {
	t.Helper()
	oNow, oForce, oBud, oCameo, oBudF, oSay := murfxNow, murfxChatForce, murfxBud, murfxCameo, murfxBudForce, murfxBudSayForce
	oCF := murfxCameoForce
	t.Cleanup(func() {
		murfxNow, murfxChatForce, murfxBud, murfxCameo, murfxBudForce, murfxBudSayForce = oNow, oForce, oBud, oCameo, oBudF, oSay
		murfxCameoForce = oCF
	})
	murfxChatForce, murfxBudForce, murfxBudSayForce, murfxCameoForce = "", -1, false, false
}

// murfxMenuGame: the gold menu with Murrey's icon in the room, his chat clean (a fresh session).
func murfxMenuGame(t *testing.T) *Game {
	t.Helper()
	murfxRestore(t)
	g := goldMenuGame(t)
	g.murChat = murreyChatSt{}
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	old, had := g.progress.Stats[murfxLastKey]
	t.Cleanup(func() {
		g.murChat = murreyChatSt{}
		if had {
			g.progress.Stats[murfxLastKey] = old
		} else {
			delete(g.progress.Stats, murfxLastKey)
		}
	})
	delete(g.progress.Stats, murfxLastKey)
	return g
}

// ---- texts --------------------------------------------------------------------------------------------------------------------

func TestMurfxTextsHaveEnglishAndFit(t *testing.T) {
	limits := map[string]int{"budgie": 26, "tips": 25, "hints": 38, "chat": 38, "keny": 48}
	check := func(name string, tb [][2]string, max int) {
		seen := map[string]bool{}
		for _, p := range tb {
			if p[0] == "" || p[1] == "" {
				t.Errorf("%s: an empty text %v", name, p)
			}
			if seen[p[0]] {
				t.Errorf("%s: repeated %q", name, p[0])
			}
			seen[p[0]] = true
			if n := len([]rune(p[0])); n > max {
				t.Errorf("%s: %q has %d letters (max %d)", name, p[0], n, max)
			}
			if n := len([]rune(p[1])); n > max+4 || (name == "tips" && n > max) {
				t.Errorf("%s: %q has %d letters in English (max %d)", name, p[1], n, max+4)
			}
			if langDataEN[p[0]] == "" {
				t.Errorf("%s: %q is not registered in langDataEN", name, p[0])
			}
		}
	}
	check("budgie", murfxBudgie, limits["budgie"])
	check("tips", murfxTipTxt, limits["tips"])
	check("hints", murfxHintTxt, limits["hints"])
	check("keny", murfxKeny, limits["keny"])
	for n, tb := range map[string][][2]string{"trophies": murfxTrophies, "percent": murfxPercent, "missing": murfxMissing,
		"islandP": murfxIslandPending, "islandW": murfxIslandWon, "bronze": murfxBronze, "silver": murfxSilver, "gold": murfxGold,
		"away1": murfxAway1, "away3": murfxAway3, "away7": murfxAway7, "away30": murfxAway30, "bye": murfxBye, "byeB": murfxByeBronze,
		"byeS": murfxByeSilver, "byeG": murfxByeGold} {
		check(n, tb, limits["chat"])
	}
	if len(murfxHintID) != len(murfxHintTxt) {
		t.Fatalf("hints: %d ids, %d texts", len(murfxHintID), len(murfxHintTxt))
	}
	if len(murfxTipIcon) != len(murfxTipTxt) {
		t.Fatalf("tips: %d icons, %d texts", len(murfxTipIcon), len(murfxTipTxt))
	}
}

// the exact phrases of the owner for the budgie are there, with at least six more of the same tone
func TestMurfxBudgiePhrases(t *testing.T) {
	want := []string{"¡A dormir!", "Tengo sueño", "Quiero dormir", "Odio la música alta"}
	for _, w := range want {
		found := false
		for _, p := range murfxBudgie {
			found = found || p[0] == w
		}
		if !found {
			t.Errorf("missing the owner's phrase %q", w)
		}
	}
	if len(murfxBudgie) < len(want)+6 {
		t.Errorf("only %d phrases (4 of the owner + at least 6)", len(murfxBudgie))
	}
}

// every line that can reach Murrey's menu bubble (progress, hints, greetings, goodbyes, the generic hint of EVERY trophy) fits his
// bubble in 2 lines, in 1 and 2 players and both languages
func TestMurfxChatLinesFitHisBubble(t *testing.T) {
	murfxRestore(t)
	snapshotLang(t)
	g := textGame()
	oTwo := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = oTwo })
	lines := murfxSampleLines()
	for _, tr := range trophyList { // the hint a trophy gets, own or generic
		lines = append(lines, murfxHintOf(tr))
		lines = append(lines, murfxHintGenericFor(tr))
	}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, two := range []bool{false, true} {
			twoPlayerMode = two
			l := murrayIconLayout()
			for _, p := range lines {
				s := pickLang(p)
				got := g.wrapLines(s, l.bw-20, 2)
				if len(got) > 2 || strings.Join(got, " ") != s {
					t.Errorf("[%s two=%v] %q does not fit his bubble: %v", lang, two, s, got)
				}
				for _, ln := range got {
					if w := g.textW(ln, 1.3); w > l.bw-12 {
						t.Errorf("[%s two=%v] %q: the line %q is %.0f px at his size, the bubble is %.0f", lang, two, s, ln, w, l.bw)
					}
				}
			}
		}
	}
}

// ---- C1: the lines of the progress --------------------------------------------------------------------------------------------

func TestMurfxAwayBand(t *testing.T) {
	const day = 86400
	for _, c := range []struct {
		prev, now int64
		want      int
	}{{0, 1e9, 0}, {-5, 1e9, 0}, {1e9, 1e9, 0}, {1e9, 1e9 - 10, 0}, {1e9, 1e9 + day - 1, 0}, {1e9, 1e9 + day, 1}, {1e9, 1e9 + 2*day, 1},
		{1e9, 1e9 + 3*day, 3}, {1e9, 1e9 + 7*day, 7}, {1e9, 1e9 + 29*day, 7}, {1e9, 1e9 + 30*day, 30}, {1e9, 1e9 + 400*day, 30}} {
		if got := murfxAwayBand(c.prev, c.now); got != c.want {
			t.Errorf("away(%d, %d) = %d, want %d", c.prev, c.now, got, c.want)
		}
	}
}

// coming back after a day: he greets you once; an old save (no key) and a short break: nothing; the clock is written
func TestMurfxGreetsAfterTimeAway(t *testing.T) {
	g := murfxMenuGame(t)
	snapshotLang(t)
	uiLang, gameLang = "es", "es"
	now := int64(1_800_000_000)
	murfxNow = func() int64 { return now }
	tables := [][][2]string{murfxAway1, murfxAway3, murfxAway7, murfxAway30}
	for i, days := range []int64{1, 3, 7, 30} {
		g.murChat = murreyChatSt{}
		g.progress.Stats[murfxLastKey] = int(now - days*86400 - 5)
		frames(t, g, 3)
		if !g.murChat.has || !g.murChat.greeted {
			t.Fatalf("%d days away: no greeting", days)
		}
		ok := false
		for _, p := range tables[i] {
			ok = ok || p == g.murChat.cur
		}
		if !ok {
			t.Errorf("%d days away: greeted with %v, not a line of its band", days, g.murChat.cur)
		}
		if g.progress.Stats[murfxLastKey] != int(now) {
			t.Errorf("the clock was not written: %d", g.progress.Stats[murfxLastKey])
		}
	}
	// an old save: no key, no greeting; a break of 20 hours: none either
	for _, prev := range []int{0, int(now - 20*3600)} {
		g.murChat = murreyChatSt{}
		delete(g.progress.Stats, murfxLastKey)
		if prev != 0 {
			g.progress.Stats[murfxLastKey] = prev
		}
		frames(t, g, 3)
		if g.murChat.has {
			t.Errorf("prev=%d: he greeted without reason: %v", prev, g.murChat.cur)
		}
		if g.progress.Stats[murfxLastKey] != int(now) {
			t.Errorf("prev=%d: the clock was not started", prev)
		}
	}
	// the clock moves on while the menu stays open
	murfxNow = func() int64 { return now + 3600 }
	frames(t, g, int(murfxStampEvery*60)+30)
	if g.progress.Stats[murfxLastKey] != int(now+3600) {
		t.Errorf("the clock did not follow the menu: %d", g.progress.Stats[murfxLastKey])
	}
}

// the mode sets the tone: bronze distrustful, silver respectful-ish, gold respectful (each line from its own table)
func TestMurfxTierTones(t *testing.T) {
	g := murfxMenuGame(t)
	for tier, tb := range map[int][][2]string{tierBronze: murfxBronze, tierSilver: murfxSilver, tierGold: murfxGold} {
		g.dbg.tier = tier + 1
		t.Cleanup(func() { g.dbg.tier = 0 })
		for i := 0; i < 20; i++ {
			l, ok := g.murfxCtxLines()["tier"]
			if !ok {
				t.Fatalf("tier %d: no line", tier)
			}
			in := false
			for _, p := range tb {
				in = in || p == l
			}
			if !in {
				t.Fatalf("tier %d said %v, not from its own table", tier, l)
			}
		}
	}
	g.dbg.tier = tierNormal + 1
	if _, ok := g.murfxCtxLines()["tier"]; ok {
		t.Error("the basic mode has no tone line")
	}
	g.dbg.tier = 0
}

// trophies, percent, missing parties and the island each come from the real save
func TestMurfxLinesFollowTheSave(t *testing.T) {
	g := murfxMenuGame(t)
	snapshotLang(t)
	uiLang = "es"
	prevT := g.progress.Trophies
	t.Cleanup(func() { g.progress.Trophies = prevT; delete(g.progress.Stats, "won_island") })
	g.progress.Trophies = map[string]bool{}
	if _, ok := g.murfxCtxLines()["trophies"]; ok {
		t.Error("a line about trophies with none won")
	}
	n := 0
	for _, tr := range trophyList {
		if !tr.optional() && n < 41 {
			g.progress.Trophies[tr.id] = true
			n++
		}
	}
	for i := 0; i < 30; i++ {
		l := g.murfxCtxLines()["trophies"]
		if !strings.Contains(l[0], "41") || strings.Contains(l[0], "{") || !strings.Contains(l[1], "41") {
			t.Fatalf("the trophies line does not carry the count: %v", l)
		}
	}
	delete(g.progress.Stats, "won_island")
	has := func(tb [][2]string, l [2]string) bool {
		for _, p := range tb {
			if p == l {
				return true
			}
		}
		return false
	}
	for i := 0; i < 20; i++ {
		if l := g.murfxCtxLines()["island"]; !has(murfxIslandPending, l) {
			t.Fatalf("island pending, but he said %v", l)
		}
	}
	g.progress.Stats["won_island"] = 1
	for i := 0; i < 20; i++ {
		if l := g.murfxCtxLines()["island"]; !has(murfxIslandWon, l) {
			t.Fatalf("island won, but he said %v", l)
		}
	}
	if p := complPercent(g.complParts()); p > 0 {
		l := g.murfxCtxLines()["percent"]
		if !strings.Contains(l[0], itoa(p)) || strings.Contains(l[0], "{") {
			t.Errorf("percent line %v for %d %%", l, p)
		}
	}
}

// the chat still changes quip every period, and now and then it is a line of the progress
func TestMurfxChatMixesProgressAndQuips(t *testing.T) {
	g := murfxMenuGame(t)
	snapshotLang(t)
	uiLang = "es"
	g.progress.Stats[murfxLastKey] = int(murfxNow())
	g.murChat = murreyChatSt{seed: 77, stamped: true, greeted: true}
	g.murray.iconForce = true
	ctx, base := 0, 0
	for i := 0; i < 400; i++ {
		g.murChat.t = murreyChatEvery
		g.murreyChatTick(0)
		if g.murChat.has {
			ctx++
		} else {
			base++
		}
	}
	if ctx < 100 || base < 60 {
		t.Errorf("of 400 quips %d came from the progress and %d were plain: expected a mix", ctx, base)
	}
}

// ---- C2: hints ---------------------------------------------------------------------------------------------------------------

func TestMurfxHints(t *testing.T) {
	ids := map[string]Trophy{}
	for _, tr := range trophyList {
		ids[tr.id] = tr
	}
	own := 0
	for _, id := range murfxHintID {
		if _, ok := ids[id]; !ok {
			t.Errorf("a hint for the unknown trophy %q", id)
		}
		own++
	}
	if own < 20+20 {
		t.Errorf("only %d own hints (at least 20 of the typical ones; the target is more)", own)
	}
	for _, tr := range trophyList { // every trophy has something to say (own, its short "how" or its name)
		h := murfxHintOf(tr)
		if h[0] == "" || h[1] == "" {
			t.Errorf("%s: no hint", tr.id)
		}
	}
	// the hint is for a trophy you still miss, and never an optional 2-player one unless it is the only one missing
	g := murfxMenuGame(t)
	prevT := g.progress.Trophies
	t.Cleanup(func() { g.progress.Trophies = prevT })
	g.progress.Trophies = map[string]bool{}
	for _, tr := range trophyList {
		if !tr.optional() {
			g.progress.Trophies[tr.id] = true
		}
	}
	for _, p := range g.murfxPendingTrophies() {
		if !p.optional() {
			t.Fatalf("a won trophy is pending: %s", p.id)
		}
	}
	if len(g.murfxPendingTrophies()) != trophyOptTotal() {
		t.Errorf("with every main trophy won the optional ones are all that is left: %d", len(g.murfxPendingTrophies()))
	}
	g.progress.Trophies["t_first"] = false
	pend := g.murfxPendingTrophies()
	if len(pend) != 1 || pend[0].id != "t_first" {
		t.Fatalf("pending: %v", pend)
	}
	want := murfxHintTxt[0]
	if murfxHintID[0] != "t_first" || murfxHintOf(pend[0]) != want {
		t.Errorf("hint for t_first: %v", murfxHintOf(pend[0]))
	}
	for i := 0; i < 60; i++ {
		if l := g.murfxCtxLines()["hint"]; l != want {
			t.Fatalf("with t_first the only missing trophy he hinted %v", l)
		}
	}
}

// ---- C3: the goodbye ---------------------------------------------------------------------------------------------------------

func TestMurfxByeVariants(t *testing.T) {
	g := murfxMenuGame(t)
	for tier := tierBronze; tier <= tierGold; tier++ {
		g.dbg.tier = tier + 1
		if n := len(g.murfxByeLines()); n < 7 {
			t.Errorf("tier %d: %d goodbyes", tier, n)
		}
	}
	g.dbg.tier = 0
	total := len(murfxBye) + len(murfxByeBronze) + len(murfxByeSilver) + len(murfxByeGold)
	if total < 10 {
		t.Errorf("%d goodbyes in all, at least 10 wanted", total)
	}
	for _, w := range []string{"Vuelve cuando tengas ganas de sufrir.", "Te espero."} {
		found := false
		for _, p := range murfxBye {
			found = found || p[0] == w
		}
		if !found {
			t.Errorf("missing the owner's goodbye %q", w)
		}
	}
	if murfxByeSecs > 1.5 {
		t.Errorf("the goodbye stays %.1f s (max 1.5)", murfxByeSecs)
	}
}

// SALIR with Murrey in the room: he says it first, the menu is frozen, the program closes within 1.5 s; without him it closes at once
func TestMurfxQuitFlow(t *testing.T) {
	g := murfxMenuGame(t)
	snapshotLang(t)
	uiLang, gameLang = "es", "es"
	quitRow := -1
	for i, id := range g.menuList() {
		if id == menuQuit {
			quitRow = i
		}
	}
	if quitRow < 0 || !g.murrayIconShown() {
		t.Fatal("no SALIR row or no Murrey")
	}
	press := func() error {
		g.mainSel = quitRow
		navFake = map[Action]bool{actConfirm: true}
		defer func() { navFake = nil }()
		return g.Update()
	}
	if err := press(); err != nil {
		t.Fatalf("it closed at once with Murrey in the room: %v", err)
	}
	if !g.murChat.bye || !g.murChat.has {
		t.Fatal("no goodbye started")
	}
	said := g.murChat.cur
	inTable := false
	for _, p := range g.murfxByeLines() {
		inTable = inTable || p == said
	}
	if !inTable {
		t.Errorf("he said %v, not a goodbye", said)
	}
	if g.murreyChatText() != said[0] {
		t.Errorf("his bubble shows %q, not the goodbye", g.murreyChatText())
	}
	var err error
	frame := 0
	for ; frame < 60*3 && err == nil; frame++ {
		navFake = map[Action]bool{actDown: frame%2 == 0}
		err = g.Update()
	}
	navFake = nil
	if err != ebiten.Termination {
		t.Fatalf("the program did not close: %v", err)
	}
	if secs := float64(frame) / 60; secs > murfxByeSecs+0.1 || secs < 0.5 {
		t.Errorf("the goodbye lasted %.2f s", secs)
	}
	if g.mainSel != quitRow {
		t.Error("the menu moved during the goodbye")
	}
	// no Murrey in the room (before the offer): SALIR closes at once
	g2 := murfxMenuGame(t)
	g2.progress.DebugPrize, g2.progress.HellDone = 0, false
	g2.murray.iconForce = false
	if g2.murrayIconShown() {
		t.Fatal("the icon shows")
	}
	g2.mainSel = quitRow
	navFake = map[Action]bool{actConfirm: true}
	err = g2.Update()
	navFake = nil
	if err != ebiten.Termination {
		t.Errorf("without Murrey SALIR did not close at once: %v", err)
	}
}

// ---- C4: advice on the way ---------------------------------------------------------------------------------------------------

func TestMurfxTipPerPlayableParty(t *testing.T) {
	g := textGame()
	snapshotLang(t)
	for _, e := range campaignLevels {
		if e.retired || e.icon == "" {
			continue
		}
		if _, ok := murfxTipOf(e.icon); !ok {
			t.Errorf("no advice for the party %q", e.icon)
		}
	}
	if _, ok := murfxTipOf("jurassic"); !ok {
		t.Error("no advice for the island")
	}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for i, ic := range murfxTipIcon {
			s := murfxTipLine(murfxTipTxt[i])
			x, y, w, h := g.murfxTipRect(s)
			if x < 16 || x+w > screenW-16 || y < 16 {
				t.Errorf("[%s] %s: the band %v,%v %vx%v is within 16 px of the edge", lang, ic, x, y, w, h)
			}
			if tw := g.textW(s, murfxTipScale); tw+24 > screenW-32 {
				t.Errorf("[%s] %s: %q is too wide (%.0f px)", lang, ic, s, tw)
			}
		}
	}
	if p, _ := murfxTipOf("bull"); !strings.Contains(p[0], "toros") {
		t.Errorf("the bulls advice: %v", p)
	}
}

// the band does not touch any other text of the screens it appears on: it is at the top (y 16..42), they live elsewhere; and in the helicopter
// arrival it waits until the titles of the space and of the Earth (also at the top) are gone
func TestMurfxTipClearOfOtherTexts(t *testing.T) {
	g := textGame()
	snapshotLang(t)
	bandTop, bandBot := murfxTipY, murfxTipY+murfxTipH
	type box struct {
		name        string
		y0, y1      float64
		fromTo      [2]float64 // when (seconds of the screen), 0,0 = always
		isInterlude bool
	}
	// rects that live on those screens (y ranges): the skip hint (y 524, 7 px), the caption boxes of the interludes (y 478..520), the
	// flight sign of the arrival (y 436..480), the speech bubbles over the heroes (they start at y >= 56 for a hero 90 px tall on the street)
	for _, b := range []box{{"skip hint", 520, 540, [2]float64{}, true}, {"caption", 476, 522, [2]float64{}, true}, {"flight sign", 436, 480, [2]float64{}, false}} {
		if b.y0 < bandBot+12 {
			t.Errorf("%s (y %v..%v) is within 12 px of the band (%v..%v)", b.name, b.y0, b.y1, bandTop, bandBot)
		}
	}
	// arrival: the titles of the space (0.3..3.0 s) and the Earth (arrEarthT+0.3 .. +2.0) use y 22; the advice starts after both
	earthEnd := arrEarthT + 2.0
	if start := arrTravel + 0.6; start < earthEnd+1 {
		t.Errorf("the advice of the arrival starts at %.1f s, the Earth title ends at %.1f", start, earthEnd)
	}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		s := murfxTipLine(murfxTipTxt[0])
		_, y, _, h := g.murfxTipRect(s)
		if y < 16 || y+h > bandBot+0.1 {
			t.Errorf("band geometry %v %v", y, h)
		}
	}
	// the advice is up for a while at the start and gone before the end of the screens that carry it
	if a := murfxTipAlpha(murfxTipFrom-0.01, murfxTipFrom, murfxTipLen); a != 0 {
		t.Errorf("visible before its time: %v", a)
	}
	if a := murfxTipAlpha(murfxTipFrom+murfxTipLen/2, murfxTipFrom, murfxTipLen); a < 0.99 {
		t.Errorf("not fully visible in the middle: %v", a)
	}
	if a := murfxTipAlpha(murfxTipFrom+murfxTipLen+0.1, murfxTipFrom, murfxTipLen); a != 0 {
		t.Errorf("visible after its time: %v", a)
	}
	if murfxTipFrom+murfxTipLen > itFadeOut || murfxTipFrom+murfxTipLen > rocketLen {
		t.Error("the advice would still be up when the interlude fades out")
	}
}

// ---- C5: the budgie talks --------------------------------------------------------------------------------------------------

func TestMurfxBudgieTalksNowAndThenAlone(t *testing.T) {
	g := murfxMenuGame(t)
	snapshotLang(t)
	uiLang = "es"
	g.mode = ModeMenu
	g.murray = murrayOffer{}
	murfxBud = murfxBudSt{}
	// other tests (the ending scenes of the bedroom, the budgie flights) can leave these on: the budgie would not talk
	oBedDead, oBedBird, oGagNow := bedSceneDead, bedSceneBird, gagNowID
	bedSceneDead, bedSceneBird, gagNowID = false, false, -1
	t.Cleanup(func() { bedSceneDead, bedSceneBird, gagNowID = oBedDead, oBedBird, oGagNow })
	said := map[string]bool{}
	up := 0.0
	prev := false
	n := 0
	for tt := 0.0; tt < 600; tt += 1.0 / 30 {
		g.murfxBudStep(tt)
		now := murfxBudSpeaking(tt)
		if now {
			up += 1.0 / 30
			said[murfxBud.txt[0]] = true
		}
		if now && !prev {
			n++
		}
		prev = now
	}
	if n < 8 || n > 40 {
		t.Errorf("%d sayings in 10 minutes", n)
	}
	if len(said) < 6 {
		t.Errorf("only %d different phrases in 10 minutes", len(said))
	}
	if per := up / float64(n); per < 2.5 || per > murfxBudShow+0.2 {
		t.Errorf("each bubble stays %.1f s", per)
	}
	// never during Murrey's talk or the blood, nor in the scenes of the endings
	for name, on := range map[string]func(){
		"talk":  func() { g.murray.phase = murrayTalk },
		"blood": func() { g.blood.on = true },
		"scene": func() { bedSceneBird = true },
		"gag":   func() { gagNowID = 1 },
		"bye":   func() { g.murChat.bye = true },
	} {
		oGag := gagNowID
		g.murray, g.blood, bedSceneBird, gagNowID, g.murChat.bye = murrayOffer{}, bloodFx{}, false, -1, false
		on()
		murfxBud = murfxBudSt{}
		for tt := 0.0; tt < 120; tt += 1.0 / 30 {
			g.murfxBudStep(tt)
			if murfxBudSpeaking(tt) {
				t.Fatalf("%s: the budgie talked", name)
			}
		}
		g.murray, g.blood, bedSceneBird, gagNowID, g.murChat.bye = murrayOffer{}, bloodFx{}, false, oGag, false
	}
	// not in any other screen
	g.mode = ModePlay
	murfxBud = murfxBudSt{}
	for tt := 0.0; tt < 120; tt += 1.0 / 30 {
		g.murfxBudStep(tt)
		if murfxBudSpeaking(tt) {
			t.Fatal("the budgie talked outside the menu")
		}
	}
	g.mode = ModeMenu
}

// one bubble at a time: while the bird talks, Murrey's chat bubble is hidden (the draw skips it); the bubble of the bird stays clear of
// the list, the mode name, the version lines and Murrey's own icon, wherever the bird is
func TestMurfxBudgieBubbleClear(t *testing.T) {
	g := murfxMenuGame(t)
	snapshotLang(t)
	g.murray.iconForce = true
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, two := range []bool{false, true} {
			twoPlayerMode = two
			for _, sp := range budgieSpots(two) {
				for _, p := range murfxBudgie {
					s := pickLang(p)
					bx, by, bw, bh, _, ok := g.murfxBudBubbleRect(sp.x, sp.y, s)
					if bx < 16 || by < 16 || bx+bw > screenW-16 || by+bh > screenH-16 {
						t.Errorf("[%s two=%v] %s %q: the bubble %v,%v %vx%v is within 16 px of the edge", lang, two, sp.name, s, bx, by, bw, bh)
					}
					if !ok {
						continue // dropped: it would touch something; fine
					}
					for _, r := range g.murfxBudAvoid() {
						if bx < r[0]+r[2]+8 && bx+bw+8 > r[0] && by < r[1]+r[3]+8 && by+bh+8 > r[1] {
							t.Errorf("[%s two=%v] %s %q touches %v", lang, two, sp.name, s, r)
						}
					}
				}
			}
		}
	}
	// in at least most of the places the bubble is shown (it is not dropped everywhere)
	shown, all := 0, 0
	uiLang = "es"
	twoPlayerMode = false
	for _, sp := range budgieSpots(false) {
		for _, p := range murfxBudgie {
			all++
			if _, _, _, _, _, ok := g.murfxBudBubbleRect(sp.x, sp.y, p[0]); ok {
				shown++
			}
		}
	}
	if shown*10 < all*6 {
		t.Errorf("the bubble is dropped too often: %d of %d", all-shown, all)
	}
	murfxBud = murfxBudSt{init: true, until: 100, next: 200}
	if !murfxBudSpeaking(98) || murfxBudSpeaking(100.5) || murfxBudSpeaking(90) {
		t.Error("the speaking window is wrong")
	}
}

// ---- C6: cosmetics ---------------------------------------------------------------------------------------------------------

func TestMurfxCosmeticsFromOptionalTrophies(t *testing.T) {
	murfxRestore(t)
	if len(murfxCosmeticTrophy) != 6 || len(murfxCosmeticNames) != 6 || len(murfxCosmeticDescs) != 6 {
		t.Fatal("six cosmetics expected")
	}
	byID := map[string]Trophy{}
	for _, tr := range trophyList {
		byID[tr.id] = tr
	}
	seen := map[string]bool{}
	for i, id := range murfxCosmeticTrophy {
		tr, ok := byID[id]
		if !ok || !tr.optional() {
			t.Fatalf("%s is not an optional trophy", id)
		}
		if tr.reward.name != murfxCosmeticNames[i][0] || tr.reward.desc != murfxCosmeticDescs[i][0] {
			t.Errorf("%s: its prize is %q, not the cosmetic %q", id, tr.reward.name, murfxCosmeticNames[i][0])
		}
		if strings.Contains(tr.reward.name, "Medalla") || seen[tr.reward.name] || tr.reward.tab != -1 {
			t.Errorf("%s: prize %q (tab %d)", id, tr.reward.name, tr.reward.tab)
		}
		seen[tr.reward.name] = true
		if langDataEN[murfxCosmeticNames[i][0]] == "" || langDataEN[murfxCosmeticDescs[i][0]] == "" {
			t.Errorf("%s: English of the prize missing", id)
		}
		if px := murfxHatPixels(i, false); len(px) < 3 {
			t.Errorf("cosmetic %d: %d pixels perched", i, len(px))
		}
		if px := murfxHatPixels(i, true); len(px) < 3 {
			t.Errorf("cosmetic %d: %d pixels flying", i, len(px))
		}
	}
	// the other two optional trophies keep their shop items (the coat and the cap); the shop catalogue is untouched
	for _, id := range []string{"t_medic", "t_jailhelp"} {
		if byID[id].reward.tab < 0 {
			t.Errorf("%s lost its shop reward", id)
		}
	}
	// the save decides: the trophy won = the cosmetic is on; an old save with them has them; the room picks one by its seed
	g := murfxMenuGame(t)
	prevT := g.progress.Trophies
	t.Cleanup(func() { g.progress.Trophies = prevT })
	g.progress.Trophies = map[string]bool{}
	if g.murfxCosmeticNow(5) != -1 {
		t.Error("a cosmetic without the trophy")
	}
	g.progress.Trophies["t2_clean"] = true
	if k := g.murfxCosmeticNow(5); k != budCrown {
		t.Errorf("t2_clean should give the crown, got %d", k)
	}
	g.progress.Trophies["t2_duet"] = true
	got := map[int]bool{}
	for seed := uint32(0); seed < 6; seed++ {
		got[g.murfxCosmeticNow(seed)] = true
	}
	if len(got) != 2 || !got[budCrown] || !got[budPartyHat] {
		t.Errorf("with two trophies the room should rotate between two cosmetics: %v", got)
	}
	murfxBudForce = budTie
	if g.murfxCosmeticNow(0) != budTie {
		t.Error("the capture override does not work")
	}
}

// the cosmetics sit on the head (or the chest for the tie) of the bird and nowhere else: every pixel is within the head box or just above
func TestMurfxCosmeticPixelsOnTheHead(t *testing.T) {
	for k := 0; k < 6; k++ {
		for _, fly := range []bool{false, true} {
			h, w, hgt := budHeadPerch, 6, 12
			if fly {
				h, w, hgt = budHeadFly, 11, 8
			}
			for _, p := range murfxHatPixels(k, fly) {
				if p.x < h.x0-2 || p.x > h.x1+2 || p.x < 0 || p.x >= w {
					t.Errorf("cosmetic %d fly=%v: pixel %v is off the head columns [%d,%d]", k, fly, p, h.x0, h.x1)
				}
				if p.y < h.top-4 || p.y >= hgt {
					t.Errorf("cosmetic %d fly=%v: pixel %v is off the bird", k, fly, p)
				}
			}
		}
	}
	ebiten.NewImage(8, 8).Deallocate()
}

// ---- C7: the cameo -----------------------------------------------------------------------------------------------------------

func TestMurfxCameoOddsAndPath(t *testing.T) {
	murfxRestore(t)
	murfxBud = murfxBudSt{}
	yes := 0
	for i := 0; i < 4000; i++ {
		if on, _ := murfxCameoRoll(); on {
			yes++
		}
	}
	if yes < 800 || yes > 1200 {
		t.Errorf("%d cameos in 4000 victories (about 1 in %d expected)", yes, murfxCameoOdds)
	}
	for _, dir := range []float64{1, -1} {
		var xs []float64
		for tt := 0.0; tt < murfxCameoDelay+murfxCameoLen+1; tt += 0.05 {
			x, y, ok := murfxCameoPos(tt, dir)
			if !ok {
				continue
			}
			if y < 1 || y+murfxCameoH > 14 {
				t.Fatalf("the bird leaves its lane: y=%v", y)
			}
			xs = append(xs, x)
		}
		if len(xs) < 50 {
			t.Fatalf("only %d positions", len(xs))
		}
		first, last := xs[0], xs[len(xs)-1]
		if dir > 0 && (first > -5 || last < screenW-15) || dir < 0 && (first < screenW-15 || last > -5) {
			t.Errorf("dir %v: the bird goes from %v to %v and does not cross the page", dir, first, last)
		}
	}
	if _, _, ok := murfxCameoPos(0, 1); ok {
		t.Error("the bird is on screen before its delay")
	}
}

// the lane of the bird (the torn top edge, y < 14) holds no text, block, banner or medal of any page, in both languages and for the whole
// set of pages of the tests of the newspaper
func TestMurfxCameoLaneIsFreeOfText(t *testing.T) {
	murfxRestore(t)
	lane := int(murfxCameoY) + murfxCameoH + 2 // bottom of the lane with the wave
	for _, lang := range []string{"es", "en"} {
		inLang(t, lang, func() {
			for vi, d := range paperVariants() {
				for st := 0; st < 2; st++ {
					_, lay := renderPaper(d, st)
					for _, tx := range lay.texts {
						if tx.y < lane+2 {
							t.Errorf("%s v%d: the text %q starts at y=%d (lane ends at %d)", lang, vi, tx.s, tx.y, lane)
						}
					}
					for _, b := range lay.blocks {
						if b.y < lane+2 {
							t.Errorf("%s v%d: the block %s starts at y=%d", lang, vi, b.kind, b.y)
						}
					}
					if lay.banner.y < lane+2 {
						t.Errorf("%s v%d: the banner is in the lane", lang, vi)
					}
				}
			}
		})
	}
}

// the cameo is drawn on the victory screen only: not in the other screens, not in STEALTH; one roll per screen
func TestMurfxCameoOnlyOnTheNewspaper(t *testing.T) {
	g := murfxMenuGame(t)
	murfxCameoForce = true
	dst := ebiten.NewImage(screenW, screenH)
	defer dst.Deallocate()
	g.mode = ModeMenu
	g.murfxCameoDraw(dst)
	if murfxCameo.rolled {
		t.Error("it rolled in the menu")
	}
	g.mode = ModeLevelDone
	g.stealth = false
	t.Cleanup(func() { g.mode = ModeMenu })
	g.tick = 1000
	g.murfxCameoDraw(dst)
	if !murfxCameo.rolled || !murfxCameo.on {
		t.Fatal("no cameo on the victory screen (forced)")
	}
	s := murfxCameo.serial
	for i := 0; i < 200; i++ {
		g.tick++
		g.murfxCameoDraw(dst)
	}
	if murfxCameo.serial != s {
		t.Error("it rolled again on the same screen")
	}
	if murfxCameo.t < 3 || murfxCameo.t > 4 {
		t.Errorf("the clock of the cameo is %.2f after 200 frames", murfxCameo.t)
	}
	g.mode = ModeMenu
	g.murfxCameoDraw(dst)
	if murfxCameo.rolled {
		t.Error("the roll was not reset when the screen closed")
	}
	g.stealth = true
	g.mode = ModeLevelDone
	g.murfxCameoDraw(dst)
	g.stealth = false
	if murfxCameo.rolled {
		t.Error("it rolled in STEALTH")
	}
}

// ---- C8: Keny ---------------------------------------------------------------------------------------------------------------

func TestMurfxKenyFriendsCry(t *testing.T) {
	murfxRestore(t)
	g, gu := kennyGame(t)
	// five guests: three close to Keny, two far away
	var others []*Guest
	for _, x := range g.guests {
		if x != nil && x != gu && !x.dead && x.cs != nil && x.cs.Spec != nil {
			others = append(others, x)
		}
	}
	if len(others) < 5 {
		t.Skip("not enough guests in this party")
	}
	type st struct {
		pos  Vec
		icon string
		it   float64
	}
	saved := map[*Guest]st{}
	for _, x := range g.guests {
		if x != nil {
			saved[x] = st{x.pos, x.icon, x.iconT}
		}
	}
	t.Cleanup(func() {
		for x, s := range saved {
			x.pos, x.icon, x.iconT = s.pos, s.icon, s.it
		}
	})
	for _, x := range g.guests { // everybody far, then three close
		if x != nil && x != gu {
			x.pos = Vec{gu.pos.X + 900, gu.pos.Y + 900}
			x.icon, x.iconT = "", 0
		}
	}
	for i := 0; i < 3; i++ {
		others[i].pos = Vec{gu.pos.X + 40 + 30*float64(i), gu.pos.Y}
	}
	killKenny(g, gu, 1)
	crying := 0
	bad := []string{"hijo", "puta", "mierda", "joder", "cabron", "cabrón", "coño"}
	for i, x := range others {
		if x.icon == "" {
			if i < 2 {
				t.Errorf("one of the two closest guests said nothing")
			}
			continue
		}
		if i >= 3 {
			t.Errorf("a far guest cried out: %q", x.icon)
		}
		crying++
		ok := false
		for _, p := range murfxKeny {
			ok = ok || p[0] == x.icon
		}
		if !ok || !strings.Contains(x.icon, "Keny") {
			t.Errorf("a cry that is not Keny's: %q", x.icon)
		}
		for _, b := range bad {
			if strings.Contains(strings.ToLower(x.icon), b) {
				t.Errorf("swearing: %q", x.icon)
			}
		}
		if x.iconT <= 0 {
			t.Errorf("the cry has no time")
		}
	}
	if crying < 2 || crying > 3 {
		t.Errorf("%d guests cried out (2 or 3 wanted)", crying)
	}
	// the exact line of the owner exists, in English with the spelling Keny
	if murfxKeny[0][0] != "¡Han matado a Keny!" || !strings.Contains(murfxKeny[0][1], "Keny") {
		t.Errorf("the first cry: %v", murfxKeny[0])
	}
	// a kill of somebody else (or by a trap) makes nobody cry
	for _, x := range others {
		x.icon, x.iconT = "", 0
	}
	gu.cs.Spec.Name = "kyle"
	killKenny(g, gu, 1)
	for _, x := range others {
		if x.icon != "" && strings.Contains(x.icon, "Keny") {
			t.Errorf("a cry for Keny when somebody else died: %q", x.icon)
		}
	}
}

// C10: a window another test left open on the shared game (the trophy list, the help, the pause) must not freeze the menu of the
// Murrey tests: prizeGame closes them (this is what made "Murrey did not come" with -shuffle).
func TestMurfxPrizeGameClosesWindowsLeftOpen(t *testing.T) {
	g := prizeGame(t)
	oPause, oPauseNow := g.pause, pauseNow
	t.Cleanup(func() { g.trophyOv, g.helpOv, g.pause, pauseNow = false, false, oPause, oPauseNow })
	g.trophyOv, g.helpOv, g.pause.open = true, true, true // what a test that failed halfway could leave
	pauseNow = true
	g2 := pendingGame(t)
	if g2 != g || g.trophyOv || g.helpOv || g.pause.open || pauseNow {
		t.Fatalf("a window was left open: trophy=%v help=%v pause=%v", g.trophyOv, g.helpOv, g.pause.open)
	}
	frames(t, g, int(murrayWait*60)+10)
	if g.murray.phase != murrayTalk {
		t.Fatal("Murrey did not come on a clean menu")
	}
}

// C10: "That car owes me a pear!" (a bubble of a street scene) sat on the vendor's "[E] Buy (free)": the prompt of the vendor is not a prop,
// so the bubbles did not know it (usePromptRects). Now they keep off it, wherever the bubble is asked for, 1 and 2 players.
func TestMurfxVendorPromptKeepsBubblesOff(t *testing.T) {
	ran := 0
	for _, two := range []bool{false, true} {
		g := peStart(t, "vendor", two)
		t.Cleanup(func() { g.bubbles = nil })
		setup := func(g *Game) { g.lvl.graded = true }
		s := vendorAtStop(t, g)
		g.p.pos = g.lvl.NearestFree(Vec{s.mem.gu.pos.X + 14, s.mem.gu.pos.Y + 6})
		if two {
			g.p2.pos = g.lvl.NearestFree(Vec{s.mem.gu.pos.X - 14, s.mem.gu.pos.Y + 6})
		}
		s.mem.gu.icon = ""
		if !s.canSell(g, g.p) {
			continue
		}
		for _, gu := range g.guests {
			gu.icon = ""
		}
		want := vendorPrompt
		ran++
		for dy := -60.0; dy <= 20; dy += 10 {
			for dx := -40.0; dx <= 40; dx += 20 {
				g.bubbles = nil
				g.bubbleAt(Vec{g.p.pos.X + dx, g.p.pos.Y + dy}, "¡Ese coche me debe una pera!", 30)
				rec, err := auditRender(g, auditShot{name: "vendor", setup: setup}, "en")
				if err != "" {
					t.Fatal(err)
				}
				for _, f := range auditCheck("vendor en", rec, false, auditAllow, auditOutside) {
					if strings.Contains(f.msg, want) || strings.Contains(f.msg, langDataEN[want]) {
						t.Errorf("2P=%v dx=%v dy=%v: %s", two, dx, dy, f.msg)
					}
				}
			}
		}
	}
	if ran == 0 {
		t.Skip("the vendor could not sell in this party")
	}
}
