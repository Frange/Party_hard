package game

import (
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The two skins "Satán" (v1.9.1): the reward for finishing EL INFIERNO the first time (Progress.HellSatan). One for each
// player, same devil with other colours: player 1 is red with black horns and white-hot eyes, player 2 is purple with
// blue horns and cyan eyes. They are NOT cards of OBJETIVOS, not trophies and not shop items: they only appear in the
// wardrobe ("Personaje") once hell is won, and they never change the gold mode of the menu.
//   - As a skin (24x44 frames, every view and pose): CharSpec.hell = hkSatan | variant<<4, painted by hellPen.paintSatan on top
//     of an ordinary big body (horns, glowing eyes, fangs, big wings, a tail). hellSkeletonSpec turns it into bones like any
//     other skin (Satan's first blow).
//   - As the big devil of the final animation (hell_end.go): the boss's picture (hell_satan_art.go) recoloured, with a sword
//     and the wings of the skin (newSatanImg).
// ---------------------------------------------------------------------------

// satanSlugs: the slugs of the two skins (the wardrobe keeps them in the slot "base" like any character).
var satanSlugs = [2]string{"satan_j1", "satan_j2"}

// satanNames: what the wardrobe shows (generic devils: no person, no work).
var satanNames = [2]string{"Satán rojo", "Satán morado"}

// satanDescs: the line of the wardrobe under each one.
var satanDescs = [2][2]string{
	{"El nuevo jefe del Infierno, versión rojo clásico. Cuernos negros, ojos de soldador.", "The new boss of Hell, classic red edition. Black horns, welder's eyes."},
	{"El nuevo jefe del Infierno, versión morada. Cuernos azules y mucho estilo.", "The new boss of Hell, purple edition. Blue horns and a lot of style."},
}

// satanVariantOf: 0 or 1 when the slug is one of the two skins, -1 otherwise.
func satanVariantOf(slug string) int {
	for i, s := range satanSlugs {
		if s == slug {
			return i
		}
	}
	return -1
}

// satanSkinPreset: the preset of a Satán skin by slug (presetByName falls back to it; the skins are in no list of characters,
// so no card, no trophy and no count of the 71 sees them).
func satanSkinPreset(slug string) func(*rand.Rand) CharSpec {
	v := satanVariantOf(slug)
	if v < 0 {
		return nil
	}
	return func(*rand.Rand) CharSpec { return satanSkinSpec(v) }
}

// satanSkinSpec: the player as the new devil, variant 0 (player 1, red) or 1 (player 2, purple).
func satanSkinSpec(variant int) CharSpec {
	variant &= 1
	s := hellBuild(rand.New(rand.NewSource(660+int64(variant))), hkDemon, 0)
	sk := hx(hellSkins[hkSatan][variant])
	s.Name, s.DisplayName = satanSlugs[variant], satanNames[variant]
	s.Skin, s.Hair = sk, shade(sk, 0.6)
	s.Body = BodyBig
	s.Top, s.Shirt, s.Shirt2 = TopBare, sk, sk
	s.Bottom, s.Pants, s.Shoes = BotPants, hx(0x1c1020), hx(0x1a1012)
	s.Carry, s.CarryCol = HoldNone, color.RGBA{}
	s.noOverride = true
	s.hell = hellCode(hkSatan, variant)
	return s
}

// syncSatanOwned: the skins are "owned" (the wardrobe asks ownedID) once hell was won. Nothing is written to Progress.Owned.
func syncSatanOwned(p *Progress) {
	if p == nil || !p.HellSatan {
		return
	}
	for _, s := range satanSlugs {
		shopOwned["skin:"+s] = true
	}
}

// ---- the sprite of the skin -------------------------------------------------------------------------------

// paintSatan: horns, glowing eyes, fangs, big wings and a tail on the head and the shoulders of the body.
func (h *hellPen) paintSatan(ey int) {
	horn, eye, mem, rib := hx(0x2a1a22), hx(0xffffff), hx(0x3a0a18), hx(0x8a2038)
	if h.variant&1 == 1 {
		horn, eye, mem, rib = hx(0x4a90ff), hx(0x90f4ff), hx(0x1a1450), hx(0x5a56d8)
	}
	h.bigWings(mem, rib)
	h.horn(-1, 8, horn, true)
	h.horn(1, 8, horn, true)
	h.glowEyes(ey, eye)
	h.grimMouth(ey + 3)
	if !h.back() { // a second, heavier brow and a hard jaw line: serious, not silly
		xs := []int{h.ix() - 4, h.ix() + 2}
		if h.side() {
			xs = []int{h.ix() + 1}
		}
		for _, x := range xs {
			h.b.rect(x, ey-2, 3, 1, hellInk)
		}
		h.b.rect(h.faceX()-3, ey+5, 6, 1, shade(h.skin, 0.68))
	}
	h.tail(h.dark)
}

// grimMouth: a closed, down-turned line with two small fangs (no grin).
func (h *hellPen) grimMouth(y int) {
	if h.back() {
		return
	}
	fx := h.faceX()
	if h.side() {
		h.b.set(fx, y, hx(0x3a0a10))
		h.b.set(fx, y+1, hx(0xf8f4ec))
		return
	}
	h.b.rect(fx-2, y, 4, 1, hx(0x3a0a10))
	h.b.set(fx-3, y+1, hx(0x3a0a10))
	h.b.set(fx+2, y+1, hx(0x3a0a10))
	h.b.set(fx-2, y+1, hx(0xf8f4ec))
	h.b.set(fx+1, y+1, hx(0xf8f4ec))
}

// bigWings: bat wings that open wider than the succubus' ones (front and back views); one in profile.
func (h *hellPen) bigWings(col, rib color.RGBA) {
	ty := int(h.torsoY)
	tw := bodyWidth(h.s.Body)
	for _, sg := range []int{-1, 1} {
		if h.side() && sg > 0 {
			continue
		}
		x := int(h.cx) + sg*(tw/2+2)
		if h.side() {
			x = int(h.cx) - 3
		}
		for i := 0; i < 6; i++ { // the membrane fans out upwards and ends in scallops
			h.b.rect(x+sg*i, ty-i-2, 1, i+5-(i%2), col)
		}
		h.b.set(x+sg*5, ty-7, rib)
		h.b.set(x+sg*3, ty-5, rib)
		h.b.set(x+sg*1, ty-3, rib)
	}
}

// ---- the big devil of the final animation -------------------------------------------------------------------

// the colours of the boss' picture, and what each one becomes for variant 0 (red) and 1 (purple)
var satRecolor = [2]map[color.RGBA]color.RGBA{
	{
		satHorn: hx(0x3a2a30), satHornD: hx(0x1c1216), satEyeY: hx(0xffffff),
		satWingA: hx(0x2a0a1a), satWingB: hx(0x4a1230),
	},
	{
		satRed: hx(0x8a3ac0), satRedL: hx(0xa860e0), satRedD: hx(0x5a2088), satRedDD: hx(0x3a1060),
		satHorn: hx(0x58a0ff), satHornD: hx(0x2a64c8), satEyeY: hx(0x90f4ff),
		satWingA: hx(0x1a1450), satWingB: hx(0x2e2a88),
	},
}

// genNewSatan: the boss' picture in a pose with the colours of a skin, a sword in his right hand and the wings up or down.
func genNewSatan(variant, pose int, wingsUp bool) *pixBuf {
	variant &= 1
	b := genSatanW(pose, boolI(wingsUp))
	m := satRecolor[variant]
	for i := 0; i+3 < len(b.p); i += 4 {
		if b.p[i+3] == 0 {
			continue
		}
		c := color.RGBA{b.p[i], b.p[i+1], b.p[i+2], b.p[i+3]}
		if n, ok := m[c]; ok {
			b.p[i], b.p[i+1], b.p[i+2] = n.R, n.G, n.B
		}
	}
	if pose == satPoseSit { // the sword rests upright on his knee, held by the right hand (the left of the picture)
		steel, light, edge := hx(0xb8c4d8), hx(0xf4f8ff), hx(0x6a7490)
		hx0 := 41
		b.rect(hx0-1, 8, 4, 36, edge)
		b.rect(hx0, 8, 2, 36, steel)
		b.rect(hx0, 9, 1, 34, light)
		b.set(hx0, 6, light)
		b.set(hx0+1, 7, steel)
		b.rect(hx0-4, 44, 10, 2, satGold) // the guard
		b.set(hx0-4, 44, satGoldD)
		b.set(hx0+5, 44, satGoldD)
		b.rect(hx0-1, 46, 4, 2, satClaw)                                           // the grip under his hand
		b.ellipse(float64(hx0)+0.5, 46, 2.8, 2.6, hx(hellSkins[hkSatan][variant])) // the hand over it
	}
	return b
}

var newSatanImgs = map[int]*ebiten.Image{}

// newSatanImg: the picture (outlined, cached) of the new Satan of variant v in a pose, wings up or down.
func newSatanImg(variant, pose int, wingsUp bool) *ebiten.Image {
	key := (variant&1)*1000 + pose*10 + boolI(wingsUp)
	if newSatanImgs[key] == nil {
		newSatanImgs[key] = genNewSatan(variant, pose, wingsUp).outlinedSel(0.35).img()
	}
	return newSatanImgs[key]
}
