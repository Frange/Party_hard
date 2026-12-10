package game

import (
	"fmt"
	"math"
	"os"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// MURREY TE PASA LA PANTALLA (v1.9.207). The campaign is a line and every row is a door: whoever got stuck in row 5 never saw the
// rest. So the old joke of the taunts ("¿Quieres que te lo pase yo?") is now real:
//   - Every skipEvery defeats in the SAME party of the campaign, while it is the newest open one and not won, Murrey offers to pass
//     it when the defeat is retried: full screen, a question with SÍ / NO (NO by default). That time the offer takes the place of his
//     full-screen laugh of every 3 deaths (taunt_murrey.go).
//   - SÍ opens the next row of the list and goes back to the selector. The party passed that way is NOT won: no medal, no trophy, no
//     points, no record, no won_N (so it does not count for "Veterano" / "Imbatible", the stealth mode or the ambient blood, and
//     g.bonusWon / g.huntedWon stay false). The only thing that changes in the save is Progress.Unlocked (+1).
//   - NO retries as always; he offers again after skipEvery more defeats.
//   - Never against a boss (rows 3, 12, 19 and 29), in hell or the island, in a RETO, in the random mode, in stealth or from the
//     editor. With two players a defeat is the defeat of the party (both down): lose() counts it.
// The count is one key per party in Progress.Stats ("skipd_N", N = the index of the party in campaignLevels): a save of before has
// none, which reads as 0.
// ---------------------------------------------------------------------------

const (
	skipEvery   = 10         // defeats in the same party between two offers
	skipStatFmt = "skipd_%d" // Progress.Stats: defeats in campaign party N while it was the frontier and not won
	skipGuard   = 0.35       // seconds before ENTER answers (the key that retried is still down)

	skipBtnW, skipBtnH = 150.0, 44.0
	skipBtnGap         = 32.0
	skipBtnTop         = 44.0 // from the bottom of the bubble to the buttons
	skipNoteTop        = 20.0 // from the bottom of the buttons to the note
)

// skipOffer lives in Game.skip (memory only).
type skipOffer struct {
	pending bool    // an offer is owed: the next retry of this party shows it
	idx     int     // the party it is owed for / shown for
	active  bool    // the question is on screen
	sel     int     // 0 SÍ, 1 NO
	t       float64 // seconds on screen
	n       int     // the defeats, for the phrase
	line    int     // which phrase
	shown   int     // offers shown in this session (the phrases take turns)
	then    func()  // NO: the retry
}

// the phrases of the offer and of the goodbye after a SÍ: pairs ES / EN with the switches of the taunts ({a|b}: one / two players,
// {n}: the defeats in this party). The first one is the joke of the taunts, word for word.
var (
	skipLines = [][2]string{
		{"{n} muertes en esta fiesta. ¿{Quieres|Queréis} que {te|os} lo pase yo?", "{n} deaths at this party. Do you want me to beat it for you?"},
		{"Me duele hasta a mí, y no tengo cuerpo. ¿{Te|Os} la paso yo?", "It hurts even me, and I have no body. Shall I beat it for you?"},
		{"{n} veces ya. {Di|Decid} que sí y aquí no ha pasado nada.", "{n} times now. Say yes and this never happened."},
		{"Yo la paso sin manos. Literalmente. ¿{Te|Os} la paso?", "I can beat it with no hands. Literally. Shall I?"},
	}
	skipDoneLines = [][2]string{
		{"Hecho. No se lo cuento a nadie. Bueno, a casi nadie.", "Done. I won't tell anyone. Well, almost anyone."},
		{"Ya está. La medalla {te|os} la {ganas|ganáis} otro día.", "There. The medal you can earn another day."},
	}
)

const (
	skipNote1 = "SÍ: se abre la fiesta siguiente y vuelves a la lista."
	skipNote2 = "Esta queda sin ganar: sin medalla, sin puntos y sin trofeos."
)

func init() {
	for es, en := range map[string]string{
		skipNote1: "YES: the next party opens and you go back to the list.",
		skipNote2: "This one stays unbeaten: no medal, no points and no trophies.",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

func skipText(p [2]string, two bool, n int) string {
	if uiLang == "en" {
		return tauntResolve(p[1], two, n)
	}
	return tauntResolve(p[0], two, n)
}

// skipEligible: can Murrey pass party idx, as it is being played now? A party of the campaign in the normal game (not a RETO, not the
// daily challenge, not stealth, not the editor; the random mode, the island and hell are not parties of the campaign), with no boss,
// not won, and the newest open row of the list with another row after it to open.
func (g *Game) skipEligible(idx int) bool {
	if idx < 0 || idx >= campaignN || g.levelIdx != idx {
		return false
	}
	if g.fromEditor || g.stealth || g.challenge || g.rt != nil || g.dc != nil {
		return false
	}
	if bossDefForLevel(idx) != nil || g.bossRun.on {
		return false
	}
	s := campaignSlotOf(idx)
	return s >= 0 && s == g.progress.Unlocked-1 && g.progress.Unlocked < campaignShown() && !g.levelWon(idx)
}

// skipDeaths: the defeats counted in party idx.
func (g *Game) skipDeaths(idx int) int { return g.progress.Stats[fmt.Sprintf(skipStatFmt, idx)] }

// skipLost: called by lose(): the party is lost (with two players, both are down). Counts it and, every skipEvery, owes the offer.
func (g *Game) skipLost() {
	if !g.skipEligible(g.levelIdx) {
		return
	}
	g.stat(fmt.Sprintf(skipStatFmt, g.levelIdx), 1) // (saved by the bankPoints of lose())
	if g.skipDeaths(g.levelIdx)%skipEvery == 0 {
		g.skip.pending, g.skip.idx = true, g.levelIdx
	}
}

// skipOfferRetry: the defeat is retried. If the offer is owed it opens (true: it holds the game; then runs on NO) and the full-screen
// laugh of this defeat, if one was owed too, is dropped: the offer comes instead.
func (g *Game) skipOfferRetry(then func()) bool {
	s := &g.skip
	if !s.pending {
		return false
	}
	s.pending = false
	if s.idx != g.levelIdx || !g.skipEligible(s.idx) {
		return false
	}
	g.taunt.pending = false
	s.active, s.sel, s.t, s.then = true, 1, 0, then
	s.n, s.line = g.skipDeaths(s.idx), s.shown%len(skipLines)
	s.shown++
	return true
}

// skipBtnRects: the two buttons (0 SÍ, 1 NO), under the bubble and centred on it.
func (g *Game) skipBtnRect(i int) (x, y, w, h float64) {
	_, _, _, bx, by, bw, bh := g.skipLayout()
	x0 := bx + math.Round((bw-2*skipBtnW-skipBtnGap)/2)
	return x0 + float64(i)*(skipBtnW+skipBtnGap), by + bh + skipBtnTop, skipBtnW, skipBtnH
}

// skipLayout: Murrey (scale and corner) and the paper of his bubble, the same as his full-screen laugh (tauntLayout).
func (g *Game) skipLayout() (sc, mx, my, bx, by, bw, bh float64) {
	w, h := 40.0, 72.0 // (without art: the size of his sprite, so the buttons still have a place)
	if fr, ok := g.tauntSprite(false); ok {
		b := fr.img.Bounds()
		w, h = float64(b.Dx()), float64(b.Dy())
	}
	_, _, _, _, _, _, _, tw := tauntLayout(w, h, 1)
	lines := g.tauntWrap(g.skipQuestion(), tw)
	sc, mx, my, bx, by, bw, bh, _ = tauntLayout(w, h, len(lines))
	return
}

func (g *Game) skipQuestion() string {
	return skipText(skipLines[g.skip.line%len(skipLines)], g.is2P(), g.skip.n)
}

// updateSkipOffer: runs the question (true while it holds the game).
func (g *Game) updateSkipOffer() bool {
	g.skipDemo()
	s := &g.skip
	if !s.active {
		return false
	}
	s.t += 1.0 / 60
	click := g.mouseMenu(func(mx, my float64) int {
		for i := 0; i < 2; i++ {
			if x, y, w, h := g.skipBtnRect(i); mx >= x && mx < x+w && my >= y && my < y+h {
				return i
			}
		}
		return -1
	}, &s.sel)
	if actLeft.just() || actRight.just() || actUp.just() || actDown.just() {
		s.sel = 1 - s.sel
	}
	switch {
	case actBack.just(): // Esc is a NO
		g.skipAnswer(1)
	case click || (actConfirm.just() && s.t >= skipGuard):
		g.skipAnswer(s.sel)
	}
	return true
}

// skipAnswer closes the question: 1 = NO retries the party, 0 = SÍ passes it.
func (g *Game) skipAnswer(sel int) {
	s := &g.skip
	then, idx := s.then, s.idx
	s.active, s.then = false, nil
	if sel != 0 {
		if then != nil {
			then()
		}
		return
	}
	g.skipPass(idx)
}

// skipPass: Murrey passes party idx. The next row opens (and is saved); nothing else of the save is touched: the party is not won.
// He says goodbye full screen and the game goes back to the list, on the row that has just opened.
func (g *Game) skipPass(idx int) {
	if !g.skipEligible(idx) {
		return
	}
	g.progress.Unlocked++
	saveProgress(g.progress)
	row := campaignSlotOf(idx) + 1
	back := func() {
		g.banked = true // nothing of the lost party is banked again (lose() already did)
		g.loadLevel(0)
		g.menuSel = row
		g.mode = ModeLevelSelect
	}
	t := &g.taunt
	t.pending = false
	t.text = skipText(skipDoneLines[(g.skip.shown+len(skipDoneLines)-1)%len(skipDoneLines)], g.is2P(), g.skipDeaths(idx))
	t.active, t.t, t.dur, t.then = true, 0, tauntDuration(t.text), back
}

// ---- drawing ---------------------------------------------------------------------------------------------

func (g *Game) drawSkipOffer(dst *ebiten.Image) {
	s := &g.skip
	if !s.active {
		return
	}
	fillRect(dst, 0, 0, screenW, screenH, rgb(0x0b0612))
	sc, mx, my, bx, by, bw, bh := g.skipLayout()
	if fr, ok := g.tauntSprite(int(s.t/0.18)%2 == 0 && s.t < 1.6); ok {
		w := float64(fr.img.Bounds().Dx())
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(-sc, sc) // he faces the bubble (to the right)
		op.GeoM.Translate(math.Round(mx+w*sc), math.Round(my))
		dst.DrawImage(fr.img, op)
	}
	drawMurrayBubble(dst, bx, by, bw, bh)
	ink := rgb(0x0a0a0c)
	lh := finBubLH / finBubScale * tauntTextScale
	for i, l := range g.tauntWrap(g.skipQuestion(), bw-2*tauntPad) {
		g.drawInkText(dst, l, bx+tauntPad, by+tauntPad-6+float64(i)*lh, ink, tauntTextScale)
	}
	for i, lbl := range []string{"SÍ", "NO"} {
		x, y, w, h := g.skipBtnRect(i)
		base := rgb(0x2aa060)
		if i == 1 {
			base = rgb(0xb02838)
		}
		frame := rgb(0x5a5a68)
		fillRect(dst, x, y, w, h, shade(base, 0.45))
		if i == s.sel {
			frame = rgb(0xffffff)
			fillRect(dst, x, y, w, h, shade(base, 0.75))
		}
		fillRect(dst, x-3, y-3, w+6, 3, frame)
		fillRect(dst, x-3, y+h, w+6, 3, frame)
		fillRect(dst, x-3, y, 3, h, frame)
		fillRect(dst, x+w, y, 3, h, frame)
		g.textInBox(dst, lbl, x, y, w, h, rgb(0xf4f4f4), 2, true)
	}
	_, y, _, h := g.skipBtnRect(0)
	cx := bx + bw/2
	for i, n := range []string{skipNote1, skipNote2} {
		nw, nh := g.bubbleFor(tr(n), 1, 0, 0, true)
		g.textInBox(dst, n, math.Round(cx-nw/2), y+h+skipNoteTop+float64(i)*16, nw, nh, rgb(0xb8b0d0), 1, true)
	}
}

// PH_SKIP_DEMO (debug, for the screenshots): "ask[:N]" opens the offer a moment after the party starts, as after N defeats (10 by
// default); "done" shows his goodbye. With -shot the progress is frozen: nothing is saved.
var (
	skipDemoMode = os.Getenv("PH_SKIP_DEMO")
	skipDemoDone bool
)

func (g *Game) skipDemo() {
	if skipDemoMode == "" || skipDemoDone || g.mode != ModePlay || g.time < 0.4 {
		return
	}
	skipDemoDone = true
	n := skipEvery
	if len(skipDemoMode) > 4 && skipDemoMode[:4] == "ask:" {
		if v, err := strconv.Atoi(skipDemoMode[4:]); err == nil && v > 0 {
			n = v
		}
	}
	s := &g.skip
	s.idx, s.n, s.line = g.levelIdx, n, (n/skipEvery+len(skipLines)-1)%len(skipLines)
	if skipDemoMode == "done" {
		t := &g.taunt
		t.text = skipText(skipDoneLines[0], g.is2P(), n)
		t.active, t.t, t.dur = true, 0, 60
		return
	}
	s.active, s.sel, s.t = true, 1, 0
}
