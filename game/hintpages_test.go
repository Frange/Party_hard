package game

import (
	"strings"
	"testing"
)

// W215: no hint of a level is cut in the box of the band (2 lines per page): every word of every text reaches a page,
// in order, the lines fit the box, a text that fits in a page is not split between two, and there is no orphan word.
func TestHintPagesNeverCutNorOrphan(t *testing.T) {
	g := peLoad(t, 0, false)
	var texts []string
	for _, th := range hintThemes {
		texts = append(texts, th.goal, th.tip)
	}
	texts = append(texts, hintVIP, hintCams, hintTraps, hintPoison, hintDisguise, hintComKill, hintComPhones)
	for _, lang := range []string{"es", "en"} {
		setLang(t, lang)
		for _, s := range texts {
			pages := g.centrePages(barItem{kind: barHint, lines: []barLine{{s: s}}})
			var got []string
			for _, p := range pages {
				if len(p) > centreLines {
					t.Errorf("%s %q: a page of %d lines", lang, s, len(p))
				}
				for _, l := range p {
					if w := g.textW(l.s, 1); w > centreTextW {
						t.Errorf("%s %q: line %q is %v px wide (box %v)", lang, s, l.s, w, centreTextW)
					}
					got = append(got, strings.Fields(tr(l.s))...)
				}
			}
			if want := strings.Fields(tr(s)); strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("%s %q: text lost or changed: %q", lang, s, strings.Join(got, " "))
			}
			if len(pages) > 1 {
				t.Errorf("%s %q: one text on %d pages", lang, s, len(pages))
			}
			if len(pages) == 1 && len(pages[0]) == 2 && len(strings.Fields(pages[0][1].s)) < 2 && len(strings.Fields(pages[0][0].s)) > 1 {
				t.Errorf("%s %q: orphan word %q", lang, s, pages[0][1].s)
			}
		}
		// the goal and the tip together: never more than 2 pages, none of them cut
		for k, th := range hintThemes {
			p := g.centrePages(barItem{kind: barHint, lines: []barLine{{s: th.goal}, {s: th.tip}}})
			if len(p) > 2 {
				t.Errorf("%s %s: goal+tip on %d pages", lang, k, len(p))
			}
		}
	}
}

// W215: the messages of the box stay 5 s at least, and the queue neither piles up nor delays old news.
func TestMessagesFiveSecondsAndQueueDrains(t *testing.T) {
	if centrePageS < 5 || barMsgBusy < 5 || sayLife < 5 || tipSecs < 5 || toastLife < 5 || recToastLife < 5 {
		t.Fatalf("a message must stay 5 s: page %v busy %v life %v tip %v toast %v rec %v", centrePageS, barMsgBusy, sayLife, tipSecs, toastLife, recToastLife)
	}
	g := peLoad(t, 0, false)
	now := 1000.0
	sayClock = func() float64 { return now }
	sayState.mem, sayState.last, sayState.lastAt, sayState.shownAt, sayState.queue, sayState.urgent = nil, "", 0, 0, nil, ""
	g.msgs = nil
	g.lh.closed = true
	g.toasts = nil
	for i := 0; i < 8; i++ { // a burst of different news
		g.sayOffer("Noticia número " + itoa(i))
	}
	if len(sayState.queue) > sayQueued {
		t.Fatalf("queue of %d", len(sayState.queue))
	}
	shown := map[string]float64{}
	var order []string
	for step := 0; step < 60*60 && (len(g.msgs) > 0 || len(sayState.queue) > 0); step++ {
		now += 1.0 / 60
		g.updateMsgBar(1.0 / 60)
		before := ""
		if len(g.msgs) > 0 {
			before = g.msgs[0].text
		}
		g.tickNews(1.0/60, g.bar.kind == barMsg && !g.barPaused())
		if before != "" {
			if shown[before] == 0 {
				order = append(order, before)
			}
			shown[before] += 1.0 / 60
		}
	}
	for _, s := range order {
		if shown[s] < 4.95 {
			t.Errorf("%q stayed %.2f s", s, shown[s])
		}
	}
	if len(order) < 2 || now-1000 > 40 {
		t.Errorf("queue: %d messages shown in %.1f s", len(order), now-1000)
	}
}
