package game

import (
	"image/color"
	"math/rand"
	"sort"
	"testing"
)

// sleeperSkins: a devil (the wardrobe skin of hell), a green giant, a masked hero in a cape, a vampire and a sponge.
func sleeperSkins() map[string]CharSpec {
	out := map[string]CharSpec{"satan_j1": satanSkinSpec(0), "satan_j2": satanSkinSpec(1)}
	for _, n := range []string{"hulk", "batman", "dracula", "bob_esponja"} {
		if f := presetByName(n); f != nil {
			out[n] = f(rand.New(rand.NewSource(1)))
		}
	}
	return out
}

// TestSleeperIsTheRealSprite: the sleeper in the bed shows the colours of the very sprite of the character (horns, mask,
// cape, wings...), on his back, on his belly and on his side. Without a running game: the pixels come from the CharSet.
func TestSleeperIsTheRealSprite(t *testing.T) {
	skins := sleeperSkins()
	if len(skins) < 4 {
		t.Fatalf("only %d skins built", len(skins))
	}
	views := []struct {
		name string
		pose int
		vw   int
	}{{"boca arriba", pBack, vFront}, {"boca abajo", pBelly, vBack}, {"de lado", pSideU, vSide}}
	for name, sp := range skins {
		sp := sp
		cs := newCharSet(&sp)
		look := sleepLookOf(cs)
		if look.heads == nil {
			t.Fatalf("%s: no sprite for the sleeper", name)
		}
		for _, v := range views {
			// the colours of the head and shoulders of the sprite (rows 0..20), the commonest first
			b := cs.frameBuf(AnimIdle, v.vw, 0)
			cnt := map[color.RGBA]int{}
			for y := 0; y < 20; y++ {
				for x := 0; x < b.w; x++ {
					if c := b.px(x, y); c.A > 0 && c != outlineCol && headLum(c) > 12 && headLum(c) < 225 { // (the whites are the open eyes: asleep they shut)
						cnt[c]++
					}
				}
			}
			type kv struct {
				c color.RGBA
				n int
			}
			var list []kv
			for c, n := range cnt {
				list = append(list, kv{c, n})
			}
			sort.Slice(list, func(i, j int) bool {
				return list[i].n > list[j].n || (list[i].n == list[j].n && headLum(list[i].c) > headLum(list[j].c))
			})
			w, _, pix := sleepFrameBytes(sleepPoses[v.pose], 0, look)
			have := map[color.RGBA]int{}
			for k := 0; k+3 < len(pix); k += 4 {
				if pix[k+3] > 0 {
					have[color.RGBA{pix[k], pix[k+1], pix[k+2], 255}]++
				}
			}
			_ = w
			need := 3
			if len(list) < need {
				need = len(list)
			}
			for i := 0; i < need; i++ {
				// a sprite pixel is 2x2 cells: it must show up at least once
				if have[list[i].c] < 2 {
					t.Errorf("%s (%s): the dominant colour %v of the sprite (%d px) is not in the sleeper", name, v.name, list[i].c, list[i].n)
				}
			}
		}
	}
}

// TestSleeperDemonKeepsHornsAndRedBand: the devil of the wardrobe lies with its black horns and its red face, not with a
// generic skin-coloured head.
func TestSleeperDemonKeepsHornsAndRedBand(t *testing.T) {
	sp := satanSkinSpec(0)
	cs := newCharSet(&sp)
	look := sleepLookOf(cs)
	_, _, pix := sleepFrameBytes(sleepPoses[pBack], 0, look)
	generic := rgb(0xe0b088)
	red := 0
	for k := 0; k+3 < len(pix); k += 4 {
		c := color.RGBA{pix[k], pix[k+1], pix[k+2], 255}
		if pix[k+3] > 0 && c == generic {
			t.Fatalf("the generic skin colour is in the sleeper")
		}
		if pix[k+3] > 0 && c.R > 150 && c.G < 70 && c.B < 70 {
			red++
		}
	}
	if red < 40 {
		t.Errorf("only %d red cells: the face and band of the devil are missing", red)
	}
}

// TestBlanketReliefIsTheBodyOfTheSprite: the bumps of the blanket come from the SAME warp that lays the sprite down: every
// cell that bumps lies on the silhouette of the character and every deep cell of the silhouette bumps, for the eight
// postures, in the 1P bed and in the mirrored 2P bed, and halfway through a turn.
func TestBlanketReliefIsTheBodyOfTheSprite(t *testing.T) {
	for name, sp := range sleeperSkins() {
		sp := sp
		cs := newCharSet(&sp)
		look := sleepLookOf(cs)
		if look.heads == nil {
			t.Fatalf("%s: no sprite", name)
		}
		for _, who := range []int{0, 1, 2} {
			var l sleepLayout
			if who == 0 {
				l = sleepLayout1P()
			} else {
				l = sleepLayout2P(who - 1)
			}
			for i := 0; i < 2*pCount; i++ {
				ps := sleepPoses[i%pCount]
				if i >= pCount {
					ps = blendPose(&sleepPoses[i-pCount], &sleepPoses[(i-pCount+1)%pCount], 0.5)
				}
				mk := func(empty bool) *sleepRaster {
					r := newSleepRaster(l.cols, l.rows)
					r.setLayout(l)
					d := sleepDraw{look: look, main: rgb(0x3a6aa0), light: rgb(0x6a9ac8), dark: rgb(0x2c5688), pillowCol: rgb(0xa2aabb), empty: empty, stripeEvery: 22}
					renderSleeper(r, ps, d)
					return r
				}
				full, plain := mk(false), mk(true)
				w := full.warpFor(&ps, look.heads)
				if w == nil {
					t.Fatalf("%s: no warp", name)
				}
				diff, stray, missed := 0, 0, 0
				for cy := 0; cy < full.h; cy++ {
					for cx := 0; cx < full.w; cx++ {
						if !full.blanketAt(&ps, cx, cy) {
							continue
						}
						bx, by := full.body(cx, cy)
						if bx < ps.cover+ps.slope*by+2.6 || bx > full.footX-1.3 || by > ps.covD-1 || by < ps.covU+0.8 {
							continue // the hem and the fold have their own colours
						}
						depth, _ := w.bump(bx, by)
						a, b := full.at(cx, cy), plain.at(cx, cy)
						if a != b {
							diff++
							if depth == 0 {
								stray++
							}
						} else if depth >= 0.6 {
							missed++
						}
					}
				}
				if stray > 0 || missed > 0 {
					t.Errorf("%s who=%d posture %d: %d bumps outside the body, %d body cells flat", name, who, i, stray, missed)
				}
			}
		}
	}
}

// TestSleeperSpriteNeverStraysOutsideTheBlanket: past the fold of the blanket nothing of the lying sprite (a cape, wings, a
// tail, a hat) may be drawn outside the blanket's outline but the foot that is out of it: that was the strange "wrinkle"
// beside the blanket that showed up in some postures. Every skin, the eight postures and the halfway blends, 1P, 2P and
// the mirrored bed of player 2.
func TestSleeperSpriteNeverStraysOutsideTheBlanket(t *testing.T) {
	layouts := map[string]sleepLayout{"1P": sleepLayout1P(), "2P-J1": sleepLayout2P(0), "2P-J2": sleepLayout2P(1)}
	for name, sp := range sleeperSkins() {
		sp := sp
		look := sleepLookOf(newCharSet(&sp))
		for ln, l := range layouts {
			r := newSleepRaster(l.cols, l.rows)
			r.setLayout(l)
			d := sleepDraw{look: look, main: rgb(0x3a6aa0), light: rgb(0x6a9ac8), dark: rgb(0x2c5688), pillowCol: rgb(0xa2aabb)}
			for i := 0; i < pCount; i++ {
				for _, u := range []float64{0, 0.25, 0.5, 0.75} {
					ps := sleepPoses[i]
					if u > 0 {
						ps = blendPose(&sleepPoses[i], &sleepPoses[(i+1)%pCount], u)
					}
					renderSleeper(r, ps, d)
					for cy := 0; cy < r.h; cy++ {
						for cx := 0; cx < r.w; cx++ {
							if r.pix[(cy*r.w+cx)*4+3] == 0 || r.blanketAt(&ps, cx, cy) {
								continue
							}
							bx, by := r.body(cx, cy)
							if !r.spriteMayShow(&ps, bx, by) {
								t.Fatalf("%s %s postura %s u=%.2f: pixel suelto fuera de la manta en (%.1f,%.1f)", name, ln, sleepPoseNames[i], u, bx, by)
							}
						}
					}
				}
			}
		}
	}
}
