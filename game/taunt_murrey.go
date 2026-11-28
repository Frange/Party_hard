package game

import (
	"math"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// MURREY SE BURLA (v1.9.1, area B).
//  - Every 3rd death (the total of Progress.Stats["deaths_total"], any player in any party) Murrey laughs at you FULL SCREEN when the
//    defeat is retried: dark background, his skull big (whole pixel scale), a big bubble with a different phrase each time (texts_taunt.go).
//    It lasts what the phrase needs to be read (3.5 to 5 s) and any key skips it after 1.5 s. Nothing is scaled with smoothing: the
//    sprite and the letters use whole numbers, the text is drawn straight on the screen.
//  - The cause of the last death is kept (g.taunt.cause, from the reason die() receives); a cause with its own phrases uses one 60 % of
//    the time. A phrase does not come back until every phrase of its pool has been used.
//  - The pause window shows "Muertes en esta pantalla: N" (pause.go); abandoning a party with Esc makes him laugh in a short bubble.
// ---------------------------------------------------------------------------

const (
	tauntEvery      = 3   // every this many deaths
	tauntMinT       = 3.5 // seconds on screen (min / max)
	tauntMaxT       = 5.0 //
	tauntSkipAfter  = 1.5 // a key skips it only after this
	tauntSpecific   = 0.6 // chance of a phrase of the cause, if there is one
	tauntTextScale  = 3.0 // the big bubble's letters (18 px wide)
	tauntQuitT      = 2.4 // the laugh of the abandon (seconds)
	tauntStatKey    = "deaths_total"
	tauntMaxLines   = 5
	tauntBubbleMarg = 16.0
	tauntPad        = 18.0 // paper around the big bubble's text
)

// tauntState lives in Game.taunt (memory only: the order of the phrases is not saved).
type tauntState struct {
	pending     bool         // a taunt is owed: the next retry shows it
	cause       int          // cause of the last death (cause* of texts_taunt.go)
	reason      string       // the text die() got
	used        map[int]bool // phrases already shown
	last        int          // the last phrase (-1: none)
	levelDeaths map[int]int  // deaths per party of this session
	active      bool
	t, dur      float64
	text        string // the resolved phrase
	idx         int
	then        func()
	quitT       float64 // seconds left of the laugh of the abandon (0: none)
	quitLine    int
	quitCount   int
}

var (
	tauntRand = func() float64 { return rand.Float64() }
	// tauntSkipFn: a key, a click or ENTER (a function so the tests can feed it)
	tauntSkipFn = func() bool {
		if actConfirm.just() || actBack.just() || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			return true
		}
		return len(inpututil.AppendJustPressedKeys(nil)) > 0
	}
)

// tauntCauseOf: the cause of a death from the Spanish reason that die() receives.
func tauntCauseOf(reason string) int {
	r := strings.ToLower(reason)
	has := func(ks ...string) bool {
		for _, k := range ks {
			if strings.Contains(r, k) {
				return true
			}
		}
		return false
	}
	switch {
	case has("policía", "guardias"):
		return causePolice
	case has("zombi"):
		return causeZombie
	case has("manada", "toro", "caballo", "serpiente", "t-rex", "cocodrilo", "león", "guepardo"):
		return causeAnimal
	case has("atropell", "arrollado el tren", "arrolló", "el tren", "coche"):
		return causeRunover
	case has("trampa", "tarta", "piano", "cohete", "grúa", "por los aires"):
		return causeTrap
	case has("asesino", "exterminador", "apuñalado"):
		return causeKiller
	case has("achicharr", "fuego", "llamas"):
		return causeFire
	case has("ahog", "caíd", "has caído", "agua"):
		return causeFall
	}
	return causeOther
}

// tauntDied: called by die() for each player that dies: counts it, remembers the cause and, if the total is a multiple of 3, owes a taunt.
func (g *Game) tauntDied(reason string) {
	if g.p == nil || g.p.dead {
		return
	}
	g.stat(tauntStatKey, 1)
	if g.taunt.levelDeaths == nil {
		g.taunt.levelDeaths = map[int]int{}
	}
	g.taunt.levelDeaths[g.levelIdx]++
	g.taunt.cause, g.taunt.reason = tauntCauseOf(reason), reason
	if g.progress.Stats[tauntStatKey]%tauntEvery == 0 && !g.fromEditor && !g.isHell() && !g.bossOn() { // (in hell he already teases the defeat; against a DJ boss he comes every 5th: boss_murrey.go)
		g.taunt.pending = true
	}
}

// tauntDeathsHere: the deaths in this party in this session (both players in 2P), for the pause window.
func (g *Game) tauntDeathsHere() int { return g.taunt.levelDeaths[g.levelIdx] }

var tauntSwitch = regexp.MustCompile(`\{([^{}|]*)\|([^{}|]*)\}`)

// tauntResolve: a phrase of texts_taunt.go for one or two players, with the number of deaths.
func tauntResolve(s string, two bool, n int) string {
	s = tauntSwitch.ReplaceAllStringFunc(s, func(m string) string {
		p := tauntSwitch.FindStringSubmatch(m)
		if two {
			return p[2]
		}
		return p[1]
	})
	return strings.ReplaceAll(s, "{n}", strconv.Itoa(n))
}

// tauntPick: the next phrase for a cause. Does not repeat until the pool it draws from is used up.
func (g *Game) tauntPick(cause int) int {
	t := &g.taunt
	if t.used == nil {
		t.used = map[int]bool{}
	}
	var spec, gen []int
	for i, l := range tauntLines {
		if l.cause == causeOther {
			gen = append(gen, i)
		} else if l.cause == cause {
			spec = append(spec, i)
		}
	}
	free := func(pool []int) (out []int) {
		for _, i := range pool {
			if !t.used[i] {
				out = append(out, i)
			}
		}
		return
	}
	var cand []int
	if len(spec) > 0 && tauntRand() < tauntSpecific {
		cand = free(spec)
	}
	if len(cand) == 0 {
		cand = free(gen)
	}
	if len(cand) == 0 {
		cand = free(spec)
	}
	if len(cand) == 0 { // everything of this cause was used: start over (not with the last one)
		for _, i := range append(append([]int{}, spec...), gen...) {
			delete(t.used, i)
		}
		for _, i := range append(append([]int{}, spec...), gen...) {
			if i != t.last || len(spec)+len(gen) == 1 {
				cand = append(cand, i)
			}
		}
	}
	i := cand[int(tauntRand()*float64(len(cand)))%len(cand)]
	t.used[i], t.last = true, i
	return i
}

// tauntShow: the phrase in the current language, for one or two players.
func tauntShow(idx int, two bool, n int) string {
	l := tauntLines[idx]
	if uiLang == "en" {
		return tauntResolve(l.en, two, n)
	}
	return tauntResolve(l.es, two, n)
}

// tauntDuration: seconds enough to read it, from its length.
func tauntDuration(s string) float64 {
	return clampF(2.2+0.06*float64(len([]rune(s))), tauntMinT, tauntMaxT)
}

// tauntRetry: the defeat is retried. If a taunt is owed it starts (and then runs), else false and the caller retries at once.
func (g *Game) tauntRetry(then func()) bool {
	t := &g.taunt
	if !t.pending {
		return false
	}
	t.pending = false
	n := g.progress.Stats[tauntStatKey]
	t.idx = g.tauntPick(t.cause)
	t.text = tauntShow(t.idx, g.is2P(), n)
	t.active, t.t, t.dur, t.then = true, 0, tauntDuration(t.text), then
	return true
}

// updateTaunt: runs the full-screen taunt (true while it holds the game) and the clock of the abandon laugh.
func (g *Game) updateTaunt() bool {
	t := &g.taunt
	g.tauntDemo()
	if t.quitT > 0 {
		t.quitT -= 1.0 / 60
	}
	if g.mode == ModeMenu {
		t.pending = false
	}
	if !t.active {
		return false
	}
	t.t += 1.0 / 60
	if t.t >= t.dur || (t.t >= tauntSkipAfter && tauntSkipFn()) {
		t.active = false
		if f := t.then; f != nil {
			t.then = nil
			f()
		}
	}
	return true
}

// tauntQuit: abandoning a party with Esc: he laughs with a short phrase (a bubble, not full screen; it does not block anything).
func (g *Game) tauntQuit() {
	t := &g.taunt
	i := int(tauntRand()*float64(len(tauntQuitLines))) % len(tauntQuitLines)
	if i == t.quitLine && len(tauntQuitLines) > 1 {
		i = (i + 1) % len(tauntQuitLines)
	}
	t.quitLine, t.quitT = i, tauntQuitT
	t.quitCount++
}

func tauntQuitText(i int) string {
	if uiLang == "en" {
		return tauntQuitLines[i][1]
	}
	return tauntQuitLines[i][0]
}

// ---- drawing ---------------------------------------------------------------------------------------------

// tauntSprite: Murrey's frame (0 shut, 2 open) and its size; nil without art.
func (g *Game) tauntSprite(open bool) (PropImg, bool) {
	if g.as == nil {
		return PropImg{}, false
	}
	imgs := g.as.props["murray"]
	if len(imgs) == 0 {
		return PropImg{}, false
	}
	if open && len(imgs) >= 3 {
		return finMurrayFrame(imgs[2], 2), true
	}
	return finMurrayFrame(imgs[0], 0), true
}

// tauntLayout: the geometry of the full-screen taunt (pure; whole numbers). sc: scale of Murrey; (mx, my): his top left corner;
// (bx, by, bw, bh): the bubble's paper; tw: the width of the text area.
func tauntLayout(w, h float64, lines int) (sc, mx, my, bx, by, bw, bh, tw float64) {
	sc = 2
	for s := 3.0; s <= 12; s++ {
		if w*s <= 340 && h*s <= 340 {
			sc = s
		}
	}
	mx = tauntBubbleMarg + 8
	bx = mx + w*sc + 44
	tw = screenW - tauntBubbleMarg - 4 - bx - 2*tauntPad
	lh := finBubLH / finBubScale * tauntTextScale
	bh = float64(lines-1)*lh + 2*tauntPad + 12*tauntTextScale
	bw = tw + 2*tauntPad
	by = math.Round((screenH-bh)/2) - 30
	my = math.Round(by + bh + finBubTail + 6)
	if my+h*sc > screenH-48 { // low enough to leave the hint line below
		my = screenH - 48 - h*sc
	}
	return
}

// tauntLines wrapped for the big bubble.
func (g *Game) tauntWrap(s string, tw float64) []string {
	return wrapBubble(s, tw, func(x string) float64 { return g.textW(x, tauntTextScale) }, tauntMaxLines)
}

func (g *Game) drawTaunt(dst *ebiten.Image) {
	t := &g.taunt
	if t.active {
		g.drawTauntFull(dst)
	}
	if t.quitT > 0 && !t.active {
		g.drawTauntQuit(dst)
	}
}

func (g *Game) drawTauntFull(dst *ebiten.Image) {
	t := &g.taunt
	open := int(t.t/0.18)%2 == 0 && t.t < tauntSkipAfter+0.6
	fr, ok := g.tauntSprite(open)
	if !ok {
		return
	}
	fillRect(dst, 0, 0, screenW, screenH, rgb(0x0b0612))
	b := fr.img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	_, _, _, _, _, _, _, tw := tauntLayout(w, h, 1)
	lines := g.tauntWrap(t.text, tw)
	sc, mx, my, bx, by, bw, bh, _ := tauntLayout(w, h, len(lines))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(-sc, sc) // he faces the bubble (to the right)
	op.GeoM.Translate(math.Round(mx+w*sc), math.Round(my))
	dst.DrawImage(fr.img, op)
	drawMurrayBubble(dst, bx, by, bw, bh)
	ink := rgb(0x0a0a0c)
	lh := finBubLH / finBubScale * tauntTextScale
	for i, l := range lines {
		g.drawInkText(dst, l, bx+tauntPad, by+tauntPad-6+float64(i)*lh, ink, tauntTextScale)
	}
	if t.t >= tauntSkipAfter && int(g.time*2)%2 == 0 {
		g.drawTextC(dst, "ENTER: continuar", screenW/2, screenH-16-16, rgb(0xb8b0d0), 1)
	}
}

func (g *Game) drawTauntQuit(dst *ebiten.Image) {
	t := &g.taunt
	fr, ok := g.tauntSprite(int(t.quitT/0.2)%2 == 0)
	if !ok {
		return
	}
	b := fr.img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	const sc = 3.0
	mx, my := screenW-tauntBubbleMarg-w*sc, screenH-tauntBubbleMarg-h*sc
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(math.Round(mx), math.Round(my))
	dst.DrawImage(fr.img, op)
	s := tauntQuitText(t.quitLine)
	lines := wrapBubble(s, 300, func(x string) float64 { return g.textW(x, finBubScale) }, 3)
	tw := 0.0
	for _, l := range lines {
		tw = math.Max(tw, g.textW(l, finBubScale))
	}
	bw := math.Ceil(tw) + 2*finBubPad
	bh := float64(len(lines)-1)*finBubLH + 2*finBubPad + 24
	bx := screenW - tauntBubbleMarg - bw
	by := my - finBubTail - 8 - bh
	ink, paper := rgb(0x0a0a0c), rgb(0xf6f2e6)
	fillRect(dst, bx-2, by-2, bw+4, bh+4, ink)
	fillRect(dst, bx, by, bw, bh, paper)
	tx := mx + w*sc/2 - 4 // the tail points down at his head
	for r := 0.0; r < finBubTail-1; r++ {
		wd := finBubTail - 1 - r
		fillRect(dst, tx-2, by+bh+r, wd+4, 1, ink)
		fillRect(dst, tx, by+bh+r, wd, 1, paper)
	}
	fillRect(dst, tx-2, by+bh+finBubTail-1, 4, 1, ink)
	for i, l := range lines {
		g.drawInkText(dst, l, bx+finBubPad, by+finBubPad+float64(i)*finBubLH-4, ink, finBubScale)
	}
}

// PH_TAUNT_DEMO (debug, for the screenshots): "full:N" shows the full-screen taunt with phrase N a moment after the party starts
// (N < 0: the next one; the cause from PH_TAUNT_CAUSE), "quit" shows the abandon laugh, "pause:N" fakes N deaths here (with -pausenow).
var (
	tauntDemoMode = os.Getenv("PH_TAUNT_DEMO")
	tauntDemoDone bool
)

func (g *Game) tauntDemo() {
	if tauntDemoMode == "" || tauntDemoDone || g.mode != ModePlay || g.time < 0.4 {
		return
	}
	tauntDemoDone = true
	t := &g.taunt
	parts := strings.SplitN(tauntDemoMode, ":", 2)
	n := 3
	if len(parts) == 2 {
		n, _ = strconv.Atoi(parts[1])
	}
	switch parts[0] {
	case "full":
		if g.progress.Stats == nil {
			g.progress.Stats = map[string]int{}
		}
		g.progress.Stats[tauntStatKey] = 123
		t.idx = n
		if n < 0 {
			t.idx = g.tauntPick(causeOther)
		}
		t.text = tauntShow(t.idx, g.is2P(), 123)
		t.active, t.t, t.dur = true, 0, 60 // stays up for the capture
	case "quit":
		g.tauntQuit()
		t.quitT = 60
	case "pause":
		if t.levelDeaths == nil {
			t.levelDeaths = map[int]int{}
		}
		t.levelDeaths[g.levelIdx] = n
	}
}
