package game

import (
	"reflect"
	"strings"
	"testing"
)

// debugRowNamed: the row of the DEBUG screen with this label.
func debugRowNamed(t *testing.T, g *Game, label string) debugRow {
	t.Helper()
	for _, r := range g.debugRows() {
		if r.label == label {
			return r
		}
	}
	t.Fatalf("DEBUG row %q not found", label)
	return debugRow{}
}

// every row has a page, a name per page and an English text; the new things are rows of their own (v1.9.0 reorganisation)
func TestDebugPagesAndTexts(t *testing.T) {
	g := prizeGame(t)
	rows := g.debugRows()
	seen := map[string]bool{}
	for _, r := range rows {
		if seen[r.label] {
			t.Errorf("row %q twice", r.label)
		}
		seen[r.label] = true
		if r.page < dbgPgFoot || r.page >= dbgPages {
			t.Errorf("row %q on page %d", r.label, r.page)
		}
		if _, ok := langDataEN[r.label]; !ok && !strings.HasPrefix(r.label, "Modo SIGILO") && !strings.HasPrefix(r.label, "Sigilo") {
			if tr2 := trENof(r.label); tr2 == r.label {
				t.Errorf("no English text for the row %q", r.label)
			}
		}
	}
	for _, p := range debugPageNames {
		if langDataEN[p] == "" {
			t.Errorf("no English text for the page %q", p)
		}
	}
	for tier := 0; tier < 5; tier++ { // the mode names are shown in both languages
		if s := debugTierName(tier); langDataEN[s] == "" {
			t.Errorf("no English text for the menu state %q", s)
		}
	}
	for _, label := range []string{"Murrey: propuesta del 110 % o código (ver)", "Aviso 100 % en la partida (ver)", "Icono de Murrey en el menú (ver)", "Infierno completado: sale en el selector", hellDebugNames[0], hellDebugNames[1],
		hellDebugNames[2], hellDebugNames[3], "Estado del menú (◄ ► elige, Enter lo ve)", "Faltan por conseguir (◄ ► tipo)"} {
		debugRowNamed(t, g, label)
	}
	// the animations are rows of the tab ESCENAS only: the menu / hell tabs do not repeat them (v1.9.1)
	for _, label := range []string{"Celebración del último trofeo (ver)", "Oferta de Murrey (forzar)", "Transición de sangre (ver)", "Ver escena", hellDebugNames[4]} {
		if seen[label] {
			t.Errorf("the row %q repeats an animation of ESCENAS", label)
		}
	}
	// "Murray" with an a is gone from the DEBUG texts: the character is Murrey
	for _, r := range rows {
		if strings.Contains(r.label, "Murray") || strings.Contains(r.val(), "Murray") {
			t.Errorf("row %q spells the name wrong", r.label)
		}
	}
}

// trENof: the English text of s through the same table the screen uses.
func trENof(s string) string {
	old := uiLang
	uiLang = "en"
	defer func() { uiLang = old }()
	return tr(s)
}

// The page keys: up / down walk the rows and cross to the next / previous page, nothing is out of range on any page.
func TestDebugPageNavigation(t *testing.T) {
	g := prizeGame(t)
	for p := 0; p < dbgPages; p++ {
		g.dbg.page = p
		vis := g.debugVisible()
		np := debugPageRows(g.debugRows(), p)
		if len(vis) != np+debugPageRows(g.debugRows(), dbgPgFoot) || np == 0 {
			t.Errorf("page %d: %d visible rows, %d on the page", p, len(vis), np)
		}
		for i, r := range vis {
			if i < np && r.page != p || i >= np && r.page != dbgPgFoot {
				t.Errorf("page %d row %d (%q) is on page %d", p, i, r.label, r.page)
			}
		}
	}
	g.debugSetPage(-1)
	if g.dbg.page != dbgPages-1 {
		t.Errorf("page before the first: %d", g.dbg.page)
	}
	g.debugSetPage(dbgPages)
	if g.dbg.page != 0 {
		t.Errorf("page after the last: %d", g.dbg.page)
	}
}

// Every row of the new pages calls what it says and saves nothing: the real progress is the same after the session.
func TestDebugNewRowsSessionOnly(t *testing.T) {
	g := prizeGame(t)
	progressFrozen = false
	old := testStartLevel
	t.Cleanup(func() { testStartLevel = old; hellDbgPending = 0; hellForceListed = false })
	started := -1
	testStartLevel = func(_ *Game, i int) { started = i }
	real := cloneProgress(g.progress)
	check := func(what string) {
		t.Helper()
		if !progressFrozen || debugSnap == nil {
			t.Errorf("%s: the session is not open or the progress is not frozen", what)
		}
	}

	g.dbg.tier = 0
	g.dbg.tier = tierBronze + 1
	debugRowNamed(t, g, "Estado del menú (◄ ► elige, Enter lo ve)").act()
	if g.mode != ModeMenu || g.menuTier() != tierBronze {
		t.Errorf("menu state: mode %d tier %d", g.mode, g.menuTier())
	}
	check("menu state")

	g.mode = ModeDebug
	debugRowNamed(t, g, "Murrey: propuesta del 110 % o código (ver)").act()
	if g.mode != ModeMenu || g.murray.phase != murrayTalk || !g.murray.forced || len(g.murray.pages) != len(murrayPagesFor(murProp)) || g.progress.DebugPrize != real.DebugPrize {
		t.Errorf("Murrey's first talk: mode %d phase %d pages %d prize %d (real %d)", g.mode, g.murray.phase, len(g.murray.pages), g.progress.DebugPrize, real.DebugPrize)
	}
	check("Murrey's talk")
	g.murray = murrayOffer{}

	g.mode = ModeDebug
	debugRowNamed(t, g, "Icono de Murrey en el menú (ver)").act()
	if g.mode != ModeMenu || !g.murray.iconForce || !g.murrayIconShown() {
		t.Errorf("icon: mode %d forced %v shown %v", g.mode, g.murray.iconForce, g.murrayIconShown())
	}
	check("icon")
	g.murray = murrayOffer{}

	g.mode = ModeDebug
	nToasts := len(g.toasts)
	debugRowNamed(t, g, "Aviso 100 % en la partida (ver)").act()
	if started < 0 || len(g.toasts) != nToasts+1 || !g.toasts[len(g.toasts)-1].done100 {
		t.Errorf("100 %% notice: started %d toasts %d", started, len(g.toasts))
	}
	check("100 % notice")
	g.toasts = nil

	g.mode = ModeDebug
	debugRowNamed(t, g, debugAnimLabel(sceneCount+2, "Menú: celebración del último trofeo")).act()
	if !g.allFx.on {
		t.Error("the last trophy celebration did not start")
	}
	g.allFx = allTrophiesFx{}

	g.mode = ModeDebug
	debugRowNamed(t, g, debugAnimLabel(sceneCount+1, "Menú: oferta de Murrey")).act()
	if g.mode != ModeMenu || g.murray.phase != murrayTalk || !g.murray.forced || g.menuTier() != tierGold {
		t.Errorf("Murrey's offer: mode %d phase %d forced %v tier %d", g.mode, g.murray.phase, g.murray.forced, g.menuTier())
	}
	g.murray = murrayOffer{}

	g.mode = ModeDebug
	debugRowNamed(t, g, debugAnimLabel(sceneCount, "Menú: transición de sangre")).act()
	if g.mode != ModeMenu || !g.blood.on {
		t.Errorf("blood: mode %d on %v", g.mode, g.blood.on)
	}
	g.blood = bloodFx{}

	g.mode = ModeDebug
	hr := debugRowNamed(t, g, "Infierno completado: sale en el selector")
	if hr.val() != "NO" {
		t.Fatalf("hell starts %q", hr.val())
	}
	hr.act()
	if !g.progress.HellDone || hr.val() != "SÍ" || !g.hellListed() {
		t.Error("the row did not list the hell in the selector in the session")
	}
	hr.act()
	if g.progress.HellDone || g.hellListed() {
		t.Error("the row did not hide it again")
	}

	for i, name := range hellDebugNames[:hellDebugRows] {
		started = -1
		debugRowNamed(t, g, name).act()
		if started != hellLevelIndex || hellDbgPending != i {
			t.Errorf("%q: level %d (hell is %d), pending %d (want %d)", name, started, hellLevelIndex, hellDbgPending, i)
		}
		check(name)
	}

	g.debugEnd()
	if progressFrozen || debugSnap != nil || g.murray.iconForce {
		t.Errorf("leaving DEBUG: frozen %v snap %v icon forced %v", progressFrozen, debugSnap != nil, g.murray.iconForce)
	}
	if !reflect.DeepEqual(g.progress, real) {
		t.Error("the real progress changed during the DEBUG session")
	}
}
