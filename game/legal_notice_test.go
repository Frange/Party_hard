package game

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// the free-game notice (v1.9.1): registered in EN and with no phrase asking for money.
func TestLegalNoticeTexts(t *testing.T) {
	for _, s := range []string{creditsFree, kofiNote} {
		if langDataEN[s] == "" {
			t.Errorf("%q is not registered in EN", s)
		}
		for _, bad := range []string{"apoya", "dona", "invítame", "tip ", "support", "donat", "coffee"} {
			if strings.Contains(strings.ToLower(s+" "+langDataEN[s]), bad) {
				t.Errorf("%q asks for money (%q)", s, bad)
			}
		}
	}
}

// the notice fits: the credits of the menu end above the thanks line, and the Ko-fi note sits inside the dialog,
// 16 px from its sides and clear of the buttons.
func TestLegalNoticeLayout(t *testing.T) {
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		g := auditGame(t)
		auditReset(g)
		gameLang, editorLang, uiLang = lang, lang, lang
		if n := g.wrapCount(creditsLegal, 580) + g.wrapCount(creditsFree, 580); 362+14*n+8+4 > 458 {
			t.Errorf("%s: credits notice too long (%d lines)", lang, n)
		}
		g.mode = ModeMenu
		g.kofiAskOpen()
		img := ebiten.NewImage(screenW, screenH)
		textRec = &textRecorder{}
		g.drawKofiAsk(img)
		x, y, w, _ := kofiDlgRect()
		_, by, _, _ := kofiBtnRect(0)
		found := false
		for _, r := range textRec.texts {
			if r.s == tr(kofiNote) {
				found = true
				if r.x < x+16 || r.x+r.w > x+w-16 || r.y+r.h > by-6 || r.y < y {
					t.Errorf("%s: kofi note %+v out of the dialog", lang, r)
				}
			}
		}
		textRec = nil
		g.kofi.ask = false
		if !found {
			t.Errorf("%s: kofi note not drawn", lang)
		}
	}
}

// the end credits: the free-game notice rolls fully into the screen (16 px above the strip that hides the bottom)
// at least 3 s before the stage ends, in both endings and both languages.
func TestLegalNoticeEndCredits(t *testing.T) {
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		for _, secret := range []bool{false, true} {
			g := auditGame(t)
			auditReset(g)
			gameLang, editorLang, uiLang = lang, lang, lang
			end := endLenFor(endCredits, secret)
			first := -1.0
			for tt := 0.0; tt <= end; tt += 0.25 {
				e := &endState{stage: endCredits, t: tt, trueEnd: secret}
				img := ebiten.NewImage(screenW, screenH)
				textRec = &textRecorder{}
				g.drawEndCredits(img, e)
				bottom, n := 0.0, 0
				for _, r := range textRec.texts {
					if strings.HasPrefix(tr(creditsFree), r.s) || strings.Contains(tr(creditsFree), r.s) && len(r.s) > 12 {
						n++
						if r.y+r.h > bottom {
							bottom = r.y + r.h
						}
					}
				}
				textRec = nil
				if n > 0 && bottom <= 484 && first < 0 {
					first = tt
				}
			}
			if first < 0 || end-first < 3 {
				t.Errorf("%s secret=%v: the notice is fully visible only from %.2f s (stage ends at %.1f s)", lang, secret, first, end)
			}
		}
	}
}
