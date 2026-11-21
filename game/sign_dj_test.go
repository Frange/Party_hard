package game

import "testing"

// The neon wall sign of the house party must be readable: its backing box may
// not overlap the DJ desk, the speakers or the performer (it used to hide
// behind the desk once the name became "PARTY ROCK!").
func TestSignClearOfDJAndSpeakers(t *testing.T) {
	snapshotLang(t)
	snapshotPropKinds(t)
	if st := loadAssetStore(); st != nil {
		applyObjects(st.Objs)
	}
	fitAllFootprints()
	g := animGame(t)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, d := range builtinLevels() {
			if d.Sign == "" {
				continue
			}
			w := g.textW(d.Sign, 2) + 16
			sign := Rect{d.SignPos.X - w/2, d.SignPos.Y - 12, w, 24}
			l := buildLevel(d)
			for _, p := range l.Props {
				if p.K == nil || (p.Name != "dj" && p.Name != "speaker") {
					continue
				}
				rr := propDrawnRel(p.K, p.Var)
				pr := Rect{p.X + rr.X, p.Y + rr.Y, rr.W, rr.H}
				if interArea(sign, pr) > 0 {
					t.Errorf("%s/%s: sign %v overlaps %s %v", d.Title, lang, sign, p.Name, pr)
				}
			}
			for _, pf := range d.Performers {
				if interArea(sign, Rect{pf.Pos.X - 8, pf.Pos.Y - 30, 16, 30}) > 0 {
					t.Errorf("%s/%s: sign overlaps the %s performer", d.Title, lang, pf.Role)
				}
			}
		}
	}
}
