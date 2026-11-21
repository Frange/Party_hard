package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// v1.7.0 (owner, urgent): the clothes (disguise bag, spare disguise, closet/wardrobe) must work while CUFFED also
// when the player wears ANOTHER character: a famous one or one bought in the shop (wardrobe "Personaje"), a killer
// look, a uniform / outfit of the shop, the gold outfit, the gold VIP suit, a themed costume. After the change:
// no cuffs, and a NEW sprite on screen (spec and rendered pixels different from what he wore). 1 and 2 players.
//
// CUFFSKIN_SHOTS=<dir> also writes before/after PNGs of every case into that directory.

// cuffSkinPix: the front idle frame of a set exactly as frameImg builds it, but on the CPU (no GPU in tests).
func cuffSkinPix(cs *CharSet) *pixBuf {
	var b *pixBuf
	if cs.rig != nil {
		b = cs.rigFrame(AnimIdle, vFront, 0)
	} else {
		pp := poseFor(AnimIdle, 0)
		pp.Anim, pp.F = AnimIdle, 0
		b = genChar(cs.Spec, vFront, pp)
	}
	if cs.dress.look != 0 {
		b = cs.dressFrame(b, AnimIdle, vFront, 0)
	}
	if cs.fat {
		b = fattenFrame(b, AnimIdle, vFront)
	}
	return b.outlinedSel(0.42)
}

// cuffSkinShot writes before | after side by side, zoomed, on a dark background.
func cuffSkinShot(t *testing.T, dir, name string, a, b *pixBuf) string {
	t.Helper()
	const z, pad = 6, 8
	w := (a.w + b.w + pad*3) * z
	h := (max(a.h, b.h) + pad*2) * z
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = [4]uint8{0x22, 0x20, 0x30, 0xff}[i%4]
	}
	put := func(p *pixBuf, ox int) {
		for y := 0; y < p.h; y++ {
			for x := 0; x < p.w; x++ {
				i := (y*p.w + x) * 4
				if p.p[i+3] == 0 {
					continue
				}
				c := color.RGBA{p.p[i], p.p[i+1], p.p[i+2], 255}
				for dy := 0; dy < z; dy++ {
					for dx := 0; dx < z; dx++ {
						img.SetRGBA((ox+x)*z+dx, (pad+y)*z+dy, c)
					}
				}
			}
		}
	}
	put(a, pad)
	put(b, pad*2+a.w)
	path := filepath.Join(dir, name+".png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return path
}

type cuffSkin struct {
	name  string
	dress func(g *Game, idx int) *CharSet // puts the look on player idx the way the game does and returns his set
}

func cuffSkins() []cuffSkin {
	// a character of the wardrobe "Personaje" row (famous / shop skin), built by the real path (playerCS)
	base := func(slug string) func(g *Game, idx int) *CharSet {
		return func(g *Game, idx int) *CharSet {
			shopOwned["skin:"+slug] = true
			g.setEquipOf(idx, "base", slug)
			return g.playerCS(idx)
		}
	}
	outfit := func(id string) func(g *Game, idx int) *CharSet {
		return func(g *Game, idx int) *CharSet {
			g.setEquipOf(idx, "outfit", id)
			return g.playerCS(idx)
		}
	}
	// a killer's look put straight on the player (the wardrobe page ASESINOS dresses the enemy killers, not the
	// player, so there is no in-game path for this: it is the worst case of a named character with its own drawing)
	killer := func(slug string) func(g *Game, idx int) *CharSet {
		return func(g *Game, idx int) *CharSet {
			sp := killerSpecOf(slug)
			return newCharSet(&sp)
		}
	}
	return []cuffSkin{
		{"default", func(g *Game, idx int) *CharSet { return g.playerCS(idx) }},
		{"famous-plain(ace_ventura)", base("ace_ventura")},
		{"famous-ownartist(bob_esponja)", base("bob_esponja")},
		{"famous-hero(superman)", base("superman")},
		{"famous-footballer(lionel_messi)", base("lionel_messi")},
		{"killer(jason)", killer("jason")},
		{"killer(freddy)", killer("freddy")},
		{"killer(chucky)", killer("chucky")},
		{"uniform(out:uniform)", outfit("out:uniform")},
		{"prison(out:prison)", outfit("out:prison")},
		{"armor(out:armorgris)", outfit("out:armorgris")},
		{"gold-outfit(out:gold)", outfit("out:gold")},
		{"themed-costume", func(g *Game, idx int) *CharSet {
			return dressedCharSet(g.playerCS(idx), dressKey{uint8(costumeLookIdx(costumeLooks[1].id)), 0})
		}},
		{"vip-gold-suit", func(g *Game, idx int) *CharSet {
			me := g.p
			if idx == 1 {
				me = g.p2
			}
			me.cs = g.playerCS(idx)
			g.suitDress(me) // wearing the gold VIP suit when he gets cuffed (again)
			return me.cs
		}},
	}
}

func cuffSkinsCleanup(t *testing.T) {
	t.Helper()
	snapshotGlobals(t)
	buildShopCatalog() // the game builds it at start (game.go); the outfits' wearFx live there
	saved := map[string]bool{}
	for k, v := range shopOwned {
		saved[k] = v
	}
	t.Cleanup(func() {
		for k := range shopOwned {
			if _, ok := saved[k]; !ok {
				delete(shopOwned, k)
			}
		}
		for k, v := range saved {
			shopOwned[k] = v
		}
	})
}

func TestCuffedSkinsClothesUncuffAndChangeLook(t *testing.T) {
	cuffSkinsCleanup(t)
	shots := os.Getenv("CUFFSKIN_SHOTS")
	if shots != "" {
		if err := os.MkdirAll(shots, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, sk := range cuffSkins() {
		for _, how := range []string{"bag", "bag+poison", "spare", "closet"} {
			for _, mode := range []string{"1P", "2P-J1", "2P-J2"} {
				name := fmt.Sprintf("%s/%s/%s", sk.name, how, mode)
				g, _ := mineGame(t, mode != "1P")
				me, idx := g.p, 0
				if mode == "2P-J2" {
					me, idx = g.p2, 1
				}
				other := g.otherPlayer(me)
				me.cs = sk.dress(g, idx)
				before := me.cs
				pixBefore := cuffSkinPix(before)
				if sk.name != "default" {
					sp := playerSpec()
					if plain := cuffSkinPix(newCharSet(&sp)); bytes.Equal(plain.p, pixBefore.p) {
						t.Fatalf("%s: setup: the skin is not on (he looks like the plain protagonist)", name)
					}
				}
				g.wanted = 70
				g.markSuspect(me)
				if other != nil {
					g.markSuspect(other)
				}
				if !g.isSuspectP(me) {
					t.Fatalf("%s: setup not cuffed", name)
				}
				switch how {
				case "bag", "bag+poison":
					if how == "bag+poison" {
						me.item, me.doses = "poison", poisonDoses
					}
					pr := &Prop{Name: "disguisebag", K: propKinds["disguisebag"], X: me.pos.X + 6, Y: me.pos.Y + 4, Foot: Rect{me.pos.X + 4, me.pos.Y + 2, 8, 4}}
					g.lvl.Props = append(g.lvl.Props, pr)
					g.asPlayer(idx, g.interact)
					if !pr.gone {
						t.Fatalf("%s: bag not picked up", name)
					}
					g.autoDisguise()
				case "spare":
					me.item, me.doses, me.spare = "smoke", 0, "disguise"
					g.autoDisguise()
				case "closet":
					g.lvl.Props = []*Prop{{Name: "wardrobe", K: &PropKind{H: 20}, X: me.pos.X + 4, Y: me.pos.Y + 4, Foot: Rect{me.pos.X + 2, me.pos.Y + 2, 8, 4}}}
					g.asPlayer(idx, g.interact)
				}
				if g.isSuspectP(me) {
					t.Errorf("%s: still cuffed", name)
				}
				if me.cs == nil || me.cs == before {
					t.Errorf("%s: the set did not change", name)
					continue
				}
				if me.cs.Spec == nil || me.cs.Spec.Name != "" || me.cs.dress.look != 0 || me.cs.rig != nil {
					t.Errorf("%s: the new look still carries the old skin (name %q)", name, me.cs.Spec.Name)
				}
				if before.Spec != nil && fmt.Sprintf("%+v", *me.cs.Spec) == fmt.Sprintf("%+v", *before.Spec) {
					t.Errorf("%s: the spec did not change", name)
				}
				pixAfter := cuffSkinPix(me.cs)
				if pixAfter.w == pixBefore.w && pixAfter.h == pixBefore.h && bytes.Equal(pixAfter.p, pixBefore.p) {
					t.Errorf("%s: the rendered sprite is identical", name)
				}
				if other != nil && !g.isSuspectP(other) {
					t.Errorf("%s: the partner lost his cuffs", name)
				}
				if how == "bag+poison" && me.item != "poison" {
					t.Errorf("%s: the poison was lost (%q)", name, me.item)
				}
				if shots != "" && (how == "bag" || how == "closet") && mode != "2P-J1" {
					safe := []rune{}
					for _, r := range sk.name + "_" + how + "_" + mode {
						if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
							safe = append(safe, r)
						} else {
							safe = append(safe, '_')
						}
					}
					t.Logf("shot %s", cuffSkinShot(t, shots, string(safe), pixBefore, pixAfter))
				}
			}
		}
	}
}

// Every character the wardrobe can put on (every character card with a preset, killers too), cuffed, picks up the
// clothes and then, in a new game, changes in a closet: no cuffs and a different sprite, 1 and 2 players (J2).
func TestCuffedEveryWardrobeSkinChangesLook(t *testing.T) {
	cuffSkinsCleanup(t)
	seen := map[string]bool{}
	n := 0
	for _, c := range albumCards() {
		if seen[c.slug] || c.slug == "" || presetByName(c.slug) == nil || (c.kind() != cardChar && c.kind() != cardKiller) {
			continue
		}
		seen[c.slug] = true
		n++
		for _, two := range []bool{false, true} {
			for _, how := range []string{"bag", "closet"} {
				g, _ := mineGame(t, two)
				me, idx := g.p, 0
				if two {
					me, idx = g.p2, 1
				}
				shopOwned["skin:"+c.slug] = true
				g.setEquipOf(idx, "base", c.slug)
				me.cs = g.playerCS(idx)
				before := me.cs
				pixBefore := cuffSkinPix(before)
				g.wanted = 70
				g.markSuspect(me)
				if how == "bag" {
					pr := &Prop{Name: "disguisebag", K: propKinds["disguisebag"], X: me.pos.X + 6, Y: me.pos.Y + 4, Foot: Rect{me.pos.X + 4, me.pos.Y + 2, 8, 4}}
					g.lvl.Props = append(g.lvl.Props, pr)
					g.asPlayer(idx, g.interact)
					g.autoDisguise()
				} else {
					g.lvl.Props = []*Prop{{Name: "wardrobe", K: &PropKind{H: 20}, X: me.pos.X + 4, Y: me.pos.Y + 4, Foot: Rect{me.pos.X + 2, me.pos.Y + 2, 8, 4}}}
					g.asPlayer(idx, g.interact)
				}
				name := fmt.Sprintf("%s/two=%v/%s", c.slug, two, how)
				if g.isSuspectP(me) {
					t.Errorf("%s: still cuffed", name)
				}
				if me.cs == before || me.cs.Spec == nil || me.cs.Spec.Name != "" {
					t.Errorf("%s: the skin stayed on", name)
					continue
				}
				if pa := cuffSkinPix(me.cs); pa.w == pixBefore.w && pa.h == pixBefore.h && bytes.Equal(pa.p, pixBefore.p) {
					t.Errorf("%s: same sprite", name)
				}
			}
		}
	}
	if n < 250 {
		t.Fatalf("only %d wardrobe characters checked", n)
	}
	t.Logf("%d wardrobe characters checked (x2 players x bag/closet)", n)
}
