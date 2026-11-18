package main

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
)

// the local lines: enough of them, short, all different, and none of them a Spanish text of the game (marking it raw
// would stop that text from being translated elsewhere).
func TestLocalLangLines(t *testing.T) {
	seen := map[string]bool{}
	for _, l := range []string{"fr", "it", "de", "es", "en"} {
		if n := len(localChatter[l]); n < 20 {
			t.Errorf("%s: only %d chatter lines (want >= 20)", l, n)
		}
		if n := len(localShouts[l]); n < 5 {
			t.Errorf("%s: only %d shouts", l, n)
		}
		for _, s := range append(append([]string{}, localChatter[l]...), localShouts[l]...) {
			if utf8.RuneCountInString(s) > 48 {
				t.Errorf("%s: %q is longer than 48 characters", l, s)
			}
			if seen[s] {
				t.Errorf("%s: %q twice", l, s)
			}
			seen[s] = true
			if _, ok := langDataEN[s]; ok {
				t.Errorf("%s: %q is also a text of the game in lang_data.go", l, s)
			}
			if isEmote(s) {
				t.Errorf("%s: %q is not a sentence", l, s)
			}
		}
	}
	// the icons are the parties they are meant for
	want := map[string]string{"eiffel": parisTitle, "italy": "ITALIA", oktoIcon: oktoberTitle, "ranch": barcelonaTitle,
		"bull": "PLAZA DE TOROS", "alcala": alcalaTitle, "guadalajara": guadalajaraTitle, "beach": "", "casino": vegasTitle}
	for icon := range localLangByIcon {
		i := campaignIdx(icon)
		if i < 0 {
			t.Errorf("no party with icon %q", icon)
			continue
		}
		if w, ok := want[icon]; !ok {
			t.Errorf("icon %q has a language but no expected party in this test", icon)
		} else if w != "" && campaignLevels[i].title != w {
			t.Errorf("icon %q is %q, want %q", icon, campaignLevels[i].title, w)
		}
	}
}

// localGame: the shared game standing in a party with the given icon (only Def is read by the chatter).
func localGame(t *testing.T, icon, lang string) *Game {
	g := auditGame(t)
	snapshotLang(t)
	pinDice(t, 7)
	lvl, tm := g.lvl, g.time
	t.Cleanup(func() { g.lvl, g.time = lvl, tm; localOf, localOfLvl = map[*Guest]bool{}, nil })
	gameLang, editorLang, uiLang = lang, lang, lang
	g.lvl = &Level{Def: &LevelDef{Icon: icon}}
	return g
}

// in every party with locals and a game in another language, about 60 % of the anonymous guests are locals and
// always chat in the language of the place (famous guests too, not the ones with a quirk); the rest chat in the language of the game. With the game in the language
// of the place (Spanish places in Spanish, Miami/Las Vegas in English) or in a party without locals nothing changes.
func TestLocalLangChatter(t *testing.T) {
	for _, lang := range []string{"es", "en"} {
		for icon, loc := range map[string]string{"eiffel": "fr", "italy": "it", oktoIcon: "de", "ranch": "es", "bull": "es",
			"alcala": "es", "guadalajara": "es", "beach": "en", "casino": "en", "house": "", "station": ""} {
			g := localGame(t, icon, lang)
			active := loc != "" && loc != lang
			locals, localLines := 0, 0
			const n = 300
			for i := 0; i < n; i++ {
				gu := &Guest{}
				for k := 0; k < 3; k++ {
					g.time += 20
					s := g.chatterLine(gu)
					isLoc := localRaw[s]
					if isLoc {
						localLines++
						found := false
						for _, l := range localChatter[loc] {
							found = found || l == s
						}
						if !found {
							t.Fatalf("[%s] %s: %q is not a line of %q", lang, icon, s, loc)
						}
					}
					if g.isLocal(gu) != isLoc {
						t.Fatalf("[%s] %s: local=%v but said %q", lang, icon, g.isLocal(gu), s)
					}
				}
				if g.isLocal(gu) {
					locals++
				}
				quirky := &Guest{quirk: "mj"} // a guest with an act of his own keeps his lines
				if s := g.chatterLine(quirky); localRaw[s] {
					t.Errorf("[%s] %s: a guest with a quirk said the local line %q", lang, icon, s)
				}
			}
			if !active {
				if locals > 0 || localLines > 0 {
					t.Errorf("[%s] %s: %d locals, %d local lines (want none)", lang, icon, locals, localLines)
				}
				continue
			}
			if f := float64(locals) / n; f < 0.45 || f > 0.75 {
				t.Errorf("[%s] %s: %.0f %% locals (want about 60 %%)", lang, icon, f*100)
			}
			if gu := (&Guest{}); g.isLocal(gu) {
				if g.localShout(gu, rxBody) == "" || g.localShout(gu, rxConga) != "" {
					t.Errorf("[%s] %s: the shouts of a local are wrong", lang, icon)
				}
			}
		}
	}
}

// the bubble of a local keeps its language: it is not translated when it is asked for, nor when it is drawn; the
// normal lines of the same party are still translated.
func TestLocalLangBubbleNotTranslated(t *testing.T) {
	g := localGame(t, "ranch", "en")
	es := localChatter["es"][0]
	fr := localChatter["fr"][0]
	normal := "¡Esta casa tiene hasta alfombra de pelo!" // a venue line with its English in lang_data
	if tr(normal) == normal {
		t.Fatalf("the control line %q has no English", normal)
	}
	bubbleReqs = bubbleReqs[:0]
	t.Cleanup(func() { bubbleReqs = bubbleReqs[:0] })
	for i, s := range []string{es, fr, normal} {
		g.bubble(9000+i, bubGuest, Vec{100, 100}, s, false, 0)
	}
	got := map[string]bubReq{}
	for _, r := range bubbleReqs {
		got[r.text()] = r
	}
	for _, s := range []string{es, fr} {
		r, ok := got[s]
		if !ok || !r.raw {
			t.Errorf("the local line %q was changed or not marked raw: %+v", s, bubbleReqs)
		}
	}
	if r, ok := got[tr(normal)]; !ok || r.raw {
		t.Errorf("the normal line was not translated: %+v", bubbleReqs)
	}
	// drawn: the recorded text is the Spanish one
	textRec = &textRecorder{}
	img := ebiten.NewImage(screenW, screenH)
	for _, r := range bubbleReqs {
		g.drawBubbleBox(img, r)
	}
	img.Deallocate()
	rec := textRec
	textRec = nil
	all := ""
	for _, r := range rec.texts {
		all += r.s + " "
	}
	for _, s := range []string{es, fr, tr(normal)} {
		for _, w := range strings.Fields(s) {
			if !strings.Contains(all, w) {
				t.Errorf("the drawn bubbles miss %q of %q: %q", w, s, all)
			}
		}
	}
}

// a real party: PARÍS in Spanish and BARCELONA in English have locals speaking French and Spanish.
func TestLocalLangRealParties(t *testing.T) {
	for _, c := range []struct{ icon, lang, loc string }{{"eiffel", "es", "fr"}, {"ranch", "en", "es"}, {oktoIcon, "en", "de"}} {
		g := auditGame(t)
		snapshotLang(t)
		pinDice(t, 3)
		gameLang, editorLang, uiLang = c.lang, c.lang, c.lang
		auditReset(g)
		t.Cleanup(func() { auditReset(g); g.mode = ModeMenu })
		g.loadLevel(campaignIdx(c.icon))
		if g.localLang() != c.loc {
			t.Fatalf("%s [%s]: local language %q, want %q", c.icon, c.lang, g.localLang(), c.loc)
		}
		locals := 0
		for _, gu := range g.guests {
			if g.isLocal(gu) {
				locals++
				if s := g.chatterLine(gu); !localRaw[s] {
					t.Errorf("%s: a local said %q", c.icon, s)
				}
			}
		}
		if locals == 0 {
			t.Errorf("%s [%s]: no locals among %d guests", c.icon, c.lang, len(g.guests))
		}
		anon := 0
		for _, gu := range g.guests {
			if gu.name == "" {
				anon++
			}
		}
		t.Logf("%s [%s]: %d locals of %d guests (%d anonymous)", c.icon, c.lang, locals, len(g.guests), anon)
	}
}
