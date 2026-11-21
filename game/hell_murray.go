package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// MURREY IN EL INFIERNO (v1.9.1): the talking skull of the endings (fin_murray.go) watches the fight from a rock in the bottom right
// corner, clear of the HUD (counter top left, Satan's bar top centre, trophy box top right, hint bar and messages at the bottom
// centre) and of the screen edge, and comments the key moments with ONE short bubble at a time (<= 48 letters, on the screen for its
// reading time: readtime.go): when the party starts, when the last guest dies and Satan stands up, at the first blow of Satan (the
// skeleton), at half of Satan's life, at his last blow, and with a friendly taunt when the player dies (the defeat screen).
// It is only a drawing: it never touches the hitboxes, the damage or the life of anybody, and it is not drawn in the final animation.
// ---------------------------------------------------------------------------

// the moments (keys of hellMur.said)
const (
	hmStart = iota
	hmRise
	hmSkeleton
	hmHalf
	hmLast
	hmMoments
)

var hellMurLines = [hmMoments][2]string{
	hmStart:    {"Tranquilo, yo miro desde la grada.", "Relax, I'm watching from the stands."},
	hmRise:     {"¿Todos muertos? Ahora viene el jefe.", "Everyone dead? Now comes the boss."},
	hmSkeleton: {"¡Esqueleto! Te sienta mejor que el traje.", "A skeleton! Suits you better than the suit."},
	hmHalf:     {"¡Mitad de vida! Se le nota el sudor.", "Half his life! You can see him sweat."},
	hmLast:     {"¡Un solo golpe más! No tiembles ahora.", "One more blow! Don't shake now."},
}

// the taunts of the defeat screen, in turns (one per death of the session)
var hellMurDeath = [][2]string{
	{"Auch. Eso me dolió hasta a mí.", "Ouch. Even I felt that one."},
	{"Tranquilo: el Infierno no se va a ninguna parte.", "Relax: Hell isn't going anywhere."},
	{"¿Otra vez? Me encanta tu constancia.", "Again? I love your persistence."},
	{"Satán te manda un saludo. Con cariño.", "Satan sends his regards. With love."},
}

var hellDeathN int // deaths in hell this session: rotates the taunts

func init() {
	for _, l := range hellMurLines {
		langDataEN[l[0]] = l[1]
	}
	for _, l := range hellMurDeath {
		langDataEN[l[0]] = l[1]
	}
}

// hellMurAll: every phrase (tests).
func hellMurAll() [][2]string {
	return append(append([][2]string{}, hellMurLines[:]...), hellMurDeath...)
}

type hellMur struct {
	text    [2]string // the line on screen ("" none)
	t, dur  float64
	said    [hmMoments]bool
	pend    [2]string // a line waiting for the one on screen to end (at most one)
	deathAt float64   // the defeat screen: when his taunt began (0 = not yet)
}

// hellMurDur: how long a bubble stays: the reading time, and always the typing plus a second.
func hellMurDur(s [2]string) float64 {
	return math.Max(readNeed(s[0]), finTypeLen(s[0])+1.2) + 0.5
}

func (m *hellMur) say(s [2]string) {
	if m.text[0] == "" {
		m.text, m.t, m.dur = s, 0, hellMurDur(s)
		return
	}
	m.pend = s // (one at a time: it comes out when the one on screen ends)
}

// hellMurreyTick: every frame of the party of hell (updateHell).
func (g *Game) hellMurreyTick(dt float64) {
	h := g.hell
	m := &h.mur
	if h.phase >= hpDying { // Satan dying and the final animation: nothing else is said
		*m = hellMur{said: m.said}
		return
	}
	if m.text[0] != "" {
		if m.t += dt; m.t >= m.dur {
			m.text = [2]string{}
			if m.pend[0] != "" {
				p := m.pend
				m.pend = [2]string{}
				m.say(p)
			}
		}
	}
	fire := func(k int, on bool) {
		if on && !m.said[k] {
			m.said[k] = true
			m.say(hellMurLines[k])
		}
	}
	fire(hmStart, h.phase == hpSeated && h.t > 4)
	fire(hmRise, h.phase == hpRise)
	fire(hmSkeleton, h.hits >= 1)
	fire(hmHalf, h.phase == hpFight && h.hp <= hellSatanHP/2)
	fire(hmLast, h.phase == hpFight && h.hp == 1)
}

// hellMurreyLoseTick: every frame of the defeat screen after dying in hell: his taunt (once).
func (g *Game) hellMurreyLoseTick() {
	h := g.hell
	if h == nil || !g.isHell() || h.mur.deathAt != 0 || g.time-g.endAt < 0.6 {
		return
	}
	h.mur = hellMur{deathAt: g.time}
	t := hellMurDeath[hellDeathN%len(hellMurDeath)]
	hellDeathN++
	h.mur.text, h.mur.t, h.mur.dur = t, 0, 1e9 // it stays while the screen does
}

// The place: a rock in the bottom right corner. The bubble is above-left of him; everything inside 16 px of the edge.
const (
	hellMurFootX, hellMurFootY = 898.0, 520.0
	hellMurScale               = 2.0
	hellMurBubR                = 928.0 // the right edge of the bubble's paper
	hellMurBubBottom           = 474.0 // the bottom of the paper (the tail hangs under it)
	hellMurBubScale            = 1.0
	hellMurWrap                = 232.0 // widest line of text in pixels
)

// hellMurBubRect: the paper of a bubble for these lines.
func (g *Game) hellMurBubRect(lines []string) (bx, by, bw, bh float64) {
	w := 0.0
	for _, l := range lines {
		w = math.Max(w, g.textW(l, hellMurBubScale))
	}
	bw = math.Ceil(w) + 2*8
	bh = float64(len(lines))*14 + 2*8 - 2
	return hellMurBubR - bw, hellMurBubBottom - bh, bw, bh
}

// hellMurLines: the bubble's text wrapped.
func (g *Game) hellMurWrap(s string) []string {
	return wrapBubble(tr(s), hellMurWrap, func(x string) float64 { return g.textW(x, hellMurBubScale) }, 3)
}

// drawHellMurrey: the rock, Murrey and the bubble (when he talks).
func (g *Game) drawHellMurrey(dst *ebiten.Image) {
	h := g.hell
	if h == nil || h.mur.text[0] == "" || g.as == nil || h.phase >= hpDying {
		return
	}
	imgs := g.as.props["murray"]
	if len(imgs) == 0 {
		return
	}
	m := &h.mur
	lines := g.hellMurWrap(m.text[0])
	vis, open := finTypeAt(m.t, joinSpace(lines))
	// the rock
	fillRect(dst, hellMurFootX-40, hellMurFootY-10, 80, 12, rgb(0x2a1a1c))
	fillRect(dst, hellMurFootX-34, hellMurFootY-16, 68, 8, rgb(0x4a2e30))
	fillRect(dst, hellMurFootX-34, hellMurFootY-16, 68, 2, rgb(0x6a4648))
	fr := finMurrayFrame(imgs[0], 0)
	if open && len(imgs) >= 3 {
		fr = finMurrayFrame(imgs[2], 2)
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(hellMurScale, hellMurScale) // the sprite looks left: towards the arena
	op.GeoM.Translate(math.Round(hellMurFootX-fr.ox*hellMurScale), math.Round(hellMurFootY-14-fr.oy*hellMurScale))
	dst.DrawImage(fr.img, op)
	bx, by, bw, bh := g.hellMurBubRect(lines)
	ink, paper := rgb(0x0a0a0c), rgb(0xf6f2e6)
	fillRect(dst, bx-2, by-2, bw+4, bh+4, ink)
	fillRect(dst, bx, by, bw, bh, paper)
	for r := 0.0; r < 8; r++ { // the tail, down towards his head
		x0 := hellMurFootX - 10 - math.Floor(r/2)
		wd := 8 - r
		fillRect(dst, x0-2, by+bh+r, wd+4, 1, ink)
		fillRect(dst, x0, by+bh+r, wd, 1, paper)
	}
	rest := vis
	for i, l := range lines {
		rs := []rune(l)
		n := minI(rest, len(rs))
		rest -= n + 1
		if n <= 0 {
			break
		}
		g.drawInkText(dst, string(rs[:n]), bx+8, by+7+float64(i)*14, ink, hellMurBubScale)
	}
}
