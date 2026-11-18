package main

import (
	"image/color"
	"math"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// ALIENS OF THE ESTACIÓN ESPACIAL (v1.7.0, point 16): most guests of the space station are aliens of many shapes and
// colours, original creatures in the style of the cartoon aliens (big domed heads, slit eyes, one eye, tentacles,
// antennae, eye stalks, a brain under glass, slime...). No character of any show: generic shapes only.
//
// HOW IT WORKS
//   - CharSpec.alien (chars.go) = (shape+1)<<4 | colour. genChar paints the body as usual (bald, big head) and then
//     genAlien repaints the head with its shape, eyes and appendages, in every view and animation; the lying and
//     sleeping frames are painted upright and turned, so the dead keep their alien head. Nothing per frame: the
//     CharSet caches its frames as always.
//   - alienShapes (15 shapes) x alienSkins (16 colours) x alienOutfits (uniforms with shoulder pads, suit and tie,
//     bare skin, robe and cape, lab coat, tourist, jumpsuit).
//   - venueGuestNamed (called where the guests are created, game.go and arrivals.go): at the station alienShare of
//     the ordinary guests come as aliens, and up to two of them per party are the named ones (alienStars). Own dice
//     (alienDice; never g.rng nor the shared rand of builtinChars); nobody is added, the alien replaces the random
//     guest (so every cap of cap.go stays as it was).
//   - alienTalk (jokes.go chatterLine): aliens often say an alien line instead of the normal chatter (own dice).
//   - the alien VIP of the station is in vipspace.go.
// ---------------------------------------------------------------------------

const (
	alienShare   = 0.72 // share of the plain guests of the station that are aliens (with the groups and performers: about 2/3)
	alienStarP   = 0.12 // chance that an alien guest is one of the named ones (while there are some left)
	alienTalkP   = 0.45 // chance that an alien says an alien line
	alienShapesN = 15
)

// alien head shapes
const (
	alDome    = iota // a huge domed head with veins and slit eyes
	alEgg            // a tall egg-shaped head, big round eyes
	alGrey           // a wide skull narrowing to the chin, black almond eyes
	alCyclops        // one huge eye, fangs and tentacles under the mouth
	alAntenna        // round head with two antennae
	alOctopus        // a bulb head and tentacles for a beard
	alTriEye         // three eyes in a row
	alSlime          // a blob of slime: the whole body is goo, eyes on stalks
	alReptile        // a spiky crest, slit eyes and a snout
	alInsect         // compound eyes, long feelers and mandibles
	alBrain          // the brain shows on top of the head
	alBowl           // a small alien inside a fish-bowl helmet
	alStalks         // a flat head with the eyes on stalks
	alJelly          // a jellyfish bell with little tentacles
	alHorns          // horns and glowing eyes
)

var alienShapeNames = [alienShapesN]string{"cabezon", "pepino", "gris", "ciclope", "antenas", "pulpo", "triojo", "baba",
	"reptil", "insecto", "cerebro", "pecera", "pedunculos", "medusa", "cuernos"}

// alienSkins: the colours of their skin (the low nibble of CharSpec.alien).
var alienSkins = [16]uint32{
	0x6ad04a, // green
	0xb8d8a0, // pale green
	0x3a9a4a, // dark green
	0x9ae040, // slime green
	0xf0a0c0, // pink
	0xd860c0, // magenta
	0xa8acb4, // grey
	0xd0d4d8, // pale grey
	0x5a9ae8, // blue
	0x50d0d0, // cyan
	0x9a6ad8, // purple
	0x6a48b0, // violet
	0xf0a040, // orange
	0xe8d850, // yellow
	0xd85a5a, // red
	0x40a890, // teal
}

// alienPrefSkins: the colours that suit each shape best (picked most of the time).
var alienPrefSkins = [alienShapesN][]int{
	{0, 2, 3}, {1, 0, 9}, {6, 7, 1}, {0, 3, 2}, {0, 9, 13}, {10, 5, 15}, {12, 14, 8}, {3, 0, 13},
	{2, 15, 0}, {13, 12, 2}, {4, 1, 7}, {0, 4, 10}, {8, 9, 5}, {9, 5, 11}, {14, 11, 5},
}

// alienPrefOutfit: the outfit that suits each shape (see alienOutfit), -1 = any.
var alienPrefOutfit = [alienShapesN]int{1, 0, 1, 2, 5, 3, 6, -1, 3, 6, 4, 0, 5, 2, -1}

func alienCode(shape, skin int) uint8 { return uint8((shape+1)<<4 | (skin & 15)) }

// alienOf: the shape and the skin of an alien spec (ok = false for anybody else).
func alienOf(s *CharSpec) (shape, skin int, ok bool) {
	if s == nil || s.alien == 0 {
		return 0, 0, false
	}
	return int(s.alien>>4) - 1, int(s.alien & 15), true
}

// isAlienCS: is this guest one of the aliens?
func isAlienCS(cs *CharSet) bool { return cs != nil && cs.Spec != nil && cs.Spec.alien != 0 }

// ---- the specs ----------------------------------------------------------------------------------------

// alienSpec: an ordinary alien guest, from its own dice.
func alienSpec(r *rand.Rand) CharSpec {
	shape := r.Intn(alienShapesN)
	skin := r.Intn(len(alienSkins))
	if r.Float64() < 0.7 {
		l := alienPrefSkins[shape]
		skin = l[r.Intn(len(l))]
	}
	outfit := r.Intn(alienOutfitsN)
	if p := alienPrefOutfit[shape]; p >= 0 && r.Float64() < 0.6 {
		outfit = p
	}
	return alienBuild(r, shape, skin, outfit)
}

const alienOutfitsN = 7

// alienBuild: the body of an alien (a plain guest made bald, big headed and dressed as an alien) and its code.
func alienBuild(r *rand.Rand, shape, skin, outfit int) CharSpec {
	s := genericSpec(r)
	s.Name, s.DisplayName = "", ""
	sk := hx(alienSkins[skin])
	s.Skin, s.Hair = sk, sk
	s.Hair2, s.Hat, s.Glasses, s.Beard = HairBald, HatNone, GlassNone, BeardNone
	s.Head, s.Eyes, s.Mask, s.MaskKind = HeadBig, EyesAlien, color.RGBA{}, 0
	s.Makeup, s.Censor, s.Face, s.Ride, s.Weapon = false, false, 0, 0, 0
	s.Cape, s.Bust, s.Hips = color.RGBA{}, 0, 0
	s.Carry, s.CarryCol = HoldNone, color.RGBA{}
	s.Body = []int{BodySlim, BodySlim, BodyNormal, BodySlim, BodyFat}[r.Intn(5)]
	if s.Stature < -2 {
		s.Stature = -2 // room above the head for the antennae and the domes
	}
	s.Bottom = BotPants
	switch outfit {
	case 0: // a space uniform with golden shoulder pads and white boots
		s.Top = TopUniform
		s.Shirt = hx(pick(r, []uint32{0x8a1a3a, 0x8a1a3a, 0x2a4a9a, 0xb8bcc8, 0x2a7a5a}))
		s.Shirt2, s.Accent = shade(s.Shirt, 0.8), hx(0xe8c040)
		s.Pants, s.Shoes = shade(s.Shirt, 0.7), hx(0xf0f0f4)
		if r.Intn(2) == 0 {
			s.Pants = sk // a short tunic over bare legs
		}
	case 1: // a suit and a tie
		s.Top = TopSuit
		s.Shirt = hx(pick(r, []uint32{0x3aa0b0, 0x2a2a3a, 0x6a3a9a, 0x4a5a7a}))
		s.Shirt2, s.Accent = hx(0xf4f4f8), hx(pick(r, []uint32{0xf08a3a, 0xd02828, 0xf0d040}))
		s.Pants, s.Shoes = s.Shirt, hx(0x1a1a22)
	case 2: // nothing but its skin (and a belt)
		s.Top, s.Shirt, s.Shirt2 = TopBare, sk, sk
		s.Bottom, s.Pants = BotTrunks, hx(pick(r, []uint32{0x3a3a48, 0xd8c040, 0x8a2a6a}))
		s.Shoes = shade(sk, 0.8)
	case 3: // a long robe with a cape
		s.Top = TopRobe
		s.Shirt = hx(pick(r, []uint32{0x3a1a4a, 0x1a1a24, 0x4a1a1a, 0x1a3a2a}))
		s.Shirt2, s.Accent = hx(0xe8c040), hx(0xe8c040)
		s.Cape = hx(pick(r, []uint32{0xa01828, 0x2a1a3a, 0x5a1a7a}))
		s.Pants, s.Shoes = s.Shirt, hx(0x14141a)
	case 4: // a lab coat
		s.Top, s.Shirt, s.Shirt2 = TopLong, hx(0xf2f2f4), hx(0xd8dce4)
		s.Pants, s.Shoes = hx(pick(r, []uint32{0x3a4a6a, 0x5a5a64})), hx(0x2a2a34)
		s.Carry = HoldPhone // its scanner
	case 5: // a tourist from far away
		s.Top = TopHawaiian
		s.Shirt, s.Shirt2 = hx(pick(r, []uint32{0xe05a4a, 0x40c0b0, 0xf0d040, 0x8a5ad0})), hx(0xf8f8f0)
		s.Pattern = 1
		s.Bottom, s.Pants, s.Shoes = BotShorts, hx(0xf0e0b0), shade(sk, 0.8)
		if r.Intn(2) == 0 {
			s.Carry = HoldCamera
		} else {
			s.Carry = HoldCup
		}
	default: // a one-piece jumpsuit
		s.Top = TopLong
		s.Shirt = hx(pick(r, []uint32{0xc0c4d0, 0xf08a20, 0x2a2a3a, 0x40a0e0}))
		s.Shirt2, s.Pants, s.Shoes = shade(s.Shirt, 0.85), s.Shirt, hx(0x3a3a48)
	}
	s.alien = alienCode(shape, skin)
	return s
}

// ---- the named aliens ----------------------------------------------------------------------------------

// alienStar: an alien with a name (invented: proper names, the same in Spanish and English).
type alienStar struct {
	name                string
	shape, skin, outfit int
	shirt, accent, cape uint32
	lines               [][2]string
}

var alienStars = []alienStar{
	{name: "Lord Plonx", shape: alBrain, skin: 0, outfit: 3, shirt: 0x3a1a5a, accent: 0xe8c040, cape: 0xa01828,
		lines: [][2]string{{"Mi cerebro es más grande que tu fiesta", "My brain is bigger than your party"},
			{"Inclinaos ante Lord Plonx. O bailad", "Bow before Lord Plonx. Or dance"},
			{"He conquistado tres planetas y una barra", "I conquered three planets and a bar"}}},
	{name: "Zixxa Quarb", shape: alStalks, skin: 5, outfit: 0, shirt: 0x2a4a9a, accent: 0xe8c040,
		lines: [][2]string{{"Zixxa Quarb, estrella de la Nebulosa", "Zixxa Quarb, star of the Nebula"},
			{"Mis ojos ven dos fiestas a la vez", "My eyes see two parties at once"},
			{"Firmo autógrafos con los tentáculos", "I sign autographs with my tentacles"}}},
}

func alienStarSpec(r *rand.Rand, st alienStar) CharSpec {
	s := alienBuild(r, st.shape, st.skin, st.outfit)
	s.Shirt, s.Accent = hx(st.shirt), hx(st.accent)
	s.Shirt2, s.Pants = shade(s.Shirt, 0.8), shade(s.Shirt, 0.7)
	if st.cape != 0 {
		s.Cape = hx(st.cape)
	}
	s.Body, s.Stature = BodyNormal, 0
	return s
}

// alienStarOf: the named alien a name belongs to (nil = none).
func alienStarOf(name string) *alienStar {
	for i := range alienStars {
		if alienStars[i].name == name {
			return &alienStars[i]
		}
	}
	return nil
}

// ---- the party's own dice -------------------------------------------------------------------------------

var (
	alienRng  *rand.Rand
	alienSeed int64 // tests: non-zero = deterministic
	alienLvl  *Level
	alienUsed map[string]bool // the named aliens already at this party
)

func alienDice() *rand.Rand {
	if alienRng == nil {
		sd := alienSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x5a11e2
		}
		alienRng = rand.New(rand.NewSource(sd))
	}
	return alienRng
}

// alienParty: is this the space station (campaign or random mode)?
func alienParty(def *LevelDef) bool { return stationParty(def) }

// venueGuestNamed: the guest of the party being created dressed for it (venuecrowd.go), or at the space station
// an alien (and now and then a named one). nil = the guest stays as the dice made him.
func (g *Game) venueGuestNamed(def *LevelDef) (*CharSet, string) {
	if !alienParty(def) {
		return g.venueGuestCS(def), ""
	}
	r := alienDice()
	roll, star, first := r.Float64(), r.Float64(), r.Intn(len(alienStars)) // always drawn: same dice, same crowd
	if roll >= alienShare {
		return nil, ""
	}
	if alienLvl != g.lvl || alienUsed == nil {
		alienLvl, alienUsed = g.lvl, map[string]bool{}
	}
	if star < alienStarP {
		for k := 0; k < len(alienStars); k++ {
			st := alienStars[(first+k)%len(alienStars)]
			if !alienUsed[st.name] {
				alienUsed[st.name] = true
				spec := alienStarSpec(r, st)
				return newCharSet(&spec), st.name
			}
		}
	}
	spec := alienSpec(r)
	return newCharSet(&spec), ""
}

// ---- what they say ------------------------------------------------------------------------------------

var alienLines = [][2]string{
	{"¡Zorp! Llevadme ante vuestro DJ", "Zorp! Take me to your DJ"},
	{"Venimos en son de fiesta", "We come in peace. And to party"},
	{"Mi platillo está aparcado en doble fila", "My saucer is double-parked"},
	{"Tengo tres corazones y los tres bailan", "I have three hearts and all three dance"},
	{"¡Blip blop! (significa «otra ronda»)", "Blip blop! (it means «another round»)"},
	{"En mi planeta esto sería una boda", "On my planet this would be a wedding"},
	{"No me sondees, que tengo cosquillas", "Do not probe me, I am ticklish"},
	{"Vuestra música es primitiva. ¡Me encanta!", "Your music is primitive. I love it!"},
	{"He abducido la bandeja de canapés", "I abducted the tray of snacks"},
	{"¿Un selfie con el humano? ¡Qué exótico!", "A selfie with the human? So exotic!"},
	{"Mis antenas captan muy buen rollo", "My antennae pick up great vibes"},
	{"El ponche terrícola sabe a combustible", "Earthling punch tastes like fuel"},
	{"Nos llevamos al DJ. Es broma. O no", "We are taking the DJ. Kidding. Or not"},
	{"Mi madre dijo: no hables con humanos", "Mom said: never talk to humans"},
	{"Este baile en mi galaxia es ilegal", "This dance is illegal in my galaxy"},
	{"Me han multado en el anillo de Saturno", "I got a ticket on the ring of Saturn"},
	{"Gluk gluk. Perdón, era mi estómago", "Gluk gluk. Sorry, that was my stomach"},
	{"¿Por qué solo tenéis dos ojos? Qué raro", "Why do you only have two eyes? Weird"},
	{"Traigo regalos: un meteorito pequeñito", "I brought gifts: a tiny meteorite"},
	{"Cuidado, que mi baba es ácida", "Careful, my slime is acidic"},
	{"Os observamos desde hace siglos. Bailáis mal", "We have watched you for ages. Bad dancing"},
	{"¡Saludos, terrícolas! ¿Hay barra libre?", "Greetings, earthlings! Open bar?"},
}

var alienTalkLast string

// alienTalk: an alien line for an alien guest (own dice), or "" to keep the normal chatter.
func (g *Game) alienTalk(gu *Guest) string {
	if gu == nil || !isAlienCS(gu.cs) {
		return ""
	}
	r := alienDice()
	if r.Float64() >= alienTalkP {
		return ""
	}
	lines := alienLines
	if st := alienStarOf(gu.name); st != nil && r.Intn(2) == 0 {
		lines = st.lines
	}
	for try := 0; try < 4; try++ {
		l := lines[r.Intn(len(lines))][0]
		if l != alienTalkLast {
			alienTalkLast = l
			return l
		}
	}
	return ""
}

func init() {
	add := func(ls [][2]string) {
		for _, l := range ls {
			if _, ok := langDataEN[l[0]]; !ok {
				langDataEN[l[0]] = l[1]
			}
		}
	}
	add(alienLines)
	for _, st := range alienStars {
		add(st.lines)
	}
}

// ---- painting -------------------------------------------------------------------------------------------

// alienHeadGeom: the centre and radii of the head exactly as genChar places it (HeadBig) for this pose.
func alienHeadGeom(s *CharSpec, vw int, p Pose) (cx, cy, rx, ry, torsoTop float64) {
	p = opPose(s, p)
	bob := math.Round(p.Bob)
	if p.Sit {
		bob = math.Max(bob, 3)
	}
	hipY := 26 + float64(s.Stature) + bob
	torsoTop = hipY - 10
	shiftX, dip := 0.0, 0.0
	if vw == vSide {
		shiftX = p.Lean * 0.7
	} else {
		dip = math.Abs(p.Lean) * 0.3
	}
	torsoTop += dip * 0.5
	sway := p.Sway * 0.7
	rx, ry = 3.8, 4.0
	cx = float64(charCX) + 0.5 + sway + shiftX
	if vw == vSide {
		cx += p.HeadZ * 0.7
		rx *= 0.92
	}
	cy = torsoTop + 0.8 - ry + math.Abs(p.HeadZ)*0.25
	return
}

// genAlien: the body drawn by genChar, then the alien head over it.
func genAlien(s *CharSpec, vw int, p Pose) *pixBuf {
	plain := *s
	plain.alien = 0
	b := genChar(&plain, vw, p)
	shape, skin, _ := alienOf(s)
	if shape < 0 || shape >= alienShapesN {
		return b
	}
	cx, cy, rx, ry, top := alienHeadGeom(s, vw, p)
	a := &alienPen{b: b, vw: vw, cx: cx, cy: cy, rx: rx, ry: ry, f: p.F, open: p.Open,
		skin: hx(alienSkins[skin]), s: s, torsoTop: top}
	a.dark, a.light = shade(a.skin, 0.72), shade(a.skin, 1.25)
	a.paint(shape)
	return b
}

type alienPen struct {
	b                 *pixBuf
	s                 *CharSpec
	vw, f             int
	open              bool
	cx, cy, rx, ry    float64
	torsoTop          float64
	skin, dark, light color.RGBA
}

func (a *alienPen) ix() int    { return int(math.Floor(a.cx)) }
func (a *alienPen) ey() int    { return int(math.Floor(a.cy + 0.4)) }
func (a *alienPen) side() bool { return a.vw == vSide }
func (a *alienPen) back() bool { return a.vw == vBack }

// face: the x of the face's centre (in profile the face looks to the right).
func (a *alienPen) faceX() int {
	if a.side() {
		return a.ix() + 2
	}
	return a.ix()
}

// head: the skin of the head as an ellipse (cy moved by dy), with a lit top and a darker chin.
func (a *alienPen) head(dy, rx, ry float64) {
	if a.side() {
		rx *= 0.92
	}
	cy := a.cy + dy
	a.b.ellipse(a.cx, cy, rx, ry, a.skin)
	a.b.ellipse(a.cx-rx*0.3, cy-ry*0.45, rx*0.35, ry*0.22, a.light)
	for x := int(math.Floor(a.cx - rx)); x <= int(math.Ceil(a.cx+rx)); x++ {
		y := int(math.Floor(cy + ry - 0.5))
		if a.b.get(x, y).A != 0 {
			a.b.set(x, y, a.dark)
		}
	}
}

// eyes: a pair of eyes (kind: 0 slit, 1 round white, 2 black almond, 3 small black, 4 red glow, 5 compound).
func (a *alienPen) eyes(kind, y, gap int) {
	if a.back() {
		return
	}
	xs := []int{a.ix() - gap - 1, a.ix() + gap}
	if a.side() {
		xs = []int{a.ix() + 1}
	}
	for _, x := range xs {
		switch kind {
		case 0: // yellow slit eyes with a black slit
			a.b.rect(x, y, 2, 2, hx(0xd8f060))
			a.b.set(x+1, y-1, hx(0xd8f060))
			a.b.rect(x, y, 1, 2, hx(0x101010))
		case 1: // big round white eyes, a little pupil
			a.b.rect(x, y-1, 2, 3, hx(0xf8f8f8))
			a.b.set(x+(a.f%2), y, hx(0x101018))
		case 2: // black almond eyes with a shine
			a.b.rect(x-boolI(x < a.ix() && !a.side()), y, 3, 2, hx(0x14101c))
			if x < a.ix() && !a.side() { // the outer corner goes up
				a.b.set(x-1, y-1, hx(0x14101c))
			} else {
				a.b.set(x+2, y-1, hx(0x14101c))
			}
			a.b.set(x, y, hx(0x9a7ad8))
		case 3: // small black dots
			a.b.set(x, y, hx(0x101018))
			a.b.set(x+1, y, hx(0x101018))
		case 4: // glowing red
			a.b.rect(x, y, 2, 1, hx(0xff4030))
			a.b.set(x, y, hx(0xffd040))
		case 5: // compound eyes: big red ovals with facets
			a.b.rect(x-1, y-1, 3, 3, hx(0xc02030))
			a.b.set(x, y-1, hx(0xff8070))
			a.b.set(x-1, y+1, hx(0x801020))
		}
	}
}

// mouth: a small dark mouth (open while talking).
func (a *alienPen) mouth(y, w int) {
	if a.back() {
		return
	}
	x := a.faceX() - w/2
	if a.side() {
		x, w = a.ix()+2, minI(w, 2)
	}
	a.b.rect(x, y, w, 1, hx(0x3a1020))
	if a.open {
		a.b.rect(x, y+1, w, 1, hx(0x6a1a2a))
	}
}

// antenna: a stalk from (x,y) going up h pixels and leaning dx, with a ball on top.
func (a *alienPen) antenna(x, y, h, dx int, ball color.RGBA) {
	for i := 0; i < h; i++ {
		a.b.set(x+dx*i/maxI(h-1, 1), y-i, a.dark)
	}
	tx, ty := x+dx, y-h
	a.b.rect(tx, ty, 2, 2, ball)
	a.b.set(tx, ty, shade(ball, 1.3))
}

// tentacles: n tentacles hanging from y, l pixels long, waving with the frame.
func (a *alienPen) tentacles(y, n, l int, col color.RGBA) {
	x0 := a.faceX() - (n - 1)
	if a.side() {
		x0 = a.ix() + 1
		n = minI(n, 2)
	}
	for k := 0; k < n; k++ {
		x := x0 + 2*k
		for i := 0; i < l; i++ {
			w := 0
			if i >= l-2 && (k+a.f)%2 == 0 {
				w = 1 - 2*(k%2)
			}
			a.b.set(x+w, y+i, col)
		}
		a.b.set(x, y+l-1, shade(col, 0.8))
	}
}

func (a *alienPen) paint(shape int) {
	ix, ey := a.ix(), a.ey()
	top := int(math.Floor(a.cy - a.ry))
	switch shape {
	case alDome:
		a.head(-2.5, 5.4, 6.2)
		for _, v := range [][2]int{{-2, -7}, {-1, -6}, {1, -8}, {2, -7}, {3, -6}, {-3, -4}, {-4, -3}, {4, -4}} { // the veins
			a.b.set(ix+v[0], ey+v[1], a.light)
		}
		a.eyes(0, ey, 1)
		a.mouth(ey+3, 2)
	case alEgg:
		a.head(-2.5, 3.6, 6.4)
		a.eyes(1, ey, 1)
		a.mouth(ey+3, 1)
	case alGrey:
		a.head(-1.5, 4.8, 4.4)
		for y := ey + 1; y <= ey+4; y++ { // the narrow chin
			w := maxI(1, 4-(y-ey))
			if a.side() {
				a.b.rect(ix-1, y, w+1, 1, a.skin)
			} else {
				a.b.rect(ix-w+1, y, 2*w-1, 1, a.skin)
			}
		}
		a.eyes(2, ey-1, 1)
		a.mouth(ey+3, 1)
	case alCyclops:
		a.head(-1, 4.4, 4.8)
		if !a.back() {
			ex := float64(a.faceX()) + 0.5
			a.b.ellipse(ex, a.cy-1, 2.2, 2.0, hx(0xf8f8f0))
			a.b.rect(a.faceX()-1+a.f%2, ey-2, 2, 2, hx(0x1a1020))
			a.b.set(a.faceX()-1, ey+2, hx(0xf8f8f0)) // fangs
			a.b.set(a.faceX()+1, ey+2, hx(0xf8f8f0))
			a.tentacles(ey+3, 3, 3, a.dark)
		}
	case alAntenna:
		a.head(-1, 4.2, 4.6)
		ball := hx([]uint32{0xf060a0, 0xf0e040, 0x60f0f0}[int(a.s.alien)%3])
		if a.side() {
			a.antenna(ix, top-1, 4, 1, ball)
		} else {
			a.antenna(ix-2, top-1, 4, -2, ball)
			a.antenna(ix+2, top-1, 4, 2, ball)
		}
		a.eyes(2, ey-1, 1)
		a.mouth(ey+3, 3)
	case alOctopus:
		a.head(-2, 4.6, 5.2)
		a.eyes(3, ey-1, 1)
		if !a.back() {
			a.tentacles(ey+2, 4, 5, a.dark)
		}
	case alTriEye:
		a.head(-1, 4.6, 4.6)
		if !a.back() {
			xs := []int{ix - 3, ix, ix + 3}
			if a.side() {
				xs = []int{ix + 1, ix + 3}
			}
			for _, x := range xs {
				a.b.rect(x, ey-2, 1, 2, hx(0xf8f8f0))
				a.b.set(x, ey-1, hx(0x101018))
			}
		}
		a.mouth(ey+2, 3)
	case alSlime:
		a.slimeBody()
		a.head(-0.5, 4.8, 4.6)
		// the eyes on two short stalks
		if a.side() {
			a.antenna(ix+1, top, 3, 1, hx(0xf8f8f0))
		} else {
			a.antenna(ix-2, top, 3, -1, hx(0xf8f8f0))
			a.antenna(ix+2, top, 3, 1, hx(0xf8f8f0))
			if !a.back() {
				a.b.set(ix-3, top-3, hx(0x101018))
				a.b.set(ix+3, top-3, hx(0x101018))
			}
		}
		a.mouth(ey+1, 5)
	case alReptile:
		a.head(-1, 4.0, 4.6)
		crest := shade(a.skin, 0.6)
		if a.s.Accent.A != 0 && a.s.Top == TopRobe {
			crest = hx(0xd04030)
		}
		for k := -2; k <= 2; k++ { // the spiky crest
			h := 2 + (k+2)%2
			x := ix + k*2
			if a.side() {
				x = ix - 1 + k
			}
			a.b.rect(x, top-h+1, 1, h, crest)
		}
		a.eyes(0, ey-1, 1)
		if !a.back() { // the snout
			a.b.rect(a.faceX()-2, ey+2, 5, 2, a.light)
			a.b.set(a.faceX()-1, ey+2, a.dark)
			a.b.set(a.faceX()+1, ey+2, a.dark)
		}
	case alInsect:
		a.head(-1, 4.0, 4.2)
		feeler := hx(0x2a2a20)
		if a.side() {
			a.b.line(ix, top, ix+3, top-5, feeler)
		} else {
			a.b.line(ix-1, top, ix-4, top-5, feeler)
			a.b.line(ix+1, top, ix+4, top-5, feeler)
			a.b.set(ix-5, top-5, feeler)
			a.b.set(ix+5, top-5, feeler)
		}
		a.eyes(5, ey-1, 2)
		if !a.back() { // the mandibles
			a.b.set(a.faceX()-1, ey+3, hx(0x5a3a1a))
			a.b.set(a.faceX()+1, ey+3, hx(0x5a3a1a))
			a.b.set(a.faceX()-2, ey+2, hx(0x5a3a1a))
			a.b.set(a.faceX()+2, ey+2, hx(0x5a3a1a))
		}
	case alBrain:
		a.head(0, 4.0, 3.8)
		brain, brainD := hx(0xf0a0b8), hx(0xc06a88)
		a.b.ellipse(a.cx, a.cy-3.5, 4.8, 3.8, brain)
		for _, v := range [][2]int{{-3, -5}, {-2, -6}, {0, -5}, {1, -6}, {2, -4}, {-1, -3}, {3, -5}, {0, -7}} {
			a.b.set(ix+v[0], ey+v[1], brainD)
		}
		a.eyes(1, ey+1, 1)
		a.mouth(ey+3, 2)
	case alBowl:
		glass, rim := hx(0xb8e0f0), hx(0xe8f8ff)
		bcx, bcy := a.cx, a.cy-1
		a.b.ellipse(bcx, bcy, 5.6, 5.6, glass)
		a.b.ellipse(a.cx, a.cy, 3.0, 3.2, a.skin)
		if !a.back() {
			a.b.set(a.faceX()-1, ey, hx(0x101018))
			a.b.set(a.faceX()+1, ey, hx(0x101018))
		}
		for k := 0; k < 32; k++ { // the rim of the bowl
			t := float64(k) / 32 * 2 * math.Pi
			a.b.set(int(math.Floor(bcx+5.2*math.Cos(t))), int(math.Floor(bcy+5.2*math.Sin(t))), rim)
		}
		a.b.set(int(bcx)-3, int(bcy)-3, hx(0xffffff)) // shine
		a.b.set(int(bcx)-2, int(bcy)-4, hx(0xffffff))
		a.b.rect(int(bcx)-3, int(bcy)+5, 7, 1, hx(0x8a90a0)) // the collar
	case alStalks:
		a.head(0.5, 4.6, 3.6)
		if a.side() {
			a.antenna(ix+1, top+1, 5, 1, hx(0xf8f8f0))
		} else {
			a.antenna(ix-2, top+1, 5, -2, hx(0xf8f8f0))
			a.antenna(ix+2, top+1, 5, 2, hx(0xf8f8f0))
			if !a.back() {
				a.b.set(ix-4+a.f%2, top-4, hx(0x101018))
				a.b.set(ix+4+a.f%2, top-4, hx(0x101018))
			}
		}
		a.mouth(ey+2, 5)
	case alJelly:
		a.head(-2, 5.2, 4.4)
		for _, v := range [][2]int{{-2, -4}, {2, -5}, {0, -3}} { // the glowing spots
			a.b.set(ix+v[0], ey+v[1], shade(a.skin, 1.5))
		}
		cb := int(math.Floor(a.cy + 2.2))
		for x := ix - 4; x <= ix+4; x += 2 { // the frill of little tentacles
			l := 2 + (x+a.f)%2
			a.b.rect(x, cb, 1, l, a.dark)
		}
		a.eyes(3, ey-2, 1)
	case alHorns:
		a.head(-1, 4.0, 4.6)
		bone := hx(0xf0e2c0)
		for _, sg := range []int{-1, 1} {
			if a.side() && sg < 0 {
				continue
			}
			x := ix + sg*3
			if a.side() {
				x = ix
			}
			a.b.set(x, top+1, bone)
			a.b.set(x+sg, top, bone)
			a.b.set(x+sg, top-1, bone)
			a.b.set(x+2*sg, top-2, bone)
		}
		a.eyes(4, ey-1, 1)
		if !a.back() {
			a.b.set(a.faceX()-1, ey+2, hx(0xf8f8f0))
			a.b.set(a.faceX()+1, ey+2, hx(0xf8f8f0))
		}
	}
	if a.s.Top == TopUniform && !a.side() { // golden shoulder pads
		tw := bodyWidth(a.s.Body)
		y := int(math.Floor(a.torsoTop + 1))
		l := int(math.Floor(a.cx - float64(tw)/2 - 1))
		a.b.rect(l, y, 2, 1, a.s.Accent)
		a.b.rect(l+tw, y, 2, 1, a.s.Accent)
	}
}

// slimeBody: the slime alien is a blob of goo from the neck down: every pixel of the body takes the slime colour,
// its edge darker and a few shiny drops.
func (a *alienPen) slimeBody() {
	b := a.b
	y0 := int(math.Floor(a.cy + a.ry))
	goo, gooD, gooL := a.skin, shade(a.skin, 0.7), shade(a.skin, 1.3)
	solid := func(x, y int) bool { return b.get(x, y).A != 0 }
	type px struct{ x, y int }
	var edge []px
	for y := y0; y < b.h; y++ {
		for x := 0; x < b.w; x++ {
			if !solid(x, y) {
				continue
			}
			if !solid(x-1, y) || !solid(x+1, y) || !solid(x, y+1) {
				edge = append(edge, px{x, y})
				continue
			}
			c := goo
			if (x*7+y*3+a.f)%11 == 0 {
				c = gooL
			}
			b.set(x, y, c)
		}
	}
	for _, p := range edge {
		b.set(p.x, p.y, gooD)
	}
}
