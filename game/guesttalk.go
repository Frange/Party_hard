package game

import "slices"

// The small talk of the guests (v1.9.212, UI212): at most talkMax balloons of it at a time and, once they are gone,
// talkPause seconds of silence before the next. The ones far from the players talk first. Useful notices (a witness, an
// alarm, somebody hiding, a thing on offer) are not small talk: they neither count nor wait. Only the balloons change:
// the guests move and act as always.

const (
	talkMax   = 2
	talkPause = 10.0
	talkLapse = 0.1                            // a talker not asking for this long has finished
	talkScore = float64(bubGuest)*10000 - 5000 // under every notice of a guest, over the animals
)

type talkRation struct {
	round int     // balloons admitted since the last silence
	seen  bool    // somebody has talked
	last  float64 // when a balloon of small talk was last on screen
}

func talkCount(sel []bubReq) (n int) {
	for _, r := range sel {
		if r.chat {
			n++
		}
	}
	return n
}

// may: can one more balloon of small talk join sel?
func (t *talkRation) may(sel []bubReq, now float64) bool {
	if talkCount(sel) == 0 {
		return !t.seen || now-t.last >= talkPause
	}
	return talkCount(sel) < talkMax && t.round < talkMax
}

func (t *talkRation) admit(sel []bubReq) {
	if talkCount(sel) == 0 {
		t.round = 0
	}
	t.round++
}

func (t *talkRation) shown(out []bubReq, now float64) {
	if talkCount(out) > 0 {
		t.seen, t.last = true, now
	}
}

// talkNoticeCats: the situations of the dialogue bank that tell the player something.
var talkNoticeCats = []string{"scared", "saw_body", "calling_police", "accused"}

var talkNoticeSet map[string]bool

func talkNotices() map[string]bool {
	if talkNoticeSet != nil {
		return talkNoticeSet
	}
	s := map[string]bool{}
	add := func(lines ...string) {
		for _, l := range lines {
			s[l] = true
		}
	}
	add(hideLines...)
	add(memLines...)
	add(suitcaseLines...)
	add(fireCries...)
	add(blackoutScreams...)
	add(gyScreams...)
	add(vendorShouts[:]...)
	for _, e := range excuseLines { // a witness about to talk
		add(e.es)
	}
	add("¡Detrás del muro! ¡Se esconde!", "¡Ahí está! ¡A por él!", "¡Que no escape! ¡Rodeadlo!",
		"¡Aaah!", "¡Corre!", "¡Viene!", "¡Socorro!", "¡AAAAH!", "¡AAAH!", "¡ZOMBI!", "¡¡AGENTE!!",
		"¡Teléfono roto!", "¡Sin línea!", "¡Que viene el toro!", "¡Me largo!",
		"¡ME HA MORDIDO!", "¡AY, MI PIERNA!", "¡SERPIENTE!", "¡QUÉ PICOR!", "me mareo...",
		"¿qué me pasa?", "*COF COF*", "¡GAS!", "¡NO RESPIRO!", "Cof, cof...")
	talkNoticeSet = s
	return s
}

// talkUseful: is this line of gu a notice and not small talk?
func (g *Game) talkUseful(gu *Guest, txt string) bool {
	switch gu.state {
	case gAlarm, gToPhone, gCall, gFlee, gScared, gReport, gZombie:
		return true
	}
	if talkNotices()[txt] {
		return true
	}
	for _, bank := range g.dialogue {
		for _, c := range talkNoticeCats {
			if slices.Contains(bank[c], txt) {
				return true
			}
		}
	}
	return false
}
