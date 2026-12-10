package game

import "testing"

func talkReqs(n int, chat bool, txt []string) []bubReq {
	var out []bubReq
	for i := 0; i < n; i++ {
		score := talkScore + float64(i)
		if !chat {
			score = 10000
		}
		out = append(out, bubReq{key: i + 100*map[bool]int{true: 1}[chat], pri: bubGuest, score: score, cx: 100 + float64(i)*200, y: 100 + float64(i)*30, w: 40, lines: []string{txt[i]}, chat: chat})
	}
	return out
}

// At most two balloons of small talk, then 10 s of silence; the far ones first; notices are free.
func TestUI212GuestTalkRationed(t *testing.T) {
	var m bubMgr
	// everybody wants to talk all the time, a new sentence every 3 s
	var shown []float64 // frames at which a chat balloon was up
	most, last := 0, -1000.0
	firstKey := any(nil)
	for f := 0; f < 60*60; f++ {
		now := float64(f) / 60
		txt := []string{}
		for i := 0; i < 5; i++ {
			txt = append(txt, "frase numero "+string(rune('a'+i))+string(rune('a'+int(now/3)%26)))
		}
		out := m.pick(talkReqs(5, true, txt), now, nil, screenW)
		if n := talkCount(out); n > 0 {
			if firstKey == nil {
				firstKey = out[0].key
			}
			if gap := now - last; gap > 0.1 && last >= 0 && gap < talkPause {
				t.Fatalf("talk again after %.2f s", gap)
			}
			last = now
			most = max(most, n)
			shown = append(shown, now)
		}
	}
	if most != 2 {
		t.Fatalf("most at once = %d", most)
	}
	if firstKey != 104 {
		t.Fatalf("the farthest talks first, got %v", firstKey)
	}
	if len(shown) == 0 || shown[len(shown)-1] < 40 {
		t.Fatal("talk never came back")
	}
	// notices: not rationed
	var m2 bubMgr
	max4 := 0
	for f := 0; f < 600; f++ {
		out := m2.pick(talkReqs(5, false, []string{"aviso uno", "aviso dos", "aviso tres", "aviso cuatro", "aviso cinco"}), float64(f)/60, nil, screenW)
		max4 = max(max4, len(out))
	}
	if max4 != bubMax {
		t.Fatalf("notices: %d", max4)
	}
}

func TestUI212TalkUseful(t *testing.T) {
	g := &Game{dialogue: defaultDialogueBank()}
	calm := &Guest{state: gIdle}
	for _, s := range []string{"¡Shh!", "¡Fue él!", "¡Detrás del muro! ¡Se esconde!", excuseLines[0].es, "¡Llamando a la policía!"} {
		if !g.talkUseful(calm, s) {
			t.Errorf("%q is a notice", s)
		}
	}
	for _, s := range []string{"¡Hola!", "¡Salud!", "HAHA"} {
		if g.talkUseful(calm, s) {
			t.Errorf("%q is small talk", s)
		}
	}
	if !g.talkUseful(&Guest{state: gScared}, "¡Hola!") {
		t.Error("a scared guest is a notice")
	}
}

// The J1/J2 sign of the floor: from the start, under each living player in sight.
func TestUI212FloorMark(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := skLoad(t, two)
		for _, p := range g.players() {
			p.dead, p.hidden = false, false
			if !g.floorMarkShows(p) {
				t.Fatalf("2p=%v: no sign for %s", two, g.playerName(p))
			}
			if b := g.floorMarkBox(p); !b.Hits(Rect{g.wx(p.pos.X) - 1, g.wy(p.pos.Y) - 1, 2, 2}) {
				t.Fatal("the sign is not under him")
			}
		}
		g.p.dead = true
		if g.floorMarkShows(g.p) {
			t.Fatal("sign under a dead player")
		}
		g.p.dead = false
		g.mode = ModeMenu
		if g.floorMarkShows(g.p) {
			t.Fatal("sign in the menu")
		}
		g.mode = ModePlay
	}
}

// Every letter of the sign has its drawing, in both languages (J1/J2, P1/P2).
func TestUI212FloorGlyphs(t *testing.T) {
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, s := range []string{tr("J1"), tr("J2")} {
			for _, r := range s {
				if _, ok := floorGlyphs[r]; !ok {
					t.Errorf("%s: no glyph for %q of %q", lang, r, s)
				}
			}
		}
	}
}
