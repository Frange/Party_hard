package game

import (
	"image/color"
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// The creatures of EL INFIERNO (v1.8.2): every guest of hell is new. Six models, each with colour variants, all drawn by
// code on top of an ordinary body (like the aliens of aliens.go): CharSpec.hell = kind | variant<<4. genHellChar paints
// the body as usual (bald, big head, the dress the model wants) and then its own head, horns, wings and tail in every
// view and animation; the lying frames are the standing ones turned, so the dead keep their horns and bones.
// Also here: the skeleton the player turns into when Satan hits him the first time (hellSkeletonSpec).
// Nobody is a real person or a character of a work: generic monsters.
// ---------------------------------------------------------------------------

const (
	hkSkeleton = 1 + iota // bones, a skull with dark sockets, ribs on the chest
	hkDemon               // red skin, horns, yellow eyes, fangs and a tail
	hkVampire             // pale, slicked hair, a cape, red eyes and fangs
	hkSuccubus            // violet or pink skin, small horns, bat wings and a tail
	hkImp                 // the little devil: orange, pointy ears, a goatee, a tail and a torch
	hkDeath               // the Death: a black hooded robe over a skull
	hkKinds    = hkDeath
	// hkSatan is NOT a guest of the crowd (hellMix never picks it): it is the look of the two skins "Satán" the player wins by
	// finishing hell (hell_satan_skin.go).
	hkSatan = hkKinds + 1
)

var hellKindNames = [hkSatan + 1]string{"", "esqueleto", "demonio", "vampiro", "súcubo", "diablillo", "la Muerte", "Satán"}

// hellSkins: the colours of each model's skin (the variant picks one).
var hellSkins = [hkSatan + 1][]uint32{
	hkSkeleton: {0xe4dec8, 0xd4cdb4, 0xc8c8c0, 0xe8dcb0},
	hkDemon:    {0xc02a1c, 0x9a1a1a, 0xd8481c, 0x7a2a6a},
	hkVampire:  {0xe8dcd8, 0xd8d0d8, 0xc8d8d0, 0xf0e4dc},
	hkSuccubus: {0xc8508c, 0xa062c8, 0xd0586a, 0x8a4ab8},
	hkImp:      {0xe0702a, 0xd0481c, 0xe8902a, 0xb83a28},
	hkDeath:    {0xe8e2cc, 0xd8d2bc, 0xe0dcd0, 0xc8c2ac},
	hkSatan:    {0xc82a1c, 0x7a3aa8, 0xc82a1c, 0x7a3aa8}, // the red one (player 1) and the purple one (player 2)
}

func hellCode(kind, variant int) uint8 { return uint8(kind&15 | (variant&3)<<4) }

// hellOf: the kind and the variant of a creature (ok = false for anybody else).
func hellOf(s *CharSpec) (kind, variant int, ok bool) {
	if s == nil || s.hell == 0 {
		return 0, 0, false
	}
	return int(s.hell & 15), int(s.hell>>4) & 3, true
}

// isHellCS: is this guest a creature of hell?
func isHellCS(cs *CharSet) bool { return cs != nil && cs.Spec != nil && cs.Spec.hell != 0 }

// ---- the specs ------------------------------------------------------------------------------------------

// hellBuild: the body of a creature (a plain guest made bald, big headed and dressed for its model) and its code.
func hellBuild(r *rand.Rand, kind, variant int) CharSpec {
	s := genericSpec(r)
	s.Name, s.DisplayName = "", ""
	sk := hx(hellSkins[kind][variant&3])
	s.Skin = sk
	s.Hair2, s.Hat, s.Glasses, s.Beard = HairBald, HatNone, GlassNone, BeardNone
	s.Head, s.Eyes, s.Mask, s.MaskKind = HeadBig, EyesAlien, color.RGBA{}, 0
	s.Makeup, s.Censor, s.Face, s.Ride, s.Weapon = false, false, 0, 0, 0
	s.Cape, s.Bust, s.Hips, s.Female = color.RGBA{}, 0, 0, false
	s.Carry, s.CarryCol = HoldNone, color.RGBA{}
	s.Hair = shade(sk, 0.6)
	s.Body = []int{BodySlim, BodyNormal, BodyNormal, BodyBig}[r.Intn(4)]
	if s.Stature < -2 {
		s.Stature = -2 // room above the head for the horns and the hood
	}
	s.Bottom = BotPants
	dark := []uint32{0x1a1218, 0x2a1418, 0x14141c, 0x2a1a2a}
	switch kind {
	case hkSkeleton:
		s.Top, s.Shirt, s.Shirt2 = TopBare, sk, shade(sk, 0.8)
		s.Pants, s.Shoes = hx(pick(r, []uint32{0x3a3226, 0x2a2a30, 0x4a2a22})), shade(sk, 0.8)
		s.Body = BodySlim
		if r.Intn(3) == 0 {
			s.Bottom = BotShorts
		}
	case hkDemon:
		s.Top, s.Shirt, s.Shirt2 = TopBare, sk, sk
		s.Bottom, s.Pants = BotPants, hx(pick(r, []uint32{0x2a1a14, 0x1a1a22, 0x4a1a14}))
		s.Shoes = hx(0x1a1210)
		s.Body = []int{BodyBig, BodyBig, BodyFat, BodyNormal}[r.Intn(4)]
		if r.Intn(3) == 0 {
			s.Bottom = BotTrunks
		}
	case hkVampire:
		s.Hair2, s.Hair = []int{HairComb, HairPompadour, HairShort}[r.Intn(3)], hx(0x121014)
		s.Top, s.Shirt, s.Shirt2 = TopSuit, hx(pick(r, dark)), hx(0xf0ece8)
		s.Accent = hx(0xa01428)
		s.Cape = hx(pick(r, []uint32{0x8a1024, 0x2a1038, 0x14141c}))
		s.Pants, s.Shoes = s.Shirt, hx(0x0e0e12)
		s.Body = []int{BodySlim, BodyNormal}[r.Intn(2)]
	case hkSuccubus:
		s.Female, s.Bust, s.Hips = true, 2, 1
		s.Hair2, s.Hair = []int{HairLong, HairBob, HairPony}[r.Intn(3)], hx(pick(r, []uint32{0x14101c, 0x3a0a1a, 0x1a1030}))
		s.Top, s.Shirt, s.Shirt2 = TopDress, hx(pick(r, []uint32{0x14101c, 0x5a0a1a, 0x2a0a3a})), hx(0xc83a5a)
		s.Pants, s.Shoes = s.Shirt, hx(0x14101c)
		s.Body = BodySlim
		s.Makeup = true
	case hkImp:
		s.Top, s.Shirt, s.Shirt2 = TopBare, sk, sk
		s.Bottom, s.Pants = BotShorts, hx(pick(r, []uint32{0x3a1a14, 0x1a1a22}))
		s.Shoes = shade(sk, 0.6)
		s.Body = []int{BodySlim, BodyNormal}[r.Intn(2)]
		s.Carry = HoldTorch
	case hkDeath:
		s.Top = TopRobe
		s.Shirt, s.Shirt2, s.Accent = hx(0x14121a), hx(0x24202c), hx(0x6a6270)
		s.Cape = hx(0x0e0c14)
		s.Pants, s.Shoes = s.Shirt, hx(0x0e0c14)
		s.Body = BodyNormal
	}
	s.hell = hellCode(kind, variant)
	return s
}

// hellSkeletonSpec: what Satan's first blow makes of the player: the same man, now all bones (his trousers and shoes stay).
func hellSkeletonSpec(base *CharSpec) CharSpec {
	var s CharSpec
	if base != nil {
		s = *base
	}
	bone := hx(hellSkins[hkSkeleton][0])
	s.Skin, s.Hair = bone, shade(bone, 0.6)
	s.Hair2, s.Hat, s.Glasses, s.Beard = HairBald, HatNone, GlassNone, BeardNone
	s.Head, s.Eyes, s.Mask, s.MaskKind = HeadBig, EyesAlien, color.RGBA{}, 0
	s.Makeup, s.Censor, s.Face = false, false, 0
	s.Top, s.Shirt, s.Shirt2 = TopBare, bone, shade(bone, 0.8)
	s.Cape, s.Bust, s.Hips = color.RGBA{}, 0, 0
	s.Shoes = shade(bone, 0.8)
	if s.Pants.A == 0 {
		s.Pants = hx(0x3a3226)
	}
	if s.Body != BodySlim && s.Body != BodyNormal {
		s.Body = BodyNormal
	}
	s.alien, s.noOverride = 0, true
	s.hell = hellCode(hkSkeleton, 0)
	return s
}

// ---- the dice of hell's crowd ----------------------------------------------------------------------------

var (
	hellRng  *rand.Rand
	hellSeed int64 // tests: non-zero = deterministic
)

func hellDice() *rand.Rand {
	if hellRng == nil {
		sd := hellSeed
		if sd == 0 {
			sd = 0x6e11f1 ^ int64(len(hellKindNames))*7919
		}
		hellRng = rand.New(rand.NewSource(sd))
	}
	return hellRng
}

// hellMix: how common each model is among the guests (the Death is rare, one per party at most).
var hellMix = []int{hkSkeleton, hkSkeleton, hkSkeleton, hkDemon, hkDemon, hkDemon, hkVampire, hkVampire, hkSuccubus, hkSuccubus, hkImp, hkImp, hkImp}

// hellGuestSpec: the n-th guest of the crowd: the models rotate so that every one of them shows up, the variants vary.
func hellGuestSpec(r *rand.Rand, n int) CharSpec {
	kind := hellMix[n%len(hellMix)]
	if n == 7 {
		kind = hkDeath // one Death at the party
	}
	return hellBuild(r, kind, r.Intn(4))
}

// ---- painting --------------------------------------------------------------------------------------------

// hellTorso: the geometry of the body for this pose: the x of its centre, the y of the shoulders and of the hips.
func hellTorso(s *CharSpec, vw int, p Pose) (cx, top, hip float64) {
	p = opPose(s, p)
	bob := math.Round(p.Bob)
	if p.Sit {
		bob = math.Max(bob, 3)
	}
	hip = 26 + float64(s.Stature) + bob
	top = hip - 10
	shiftX := 0.0
	if vw == vSide {
		shiftX = p.Lean * 0.7
	}
	cx = float64(charCX) + 0.5 + p.Sway*0.7 + shiftX
	return
}

func genHellChar(s *CharSpec, vw int, p Pose) *pixBuf {
	plain := *s
	plain.hell = 0
	plain.Name, plain.DisplayName = "", "" // the special pictures (a bean, a hero...) are found by name: the bones are drawn on the generic body
	b := genChar(&plain, vw, p)
	kind, variant, _ := hellOf(s)
	if kind < 1 || kind > hkSatan {
		return b
	}
	cx, cy, rx, ry, top := alienHeadGeom(s, vw, p)
	a := &alienPen{b: b, vw: vw, cx: cx, cy: cy, rx: rx, ry: ry, f: p.F, open: p.Open,
		skin: hx(hellSkins[kind][variant&3]), s: s, torsoTop: top}
	a.dark, a.light = shade(a.skin, 0.68), shade(a.skin, 1.18)
	_, torso, hip := hellTorso(s, vw, p)
	hp := &hellPen{alienPen: a, kind: kind, variant: variant, torsoY: torso, hipY: hip}
	hp.paint()
	return b
}

type hellPen struct {
	*alienPen
	kind, variant int
	torsoY, hipY  float64
}

var (
	hellBone  = hx(0xe8e2cc)
	hellInk   = hx(0x1a1410)
	hellGlowY = hx(0xffd838)
	hellGlowR = hx(0xff3a28)
)

// socket: a dark eye socket 2x2 with an optional glow pixel.
func (h *hellPen) sockets(y int, glow color.RGBA, hasGlow bool) {
	if h.back() {
		return
	}
	xs := []int{h.ix() - 3, h.ix() + 1}
	if h.side() {
		xs = []int{h.ix() + 1}
	}
	for _, x := range xs {
		h.b.rect(x, y, 2, 2, hellInk)
		if hasGlow {
			h.b.set(x+boolI(h.side()), y, glow)
			h.b.set(x+1-boolI(h.side()), y+1, glow)
		}
	}
}

// eyes2: glowing slit eyes with a dark brow over them.
func (h *hellPen) glowEyes(y int, glow color.RGBA) {
	if h.back() {
		return
	}
	xs := []int{h.ix() - 3, h.ix() + 1}
	if h.side() {
		xs = []int{h.ix() + 1}
	}
	for i, x := range xs {
		h.b.rect(x, y, 2, 1, glow)
		h.b.set(x, y-1, hellInk) // the angry brow slants towards the nose
		h.b.set(x+1, y-1, hellInk)
		if i == 0 && !h.side() {
			h.b.set(x+2, y-1, hellInk)
		} else if !h.side() {
			h.b.set(x-1, y-1, hellInk)
		}
	}
}

// fangs: two white points under the mouth line.
func (h *hellPen) fangs(y int) {
	if h.back() {
		return
	}
	fx := h.faceX()
	if h.side() {
		h.b.set(fx, y, hx(0xf8f4ec))
		return
	}
	h.b.rect(fx-2, y-1, 4, 1, hx(0x3a0a10)) // the mouth
	h.b.set(fx-2, y, hx(0xf8f4ec))
	h.b.set(fx+1, y, hx(0xf8f4ec))
}

// horn: a curved horn on one side of the head (sg = -1 left, +1 right), n pixels tall.
func (h *hellPen) horn(sg, n int, col color.RGBA, sideways bool) {
	top := int(math.Floor(h.cy - h.ry))
	x := h.ix() + sg*3
	if h.side() {
		if sg < 0 {
			return
		}
		x = h.ix()
	} else if sg < 0 {
		x--
	}
	y := top + 1
	for i := 0; i < n; i++ {
		h.b.set(x, y, col)
		if i < n-1 {
			h.b.set(x-sg, y, shade(col, 0.85)) // two pixels thick at the base
		}
		if i == 0 && sideways {
			h.b.set(x+sg, y, col)
		}
		y--
		if i%2 == 1 || (sideways && i == 0) {
			x += sg
		}
	}
	h.b.set(x, y+1, hellBone)
}

// tail: a thin tail with an arrow tip behind the hip.
func (h *hellPen) tail(col color.RGBA) {
	hy := int(h.hipY)
	sg := 1
	x0 := int(h.cx) + 4
	if h.side() {
		sg, x0 = -1, int(h.cx)-3
	}
	pts := [][2]int{{0, -1}, {1, 0}, {2, 1}, {3, 2}, {3, 3}, {2, 4}}
	for _, pt := range pts {
		h.b.set(x0+sg*pt[0], hy+pt[1], col)
	}
	h.b.set(x0+sg*1, hy+5, col)
	h.b.set(x0+sg*2, hy+5, col)
	h.b.set(x0+sg*3, hy+5, col)
	h.b.set(x0+sg*2, hy+6, col)
}

func (h *hellPen) paint() {
	ix, ey := h.ix(), h.ey()
	top := int(math.Floor(h.cy - h.ry))
	switch h.kind {
	case hkSkeleton:
		h.skullFace(ey, hellInk)
		h.ribs()
	case hkDemon:
		bone := hx(0xe8d8b0)
		if h.variant == 3 {
			bone = hx(0x2a1a1a)
		}
		sideways := h.variant%2 == 1
		h.horn(-1, 5, bone, sideways)
		h.horn(1, 5, bone, sideways)
		h.glowEyes(ey, hellGlowY)
		h.fangs(ey + 3)
		h.tail(h.dark)
		if h.variant == 2 && !h.back() { // a pointed beard
			h.b.set(h.faceX(), ey+4, hellInk)
			h.b.set(h.faceX()-1, ey+4, hellInk)
		}
	case hkVampire:
		h.glowEyes(ey, hellGlowR)
		h.fangs(ey + 3)
		if !h.back() && h.vw != vSide { // the widow's peak and the tall collar
			h.b.set(ix, top+1, hx(0x121014))
		}
	case hkSuccubus:
		h.horn(-1, 3, hx(0x2a1030), false)
		h.horn(1, 3, hx(0x2a1030), false)
		h.glowEyes(ey, hx(0xffe040))
		if !h.back() {
			h.b.set(h.faceX()-1, ey+3, hx(0x8a0a2a)) // red lips
			h.b.set(h.faceX(), ey+3, hx(0x8a0a2a))
		}
		h.wings()
		h.tail(shade(h.skin, 0.6))
	case hkImp:
		h.horn(-1, 2, hx(0x2a1410), false)
		h.horn(1, 2, hx(0x2a1410), false)
		h.glowEyes(ey, hellGlowY)
		if !h.back() {
			h.b.set(h.faceX(), ey+3, hx(0x3a0a10))
			h.b.set(h.faceX(), ey+4, hellInk) // the goatee
			if !h.side() {
				h.b.set(ix-4, ey, h.skin) // the pointed ears
				h.b.set(ix-5, ey-1, h.skin)
				h.b.set(ix-6, ey-2, h.skin)
				h.b.set(ix+3, ey, h.skin)
				h.b.set(ix+4, ey-1, h.skin)
				h.b.set(ix+5, ey-2, h.skin)
			} else {
				h.b.set(ix-2, ey-1, h.skin)
				h.b.set(ix-3, ey-2, h.skin)
			}
		}
		h.tail(h.dark)
	case hkDeath:
		h.hood(ey)
	case hkSatan:
		h.paintSatan(ey)
	}
}

// skullFace: the bone face: sockets, a nose hole and a row of teeth (the head is already bone-coloured).
func (h *hellPen) skullFace(ey int, ink color.RGBA) {
	if h.back() {
		return
	}
	h.sockets(ey-1, color.RGBA{}, false)
	fx := h.faceX()
	h.b.set(fx, ey+1, ink) // the nose
	if h.side() {
		h.b.rect(fx, ey+3, 2, 1, hellBone)
		h.b.set(fx, ey+3, ink)
		return
	}
	for x := fx - 2; x <= fx+1; x++ { // the teeth
		col := hellBone
		if (x+fx)%2 == 0 {
			col = ink
		}
		h.b.set(x, ey+3, col)
	}
	h.b.rect(fx-2, ey+4, 4, 1, shade(hellBone, 0.8)) // the jaw
}

// ribs: dark lines over the chest (front) and the spine (back).
func (h *hellPen) ribs() {
	tw := bodyWidth(h.s.Body)
	ty := int(h.torsoY)
	if h.side() {
		for i := 0; i < 4; i++ {
			h.b.set(int(h.cx)-1+(i%2), ty+2+i*2, hellInk)
		}
		return
	}
	x0 := int(math.Floor(h.cx - float64(tw)/2))
	if h.back() {
		for y := ty + 1; y < ty+9; y += 2 {
			h.b.set(int(h.cx)-1, y, hellInk) // the spine
		}
		return
	}
	for i := 0; i < 3; i++ {
		y := ty + 2 + i*2
		h.b.rect(x0+1, y, tw-2, 1, hellInk)
	}
	h.b.set(int(h.cx)-1, ty+1, hellBone)
}

// wings: small bat wings behind the shoulders (front and back views); one in profile.
func (h *hellPen) wings() {
	col, rib := hx(0x3a1450), hx(0x6a2a80)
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
		for i := 0; i < 5; i++ { // the membrane fans out upwards
			h.b.rect(x+sg*i/1, ty-i-1, 1, i+3, col)
		}
		h.b.set(x+sg*4, ty-5, rib)
		h.b.set(x+sg*2, ty-3, rib)
	}
}

// hood: the Death's black hood round a bone-white skull.
func (h *hellPen) hood(ey int) {
	black, edge := hx(0x0e0c14), hx(0x2c2838)
	h.b.ellipse(h.cx, h.cy-0.2, h.rx+1.2, h.ry+1.0, black)
	h.b.ellipse(h.cx-1, h.cy-h.ry*0.5, h.rx*0.5, h.ry*0.25, edge)
	if h.back() {
		return
	}
	fx := float64(h.faceX())
	if h.side() {
		fx += 0.5
	}
	h.b.ellipse(fx+0.5, h.cy+0.8, 2.9, 3.3, hellBone)
	h.skullFace(ey, hellInk)
	for _, x := range []int{h.faceX() - 2, h.faceX() + 1} { // a dim red glow deep in the sockets
		if !h.side() || x > h.ix() {
			h.b.set(x+1, ey, hx(0xc02828))
		}
	}
}
