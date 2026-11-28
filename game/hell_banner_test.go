package game

import "testing"

// the banners of the party of hell (3.2 s messages) sit on the floor, clear of the thrones (their base ends at y 152) and of the
// lava (the first pool starts at y 252) by 12 px, and 16 px from both edges of the screen, in both languages
func TestHellBannerClear(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	pairs := [][2]string{
		{"¡EL INFIERNO TE HA CONVERTIDO EN ESQUELETO!", "Otro golpe y se acabó"},
		{"¡SATANASA TE HA CONVERTIDO EN ESQUELETO!", "Otro golpe y se acabó"},
		{"¡SATÁN TE HA CONVERTIDO EN ESQUELETO!", "Otro golpe y se acabó"},
		{"¡SATÁN Y SATANASA SE LEVANTAN!", "Golpéalos hasta que caigan"},
		{"¡SATÁN SE LEVANTA!", "Golpéale hasta que caiga"},
		{"¡SATÁN HA CAÍDO!", ""}, {"¡SATANASA HA CAÍDO!", ""},
	}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, p := range pairs {
			s1, s2 := tr(p[0]), p[1]
			if s2 != "" {
				s2 = tr(s2)
			}
			bx, by, bw, bh, _, _ := g.hellBannerBox(s1, s2)
			if by < 152+12 || by+bh > 252-12 {
				t.Errorf("[%s] %q: box y %.0f..%.0f, needs 164..240", lang, p[0], by, by+bh)
			}
			if bx < 16 || bx+bw > screenW-16 {
				t.Errorf("[%s] %q: box x %.0f..%.0f too near the edge", lang, p[0], bx, bx+bw)
			}
		}
	}
}
