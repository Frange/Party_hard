package game

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// raw button numbers of the fake pads (padraw.go): 12 buttons and a hat
const (
	t213X     = 1
	t213O     = 2
	t213Up    = 12
	t213Right = 13
	t213Down  = 14
	t213Left  = 15
)

type rig213 struct {
	t      *testing.T
	g      *Game
	hw     *fakeRawHW
	mx, my int
	click  bool
}

// rig213New: the main menu with fake pads (real wrappers of padraw.go), a fake mouse, no keyboard, nothing written.
func rig213New(t *testing.T) *rig213 {
	t.Helper()
	g := prizeGame(t)
	hw := rawPadTestSetup(t)
	r := &rig213{t: t, g: g, hw: hw, mx: -50, my: -50}
	oc, ok, ov, okk, ovp := vpRealCursorFn, vpRealClickFn, vptr, vpKeysFn, settingsFileOverride
	ocorner, oflag := g.cornerSel, debugFlagForce
	oOff := g.debugOff
	t.Cleanup(func() {
		vpRealCursorFn, vpRealClickFn, vptr, vpKeysFn, settingsFileOverride = oc, ok, ov, okk, ovp
		g.cornerSel, debugFlagForce, g.debugOff = ocorner, oflag, oOff
		g.helpOv, g.trophyOv, g.pause, g.mode = false, false, pauseState{}, ModeMenu
	})
	vpRealCursorFn = func() (int, int) { return r.mx, r.my }
	vpRealClickFn = func() bool { return r.click }
	vpKeysFn = func() bool { return false }
	o1, o2, o3, o4 := mouseCursorFn, mouseClickFn, helpCursorFn, helpClickFn
	t.Cleanup(func() { mouseCursorFn, mouseClickFn, helpCursorFn, helpClickFn = o1, o2, o3, o4 })
	mouseCursorFn, mouseClickFn, helpCursorFn, helpClickFn = vpCursor, vpClick, vpCursor, vpClick // the real wiring
	vptr = virtualPointer{armed: map[ebiten.GamepadID]bool{}}
	settingsFileOverride = filepath.Join(t.TempDir(), "settings.json")
	debugFlagForce = -1
	g.mode, g.mainSel, g.cornerSel, g.helpOv, g.trophyOv, g.pause = ModeMenu, 0, cornerNone, false, false, pauseState{}
	g.debugOff = false
	return r
}

func (r *rig213) step() {
	r.t.Helper()
	r.hw.tick++
	if err := r.g.Update(); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig213) tap(p *fakeRawPad, b int) {
	r.t.Helper()
	p.btn[b] = true
	r.step()
	p.btn[b] = false
	r.step()
}

func TestMenuCornersByPad(t *testing.T) {
	for _, two := range []bool{false, true} {
		r := rig213New(t)
		g := r.g
		twoPlayerMode = two
		p := r.hw.plug(1, 16)
		if two {
			p = r.hw.plug(2, 16) // the second pad does it all
		}
		r.step()
		n := len(g.menuList())
		r.tap(p, t213Up)
		if g.cornerSel != cornerTrophy {
			t.Fatalf("2P=%v: UP from the first row: corner %d", two, g.cornerSel)
		}
		r.tap(p, t213Left)
		if g.cornerSel != cornerHelp {
			t.Fatalf("2P=%v: LEFT: corner %d", two, g.cornerSel)
		}
		r.tap(p, t213X)
		if !g.helpOv || g.mode != ModeMenu {
			t.Fatalf("2P=%v: X on '?' must open the help", two)
		}
		r.tap(p, t213O)
		if g.helpOv || g.cornerSel != cornerHelp {
			t.Fatalf("2P=%v: O closes the help back on '?' (open %v corner %d)", two, g.helpOv, g.cornerSel)
		}
		r.tap(p, t213Right)
		r.tap(p, t213X)
		if !g.trophyOv || g.mode != ModeMenu {
			t.Fatalf("2P=%v: X on the counter must open the trophies", two)
		}
		r.tap(p, t213Down) // inside the window the d-pad moves its list
		r.tap(p, t213O)
		if g.trophyOv || g.cornerSel != cornerTrophy {
			t.Fatalf("2P=%v: O closes the window back on the counter", two)
		}
		r.tap(p, t213Down)
		if g.cornerSel != cornerNone || g.mainSel != 0 {
			t.Fatalf("2P=%v: DOWN goes back to the row: corner %d row %d", two, g.cornerSel, g.mainSel)
		}
		r.tap(p, t213Right) // the first row is not the players row
		if g.cornerSel != cornerTrophy {
			t.Fatalf("2P=%v: RIGHT from a row: corner %d", two, g.cornerSel)
		}
		r.tap(p, t213Up)
		if g.cornerSel != cornerNone || g.mainSel != n-1 {
			t.Fatalf("2P=%v: UP goes on round the menu: row %d", two, g.mainSel)
		}
		// keyboard: as before
		g.mainSel = 0
		pressSeq(t, g, []Action{actUp})
		if g.cornerSel != cornerNone || g.mainSel != n-1 {
			t.Fatalf("2P=%v: keyboard UP from the first row: corner %d row %d", two, g.cornerSel, g.mainSel)
		}
		// the real mouse takes the focus away and still clicks the counter
		g.mainSel = 0
		r.tap(p, t213Up)
		r.mx, r.my = 300, 300
		r.step()
		if g.cornerSel != cornerNone {
			t.Fatalf("2P=%v: moving the mouse must drop the corner focus", two)
		}
		r.mx, r.my = int(trophyHudX)+20, int(trophyHudY)+10
		r.click = true
		r.step()
		r.click = false
		if !g.trophyOv {
			t.Fatalf("2P=%v: mouse click on the counter", two)
		}
		g.trophyOv = false
	}
}

func TestStickPointer(t *testing.T) {
	r := rig213New(t)
	g := r.g
	p := r.hw.plug(1, 16)
	r.step()
	sel := g.mainSel
	// drift: never wakes, from rest or from the start
	p.axes[0] = 0.28
	for i := 0; i < 60; i++ {
		r.step()
	}
	if vptr.shown || g.mainSel != sel {
		t.Fatal("a drifting stick woke the pointer")
	}
	p2 := r.hw.plug(2, 16)
	p2.axes[1] = 0.8 // off centre since it was plugged: never seen at rest
	for i := 0; i < 30; i++ {
		r.step()
	}
	if vptr.shown {
		t.Fatal("a stick never seen at rest woke the pointer")
	}
	p2.axes[1] = 0
	p.axes[0] = 1
	for i := 0; i < 10; i++ {
		r.step()
	}
	x, y := mouseCursorFn()
	if !vptr.shown || x <= screenW/2 || g.mainSel != sel {
		t.Fatalf("stick right: shown %v at %d,%d row %d", vptr.shown, x, y, g.mainSel)
	}
	// two pads pushing: the stronger wins, they do not add up
	p.axes[0], p2.axes[0] = 0.6, -1
	r.step()
	if x2, _ := mouseCursorFn(); x2 >= x {
		t.Fatalf("two pads: %d -> %d", x, x2)
	}
	p.axes[0], p2.axes[0] = 0, 0
	r.step()
	// hover highlights, X clicks where it points (not the focused row)
	idx := 0
	for i, id := range g.menuList() {
		if id == menuTrophies {
			idx = i
		}
	}
	vptr.x, vptr.y = 200, menuRowY(idx, len(g.menuList()))+10
	r.step()
	if g.mainSel != idx {
		t.Fatalf("hover: row %d, want %d", g.mainSel, idx)
	}
	vptr.x = 700 // nothing there
	r.step()
	r.tap(p, t213X)
	if g.mode != ModeMenu {
		t.Fatal("X over nothing activated the focused row")
	}
	vptr.x = 200
	r.step()
	r.tap(p, t213X)
	if g.mode != ModeTrophies {
		t.Fatalf("X over the row: mode %d", g.mode)
	}
	r.tap(p, t213O)
	// the d-pad hides the pointer and moves the focus; X then activates the focus
	g.mainSel = 0
	r.tap(p, t213Down)
	if vptr.shown || g.mainSel != 1 {
		t.Fatalf("d-pad: shown %v row %d", vptr.shown, g.mainSel)
	}
	if x, y := mouseCursorFn(); x != -1 || y != -1 {
		t.Fatalf("hidden pointer reports %d,%d", x, y)
	}
	// the pointer reaches the trophy counter and the "?"
	p.axes[0] = 1
	r.step()
	p.axes[0] = 0
	r.step()
	vptr.x, vptr.y = trophyHudX+20, trophyHudY+10
	r.step()
	r.tap(p, t213X)
	if !g.trophyOv {
		t.Fatal("pointer + X on the counter")
	}
	r.tap(p, t213O)
	vptr.x, vptr.y = helpBtnX+10, helpBtnY+10
	r.tap(p, t213X)
	if !g.helpOv {
		t.Fatal("pointer + X on '?'")
	}
	r.tap(p, t213O)
	// the real mouse wins over a drifting stick: its click lands where the mouse is
	p.axes[0] = 0.29
	r.mx, r.my = int(trophyHudX)+20, int(trophyHudY)+10
	r.click = true
	r.step()
	r.click = false
	if vptr.own || vptr.shown || !g.trophyOv {
		t.Fatalf("real click with drift: own %v shown %v window %v", vptr.own, vptr.shown, g.trophyOv)
	}
	g.trophyOv = false
	for i := 0; i < 30; i++ {
		r.step()
	}
	if vptr.own {
		t.Fatal("drift took the mouse back")
	}
	// a bare party: no pointer; with the pause window: pointer, but only after the stick rests
	g.mode, g.pause = ModePlay, pauseState{}
	p.axes[0] = 1
	if g.pointerAllowed() {
		t.Fatal("pointer allowed in a party")
	}
	g.pointerUpdate(1.0 / 60)
	g.pause.open = true
	g.pointerUpdate(1.0 / 60)
	if vptr.shown {
		t.Fatal("a stick held from the party woke the pointer")
	}
	p.axes[0] = 0
	r.hw.tick++
	g.pointerUpdate(1.0 / 60)
	p.axes[0] = 1
	r.hw.tick++
	g.pointerUpdate(1.0 / 60)
	if !vptr.shown {
		t.Fatal("no pointer in the pause window")
	}
	g.capturing = true
	if g.pointerAllowed() {
		t.Fatal("pointer while a button is being assigned")
	}
	g.capturing = false
}

func TestRightStickScrollsAsWheel(t *testing.T) {
	r := rig213New(t)
	r.hw.plug(1, 16)
	ow, ax, os := wheelFn, padAxisFn, stickRows
	t.Cleanup(func() { wheelFn, padAxisFn, stickRows = ow, ax, os })
	wheelFn = func() (float64, float64) { return 0, 0 }
	v := 0.0
	padAxisFn = func(_ ebiten.GamepadID, a ebiten.StandardGamepadAxis) float64 {
		if a == ebiten.StandardGamepadAxisRightStickVertical {
			return v
		}
		return 0
	}
	menuWheel() // seen at rest
	v = 1.0
	sum := 0.0
	for i := 0; i < 60; i++ {
		_, wy := menuWheel()
		sum += wy
	}
	if sum > -7 || sum < -10 {
		t.Fatalf("one second down: %v notches", sum)
	}
	v = 0.3
	if _, wy := menuWheel(); wy != 0 {
		t.Fatal("drift scrolled")
	}
}

func TestFullscreenSetting(t *testing.T) {
	g := leftGame(t)
	ob, ob2, otp, od, bn := binds, binds2, twoPlayerMode, devPref, bloodNoticeSeen
	op, ol, os_, og, oseen, ofr := fullscreenPref, fullscreenLive, fsSetFn, fsGetFn, fsSeen, fsFrames
	t.Cleanup(func() {
		binds, binds2, twoPlayerMode, devPref, bloodNoticeSeen = ob, ob2, otp, od, bn
		fullscreenPref, fullscreenLive, fsSetFn, fsGetFn, fsSeen, fsFrames = op, ol, os_, og, oseen, ofr
	})
	win, sets := false, 0
	fsSetFn = func(v bool) { win = v; sets++ }
	fsGetFn = func() bool { return win }
	fsSeen, fsFrames = false, 0
	file := func() string {
		var raw map[string]json.RawMessage
		d, _ := os.ReadFile(settingsFileOverride)
		json.Unmarshal(d, &raw)
		return string(raw["fullscreen"])
	}
	os.WriteFile(settingsFileOverride, []byte(`{"mine":"kept"}`), 0o644)
	fullscreenPref = false
	loadPlayerSettings()
	if !fullscreenPref {
		t.Fatal("a file without the key (never chosen) must start in full screen")
	}
	fullscreenPref = false
	// a quiet run: neither the window nor the file
	fullscreenLive = false
	g.setLeftChange(setRowFull, 1)
	if sets != 0 || file() != "" || g.setLeftValue(setRowFull) != "◄ SÍ ►" {
		t.Fatalf("quiet: sets %d file %q", sets, file())
	}
	fullscreenPref, fullscreenLive = false, true
	for _, dir := range []int{1, -1, 0} {
		want := !fullscreenPref
		g.setLeftChange(setRowFull, dir)
		if win != want || file() != map[bool]string{true: "true", false: "false"}[want] {
			t.Fatalf("dir %d: window %v file %q", dir, win, file())
		}
	}
	// saved with the rest and read back
	saveBindings()
	fullscreenPref = false
	loadPlayerSettings()
	if !fullscreenPref || file() != "true" {
		t.Fatal("not read back")
	}
	for i := 0; i <= fsSettle; i++ {
		fullscreenWatch(false)
	}
	fullscreenWatch(true) // F11
	if win || fullscreenPref || file() != "false" {
		t.Fatalf("F11: window %v pref %v file %q", win, fullscreenPref, file())
	}
	fullscreenWatch(false)
	win = true // the green button of the system
	fullscreenWatch(false)
	if !fullscreenPref || file() != "true" {
		t.Fatal("a change from outside is not kept")
	}
}

func TestExitDebugLeavesANormalGame(t *testing.T) {
	for _, how := range []string{"pad", "keys", "mouse"} {
		r := rig213New(t)
		g := r.g
		of, oh, oa := debugFlagForce, hellV2, ateamForce
		odf, ofv, ofe := dbgFest, hellV2Force, fastEv // the audits pin the festival off: put it all back
		t.Cleanup(func() {
			debugFlagForce, hellV2, ateamForce = of, oh, oa
			dbgFest, hellV2Force, fastEv = odf, ofv, ofe
		})
		p := r.hw.plug(1, 16)
		r.step()
		debugFlagForce = 1 // even with the developer file on disk
		before := cloneProgress(g.progress)
		pressSeq(t, g, konamiSeq)
		g.mode, g.dbg.page, g.dbgSel = ModeDebug, dbgPgRules, 0
		g.debugBegin()
		g.dbg.immune, g.dbg.powers, g.dbg.levels, g.dbg.shop = true, true, true, true
		g.debugApply()
		ateamForce.car, hellV2, dbgFest, fastEv = true, true, 2, true
		// a pause in a debug party
		g.pauseDebugChoose(pdRowGod)
		g.pauseDebugChoose(pdRowGod)
		rows := g.debugVisible()
		exit := -1
		for i, row := range rows {
			if row.page == dbgPgFoot && exit < 0 {
				exit = i
			}
		}
		switch how {
		case "pad":
			for g.dbgSel != exit {
				r.tap(p, t213Up)
			}
			r.tap(p, t213X)
		case "keys":
			g.dbgSel = exit
			pressSeq(t, g, []Action{actConfirm})
		case "mouse":
			np := debugPageRows(g.debugRows(), g.dbg.page)
			r.mx, r.my = 300, int(math.Round(debugRowYs(exit, np)))+4
			r.step()
			r.click = true
			r.step()
			r.click = false
		}
		if g.mode != ModeMenu || debugSnap != nil || hasDebugRow(g) || g.debugAvail() || len(g.pauseList()) != 3 {
			t.Fatalf("%s: mode %d session %v row %v pause %v", how, g.mode, debugSnap != nil, hasDebugRow(g), g.pauseList())
		}
		if !reflect.DeepEqual(g.dbg, debugState{}) || g.powerImmune || g.god || ateamForce.car || hellV2 || dbgFest != 0 || fastEv {
			t.Fatalf("%s: something of DEBUG stays on: %+v", how, g.dbg)
		}
		if !reflect.DeepEqual(before, g.progress) {
			t.Fatalf("%s: the progress changed", how)
		}
		debugFlagForce = -1
		pressSeq(t, g, konamiSeq)
		if !hasDebugRow(g) {
			t.Fatalf("%s: the code must open DEBUG again", how)
		}
		g.konamiOn = false
	}
}

// The four boss parties: the DJ is not in BAJAS x/N, nor one of the last guests; the party ends when he is beaten.
func TestBossDJNotCounted(t *testing.T) {
	if len(bossDefs) != 4 {
		t.Fatalf("%d bosses", len(bossDefs))
	}
	for _, two := range []bool{false, true} {
		for _, d := range bossDefs {
			g := bossGame(t, two, 0)
			g.bossRun = bossRun{}
			g.bossBegin(d.id, 0)
			g.loadLevel(d.levelIdx())
			g.lvl.graded, g.titleT, g.mode = true, 0, ModePlay
			if g.boss == nil {
				t.Fatalf("%s: no boss", d.id)
			}
			dj := g.boss.dj
			people := len(g.guests) + len(g.guards) - g.vipStaffN()
			if g.total != people-1 || g.aliveCount() != g.total || g.bloodDeaths() != 0 {
				t.Fatalf("%s 2P=%v: total %d of %d people, alive %d", d.id, two, g.total, people, g.aliveCount())
			}
			plainPeople := 0
			for _, gu := range g.guests {
				if !gu.out() && gu != dj {
					plainPeople++
				}
			}
			if n := g.hudCounts().people; n != plainPeople {
				t.Fatalf("%s: the HUD counts %d people, want %d", d.id, n, plainPeople)
			}
			left := 3
			for _, gu := range g.guests {
				if gu != dj && gu.py == nil && left > 0 {
					left--
					continue
				}
				if gu != dj {
					gu.dead = true
				}
			}
			for _, gd := range g.guards {
				gd.dead = true
			}
			for _, n := range []int{3, 1} {
				if n == 1 {
					k := 0
					for _, gu := range g.guests {
						if gu != dj && !gu.out() {
							if k++; k > 1 {
								gu.dead = true
							}
						}
					}
				}
				ts := g.lastTargets()
				if len(ts) != n || g.aliveCount() != n {
					t.Fatalf("%s 2P=%v: %d targets, alive %d, want %d", d.id, two, len(ts), g.aliveCount(), n)
				}
				for _, p := range ts {
					if p == dj.pos {
						t.Fatalf("%s: the DJ is marked", d.id)
					}
				}
			}
			for _, gu := range g.guests {
				if gu != dj {
					gu.dead = true
				}
			}
			g.checkDone()
			if g.mode != ModePlay || !g.bossStands() || g.partyWonBySlow() || len(g.lastTargets()) != 0 || g.aliveCount() != 0 {
				t.Fatalf("%s 2P=%v: with only the DJ: mode %d stands %v alive %d", d.id, two, g.mode, g.bossStands(), g.aliveCount())
			}
			bossStep(g, 2)
			if g.boss.phase != bpJump {
				t.Fatalf("%s 2P=%v: the DJ did not jump (phase %d)", d.id, two, g.boss.phase)
			}
			total, kills := g.total, g.run.killsOf(0)+g.run.killsOf(1)
			g.bossFinish()
			if g.mode == ModePlay || g.total != total || g.aliveCount() != 0 || g.run.killsOf(0)+g.run.killsOf(1) != kills {
				t.Fatalf("%s 2P=%v: finish: mode %d total %d/%d", d.id, two, g.mode, g.total, total)
			}
		}
	}
}

// The guard's warning is the floor sign (red, double, blinking at first); nothing is drawn over the head.
func TestGuardWarnOnFloorSign(t *testing.T) {
	for _, two := range []bool{false, true} {
		g, gd := guardWarnGame(t, two)
		p := g.p
		p.pos = openSpot(t, g)
		plain := g.floorMarkBox(p)
		gd.pos, gd.state = Vec{p.pos.X - 10, p.pos.Y}, gdChase
		g.time = 10
		g.guardTouch(gd)
		if !p.guardWarned || p.guardWarnAt != 10 {
			t.Fatalf("warned %v at %v", p.guardWarned, p.guardWarnAt)
		}
		if b := g.floorMarkBox(p); b.W <= plain.W || b.H <= plain.H {
			t.Error("no second ring")
		}
		g.time = 10 + 1.0/3
		a := g.floorWarnCol(p)
		g.time = 10 + 2.0/3
		b := g.floorWarnCol(p)
		g.time = 30
		c := g.floorWarnCol(p)
		if a == b || c.R != 255 || c.G > 20 || c.B > 20 || c == playerColor(0) || c == playerColor(1) {
			t.Errorf("colours %v %v %v", a, b, c)
		}
		if src, _ := readSrcOrDie("draw.go"); strings.Contains(string(src), "drawGuardWarns") {
			t.Error("the ! over the head is still drawn")
		}
	}
}
