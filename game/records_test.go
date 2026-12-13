package game

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// recGame: the shared one-player game in the first party, with an empty progress in memory and no records pending.
func recGame(t *testing.T) *Game {
	t.Helper()
	g := medalGame(t)
	g.loadLevel(campaignIdx("house"))
	g.progress.Stats = map[string]int{}
	g.progress.CharKills = nil
	g.rec = recState{}
	g.points = 0
	t.Cleanup(func() { g.rec = recState{}; g.progress.Stats = map[string]int{}; g.progress.CharKills = nil })
	return g
}

func recHouse() string { return levelDefs[campaignIdx("house")].Icon }

// A1: the streak pops up only when it beats the saved record and is >= recMinStreak, once per party.
func TestRecordStreakOnlyWhenBeaten(t *testing.T) {
	g := recGame(t)
	set := func(n int) { g.run.streakN[0] = n; g.recStreakKill(0) }
	for n := 1; n < recMinStreak; n++ {
		set(n)
	}
	if len(g.rec.q) != 0 || g.progress.Stats[recStreakKey] != recMinStreak-1 {
		t.Fatalf("a trivial streak (%d) popped up or was not saved: q=%d best=%d", recMinStreak-1, len(g.rec.q), g.progress.Stats[recStreakKey])
	}
	set(recMinStreak) // beats 4 and reaches the threshold
	if len(g.rec.q) != 1 || !strings.Contains(g.rec.q[0].head, "RÉCORD DE RACHA") {
		t.Fatalf("5 beating 4 must pop up once: %+v", g.rec.q)
	}
	set(recMinStreak + 1) // the same party: saved, no second pop-up
	set(recMinStreak + 2)
	if len(g.rec.q) != 1 || g.progress.Stats[recStreakKey] != recMinStreak+2 || g.progress.Stats[recStreakLvKey(recHouse())] != recMinStreak+2 {
		t.Fatalf("one pop-up per party and the record keeps growing: q=%d best=%d lv=%d", len(g.rec.q), g.progress.Stats[recStreakKey], g.progress.Stats[recStreakLvKey(recHouse())])
	}
	// another party: a streak that does not beat the record is silent; one that does, says what it beat
	g.rec.q = nil
	g.rec.lvl = nil // (a new Level)
	set(recMinStreak + 1)
	if len(g.rec.q) != 0 {
		t.Fatalf("a streak below the record popped up: %+v", g.rec.q)
	}
	set(recMinStreak + 3)
	if len(g.rec.q) != 1 || !strings.Contains(g.rec.q[0].sub, fmt.Sprint(recMinStreak+2)) {
		t.Fatalf("beating 7 with 8 must say 'before: 7': %+v", g.rec.q)
	}
	// never in hell / stealth / a RETO DE HOY
	g.rec = recState{}
	g.stealth = true
	before := g.progress.Stats[recStreakKey]
	set(before + 20)
	g.stealth = false
	if len(g.rec.q) != 0 || g.progress.Stats[recStreakKey] != before {
		t.Fatalf("STEALTH keeps no records: q=%d best %d->%d", len(g.rec.q), before, g.progress.Stats[recStreakKey])
	}
}

// The streak record of the party: not the career one, but this party's (already above 0) -> "in this party".
func TestRecordStreakOfTheParty(t *testing.T) {
	g := recGame(t)
	g.progress.Stats[recStreakKey] = 20
	g.progress.Stats[recStreakLvKey(recHouse())] = 6
	g.run.streakN[0] = 7
	g.recStreakKill(0)
	if len(g.rec.q) != 1 || !strings.Contains(g.rec.q[0].sub, "esta fiesta") {
		t.Fatalf("7 beats the 6 of this party: %+v", g.rec.q)
	}
	if g.progress.Stats[recStreakKey] != 20 {
		t.Fatalf("the career record must not go down: %d", g.progress.Stats[recStreakKey])
	}
}

// A2 + A4: the score of a party: the first is silent, a better one pops up, Murrey only the first time.
func TestRecordScoreAndMurrey(t *testing.T) {
	g := recGame(t)
	icon := recHouse()
	win := func(p int) { g.points = p; g.recWin() }
	win(1000)
	if g.progress.Stats[recScoreKey(icon, false)] != 1000 || len(g.rec.q) != 0 {
		t.Fatalf("the first score is saved silently: best %d q %d", g.progress.Stats[recScoreKey(icon, false)], len(g.rec.q))
	}
	win(900) // lower: nothing
	win(1000)
	if len(g.rec.q) != 0 || g.progress.Stats[recScoreKey(icon, false)] != 1000 {
		t.Fatalf("a lower / equal score popped up: %+v", g.rec.q)
	}
	win(1500)
	if len(g.rec.q) != 1 || g.rec.q[0].murrey == "" || !strings.Contains(g.rec.q[0].sub, "1500") || !strings.Contains(g.rec.q[0].sub, "1000") {
		t.Fatalf("the first beaten score: pop-up with Murrey's line expected: %+v", g.rec.q)
	}
	win(2000)
	if len(g.rec.q) != 2 || g.rec.q[1].murrey != "" {
		t.Fatalf("the second beaten score has no Murrey: %+v", g.rec.q)
	}
	if g.progress.Stats[recScoreKey(icon, false)] != 2000 || g.progress.Stats[recFirstKey(icon)] != 1 {
		t.Fatalf("saved: best %d first %d", g.progress.Stats[recScoreKey(icon, false)], g.progress.Stats[recFirstKey(icon)])
	}
	// the parties do not mix
	other := levelDefs[campaignIdx("stadium")].Icon
	if g.progress.Stats[recScoreKey(other, false)] != 0 {
		t.Fatal("another party got the score")
	}
}

// Old saves: a save with none of the keys loads and reads 0; the 2-player score is kept apart.
func TestRecordOldSaveAndModes(t *testing.T) {
	var p Progress
	if err := json.Unmarshal([]byte(`{"unlocked":5,"stats":{"played":12,"kills":40},"wallet":3}`), &p); err != nil {
		t.Fatal(err)
	}
	g := recGame(t)
	g.progress = p
	idx := campaignIdx("house")
	if s, st := g.levelRecords(idx); s != 0 || st != 0 {
		t.Fatalf("old save: %d / %d, want 0 / 0", s, st)
	}
	g.progress.Stats = nil // (a save with no stats at all)
	g.points = 700
	g.recWin() // must not panic on a nil map
	if g.progress.Stats[recScoreKey(recHouse(), false)] != 700 {
		t.Fatal("the score of an old save was not saved")
	}
	g.progress.Stats[recScoreKey(recHouse(), true)] = 1234
	prev := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = prev })
	twoPlayerMode = true
	if s, _ := g.levelRecords(idx); s != 1234 {
		t.Fatalf("with two players the card shows the 2P score: %d", s)
	}
	twoPlayerMode = false
	if s, _ := g.levelRecords(idx); s != 700 {
		t.Fatalf("with one player the 1P score: %d", s)
	}
	if recIconOfIdx(-1) != "" || recIconOfIdx(hellLevelIndex) != "" {
		t.Fatal("hell / nothing keep no records")
	}
}

// A2: the card of the selector shows both values for every party, in ES and EN, 1P and 2P, with the worst numbers; nothing is cut,
// nothing crosses the box or touches the text above.
func TestRecordSelectorCard(t *testing.T) {
	g := recGame(t)
	snapshotLang(t)
	snapshotGlobals(t)
	debugSnap = nil // a DEBUG session an earlier test left open lists the island row (jpListed), which has no record line
	prev, prevSel, prevMode := twoPlayerMode, g.menuSel, g.mode
	t.Cleanup(func() { twoPlayerMode, g.menuSel, g.mode = prev, prevSel, prevMode })
	g.mode = ModeLevelSelect
	g.progress.Unlocked = 99
	shown := campaignShown()
	for _, i := range campaignSlots() {
		g.progress.Stats[recScoreKey(levelDefs[i].Icon, false)] = 999999
		g.progress.Stats[recScoreKey(levelDefs[i].Icon, true)] = 999999
		g.progress.Stats[recStreakLvKey(levelDefs[i].Icon)] = 99
	}
	_, fh := textMeasure(g, "Ág")
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, two := range []bool{false, true} {
			twoPlayerMode = two
			for sel := 0; sel < shown+3; sel++ {
				g.menuSel = sel
				idx := g.recCardIdx(sel, shown)
				L, _, ok := g.levelCardFor(sel, shown)
				if idx < 0 {
					continue
				}
				if !ok {
					t.Fatalf("[%s] row %d has records but no card", lang, sel)
				}
				divY, _, divW, textY, xL, xR := recCardGeom()
				a, b := g.recCardTexts(idx)
				if !strings.Contains(a, "999999") || !strings.Contains(b, "99") {
					t.Errorf("[%s 2p=%v] row %d: %q / %q lack the numbers", lang, two, sel, a, b)
				}
				wa, wb := g.textW(a, 1), g.textW(b, 1)
				if wa+wb+12 > divW {
					t.Errorf("[%s] row %d: the line is %.0f px wide, the card has %.0f", lang, sel, wa+wb+12, divW)
				}
				if textY+fh > levelCardY+levelCardH-levelCardPad+2 || xL < levelCardX+levelCardPad || xR > levelCardX+levelCardW-levelCardPad {
					t.Errorf("[%s] row %d: the line leaves the box", lang, sel)
				}
				if L.cut {
					t.Errorf("[%s 2p=%v] row %d: the card cut a text to make room", lang, two, sel)
				}
				end := 0.0
				for _, l := range L.lines {
					if e := l.y + fh*l.scale; e > end {
						end = e
					}
				}
				if divY-end < 6 {
					t.Errorf("[%s 2p=%v] row %d: only %.0f px between the card text and the records line", lang, two, sel, divY-end)
				}
				if L.medalY >= 0 && L.medalY+2*medalIconH > divY-6 {
					t.Errorf("[%s] row %d: the medal touches the records divider", lang, sel)
				}
			}
		}
	}
	// drawn: the real draw puts both labels on screen
	gameLang, editorLang, uiLang = "es", "es", "es"
	twoPlayerMode = false
	g.menuSel = 0
	g.progress.Stats[recScoreKey(levelDefs[campaignAtSlot(0)].Icon, false)] = 12345
	textRec = &textRecorder{}
	img := ebiten.NewImage(screenW, screenH)
	g.drawLevelCard(img, shown)
	rec := textRec
	textRec = nil
	img.Deallocate()
	got := ""
	for _, tx := range rec.texts {
		got += tx.s + "|"
	}
	if !strings.Contains(got, "Mejor puntuación: 12345") || !strings.Contains(got, "Mejor racha: ") {
		t.Errorf("the card did not draw the records: %s", got)
	}
}

// A3: the jingle exists, is not the trophies' one, and builds without a sound system.
func TestRecordJingleIsOwn(t *testing.T) {
	g := recGame(t)
	g.recSfx()
	if g.snd == nil || g.snd.sfx == nil {
		t.Skip("no sound system in this test")
	}
	b, w := g.snd.sfx["record"], g.snd.sfx["win"]
	if len(b) == 0 {
		t.Fatal("no record jingle")
	}
	if len(w) > 0 && len(b) == len(w) {
		eq := true
		for i := range b {
			if b[i] != w[i] {
				eq = false
				break
			}
		}
		if eq {
			t.Fatal("the record jingle is the trophy one")
		}
	}
	if secs := float64(len(b)) / (sampleRate * 4); secs > 1.5 {
		t.Errorf("the jingle is %.2f s: it must be short", secs)
	}
}

// Texts: every line exists in English (not the same as Spanish), is <= 46 chars and fits the pill in both languages.
func TestRecordTextsESEN(t *testing.T) {
	g := recGame(t)
	snapshotLang(t)
	var all [][2]string
	all = append(all, recMurreyLines...)
	all = append(all, statsCardMurrey...)
	for _, tier := range victimTails {
		all = append(all, tier...)
	}
	for _, l := range all {
		en := langDataEN[l[0]]
		if en == "" || en == l[0] || en != l[1] {
			t.Errorf("no English for %q (got %q, want %q)", l[0], en, l[1])
		}
	}
	for _, l := range recMurreyLines {
		for _, s := range []string{l[0], l[1]} {
			if n := len([]rune(s)); n > 46 {
				t.Errorf("Murrey line %q has %d chars (max 46)", s, n)
			}
		}
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, l := range recMurreyLines {
			tt := recToast{head: tr(recHeadScore), sub: fmt.Sprintf(tr("%d puntos · antes: %d"), 999999, 888888), murrey: tr(l[0]), life: recToastLife}
			x, y, w, h := g.recToastRect(recToast{head: tt.head, sub: tt.sub, murrey: tt.murrey, t: 1, life: recToastLife})
			if x < 16 || x+w > screenW-16 || y < 16 || h != recToastH3 {
				t.Errorf("[%s] the pill leaves the margins: %.0f %.0f %.0f %.0f", lang, x, y, w, h)
			}
			maxW := w - recToastPadL - recToastPadR
			if g.textW(tr("Murrey")+": "+tt.murrey, 1) > maxW+0.5 {
				t.Errorf("[%s] %q does not fit the pill", lang, tt.murrey)
			}
			if g.textW(tt.sub, 1) > maxW+0.5 || g.textW(tt.head, 1) > maxW+0.5 {
				t.Errorf("[%s] the heading / numbers do not fit the pill", lang)
			}
		}
	}
	gameLang, editorLang, uiLang = "en", "en", "en"
	if got := tr(recHeadStreak); got != "STREAK RECORD!" {
		t.Errorf("EN heading: %q", got)
	}
	if got := fmt.Sprintf(tr("%d bajas seguidas · antes: %d"), 9, 7); got != "9 kills in a row · before: 7" {
		t.Errorf("EN numbers: %q", got)
	}
}

// The pill: slides in from the top to y=16, leaves after its life, and sits under a trophy pill when there is one.
func TestRecordToastTimingAndPlace(t *testing.T) {
	oldCornerHUD(t)
	g := recGame(t)
	g.recPush(recToast{head: "A", sub: "B"})
	t0 := g.rec.q[0]
	if _, y, _, h := g.recToastRect(t0); y > -h+1 {
		t.Fatalf("it must start above the screen: y=%.0f", y)
	}
	for i := 0; i < int(1*60); i++ {
		g.recordsTick(1.0 / 60)
	}
	if _, y, _, _ := g.recToastRect(g.rec.q[0]); y != recToastTop {
		t.Fatalf("resting place %.0f, want %.0f", y, recToastTop)
	}
	g.toasts = []trophyToast{{name: "x", reward: "y"}}
	g.mode = ModePlay
	if _, y, _, _ := g.recToastRect(g.rec.q[0]); y < recToastTop+64 {
		t.Fatalf("under a trophy pill, y=%.0f", y)
	}
	g.toasts = nil
	for i := 0; i < int((recToastLife+0.5)*60); i++ {
		g.recordsTick(1.0 / 60)
	}
	if len(g.rec.q) != 0 {
		t.Fatal("the pop-up never left")
	}
	// drawn through drawToast with the text recorder
	g.recPush(recToast{head: tr(recHeadScore), sub: "10 puntos · antes: 5", murrey: recMurreyLine(), life: recToastLife})
	for i := 0; i < 60; i++ {
		g.recordsTick(1.0 / 60)
	}
	textRec = &textRecorder{}
	img := ebiten.NewImage(screenW, screenH)
	g.drawToast(img)
	rec := textRec
	textRec = nil
	img.Deallocate()
	got := ""
	for _, tx := range rec.texts {
		got += tx.s + "|"
	}
	if !strings.Contains(got, "NUEVO MEJOR MARCADOR") || !strings.Contains(got, "Murrey") {
		t.Errorf("not drawn: %s", got)
	}
	g.rec.q = nil
}

// A5: the three most killed victims, ordered, with Murrey's tail by number; they fit the page of CARRERA in both languages.
func TestRecordVictims(t *testing.T) {
	g := recGame(t)
	snapshotLang(t)
	if len(g.topVictims(3)) != 0 {
		t.Fatal("no kills, no victims")
	}
	var slugs []string
	for _, c := range charCards() {
		if len(slugs) < 5 {
			slugs = append(slugs, c.slug)
		}
	}
	g.progress.CharKills = map[string]int{slugs[0]: 12, slugs[1]: 47, slugs[2]: 1, slugs[3]: 30, slugs[4]: 0, "nadie_raro": 99}
	vs := g.topVictims(3)
	if len(vs) != 3 || vs[0].slug != slugs[1] || vs[1].slug != slugs[3] || vs[2].slug != slugs[0] {
		t.Fatalf("order: %+v", vs)
	}
	gameLang, editorLang, uiLang = "es", "es", "es"
	if l := victimLine(vs[0]); !strings.Contains(l, ": 47 veces. ") {
		t.Errorf("line: %q", l)
	}
	if l := victimLine(victimRow{"x", "Pepe", 1}); !strings.Contains(l, "Pepe: 1 vez. ") {
		t.Errorf("singular: %q", l)
	}
	if victimTier(4) != 0 || victimTier(5) != 1 || victimTier(15) != 2 || victimTier(30) != 3 || victimTier(60) != 4 {
		t.Error("tiers")
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		head, rows := g.victimsRects()
		if len(rows) != 3 {
			t.Fatalf("rows %d", len(rows))
		}
		all := append([][4]float64{head}, rows...)
		for i, r := range all {
			if r[0] < 16 || r[0]+r[2] > victimsX1+0.5 || r[1]+r[3] > screenH-16 {
				t.Errorf("[%s] block %d leaves its column / the margins: %v", lang, i, r)
			}
			if i > 0 && r[1]-(all[i-1][1]+all[i-1][3]) < 2 {
				t.Errorf("[%s] block %d touches the previous one", lang, i)
			}
		}
		// inside the panel (ends at 495) and clear of the last stripe of the longest column of CARRERA
		if last := all[len(all)-1]; last[1]+last[3] > 495-12 {
			t.Errorf("[%s] the block leaves the panel: %v", lang, last)
		}
		if head[1]-(careerY0+8*careerPitch+careerPitch-7) < 8 {
			t.Errorf("[%s] the heading is too near the last row of the page", lang)
		}
	}
	// no line of any character, with any tail and a four-figure count, has to be cut
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, c := range charCards() {
			for _, tier := range victimTails {
				for _, tail := range tier {
					full := fmt.Sprintf(tr("%s: %d veces. %s"), tr(c.nameES), 9999, tr(tail[0]))
					if w := g.textW(full, 1); w > victimsX1-victimsX0 {
						t.Errorf("[%s] cut line (%.0f px): %s", lang, w, full)
					}
				}
			}
		}
	}
	// the page draws it
	gameLang, editorLang, uiLang = "es", "es", "es"
	textRec = &textRecorder{}
	img := ebiten.NewImage(screenW, screenH)
	g.drawCareer(img)
	rec := textRec
	textRec = nil
	img.Deallocate()
	got := ""
	for _, tx := range rec.texts {
		got += tx.s + "|"
	}
	if !strings.Contains(got, "Víctimas más matadas") || !strings.Contains(got, ": 47 veces.") {
		t.Errorf("CARRERA does not show the victims: %s", got)
	}
}

// A6: the card of totals at the end of hell: rows from the real counters, texts inside the screen in both languages.
func TestRecordHellStatsCard(t *testing.T) {
	g := recGame(t)
	snapshotLang(t)
	g.progress.Stats["kills"] = 1234
	g.progress.Stats[careerSecsKey] = 3*3600 + 25*60
	g.progress.Stats["wins"] = 33
	rows := g.statsCardRows()
	if rows[0][1] != "1234" || rows[1][1] != "3 h 25 min" || !strings.Contains(rows[2][1], " / ") || rows[3][1] != "33" {
		t.Fatalf("rows: %v", rows)
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		textRec = &textRecorder{}
		img := ebiten.NewImage(screenW, screenH)
		g.drawHellStats(img, 5)
		rec := textRec
		textRec = nil
		img.Deallocate()
		if len(rec.texts) < 8 {
			t.Fatalf("[%s] only %d texts", lang, len(rec.texts))
		}
		for _, tx := range rec.texts {
			if tx.x < 16 || tx.x+tx.w > screenW-16 || tx.y < 16 || tx.y+tx.h > screenH-16 {
				t.Errorf("[%s] %q leaves the margins: %.0f,%.0f %.0fx%.0f", lang, tx.s, tx.x, tx.y, tx.w, tx.h)
			}
		}
	}
	// the stage: hellEndLeave goes through the card before the menu; the card ends with ENTER or by itself
	e := &hellEnd{stage: hesCode}
	g.hellEndLeave(e)
	if e.stage != hesStats || e.done {
		t.Fatalf("after the code comes the card: stage %d done %v", e.stage, e.done)
	}
	if statsMurreyLine(10) == statsMurreyLine(2000) {
		t.Error("Murrey's line does not depend on the kills")
	}
}

// A7: the 100 % pop-up lasts toastLife + 4 s in the party queue too.
func TestRecordDone100Life(t *testing.T) {
	g := recGame(t)
	g.toasts = []trophyToast{{done100: true}, {name: "next", reward: "r"}}
	g.mode = ModePlay
	t.Cleanup(func() { g.toasts = nil })
	for i := 0; i < int((toastLife+3)*60); i++ {
		g.updateToasts(1.0 / 60)
	}
	if len(g.toasts) != 2 || !g.toasts[0].done100 {
		t.Fatalf("the 100 %% pop-up left after %.0f s", toastLife+3)
	}
	for i := 0; i < int(2*60); i++ {
		g.updateToasts(1.0 / 60)
	}
	if len(g.toasts) != 1 {
		t.Fatalf("the 100 %% pop-up must leave after %.0f s", done100Life)
	}
	if toastLifeOf(trophyToast{}) != toastLife {
		t.Error("other pop-ups keep their life")
	}
}
