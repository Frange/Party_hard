package game

import (
	"fmt"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// RECORDS (v1.9.1, area A): the best streak of kills of the whole career, and the best score and streak of each party.
//
// Where it is saved (Progress.Stats, no new field: an old save simply has none of these keys = 0):
//   - "best_streak"           the best RACHA (streak.go) ever, over every party.
//   - "best_streak_<icon>"    the best RACHA in that party (icon = the stable key of the party, as the medals use).
//   - "best_score_<icon>"     the best final score of that party played with ONE player.
//   - "best_score2_<icon>"    ...and with TWO players (their points add up: not comparable with the 1P ones).
//   - "rec_first_<icon>"      1 once Murrey has celebrated the first time the score of that party was beaten.
//
// When it pops up (a small pill from the top, like the trophies; records_toast.go, with its own jingle):
//   - STREAK: the first time in a party that a streak reaches recMinStreak (5) kills AND beats the best saved. Only once per
//     party (the streak keeps growing and keeps saving, but it does not pop up again). The first streaks below 5 never
//     pop up (they are trivial). If it does not beat the career record but beats the record of THIS party (and that was
//     already above 0), the pill says "in this party".
//   - SCORE: when a party is WON with more points than the saved best, and that best was already above 0. The very first
//     score of a party is saved silently (there is nothing to beat yet: "first mark" would be noise).
//   - MURREY: the first time the score of a party is beaten (rec_first_ unset), a short line of Murrey goes with the pill.
// Nothing here counts for trophies or medals. Never in EL INFIERNO, in STEALTH or in a RETO DE HOY.
// ---------------------------------------------------------------------------

const (
	recMinStreak = 5 // a streak below this never pops up
	recStreakKey = "best_streak"
)

// recState: the pop-ups waiting / on screen and the memory of the party in course (a new party resets it).
type recState struct {
	lvl         *Level
	lastTime    float64
	streakShown bool
	q           []recToast
}

// recToast: one pop-up (texts already translated, numbers written).
type recToast struct {
	head, sub, murrey string
	t, life           float64
}

// recDice: the dice of Murrey's lines. Its own (never g.rng: the party must not change); tests fix recSeed.
var (
	recDiceR *rand.Rand
	recSeed  int64
)

func recDice() *rand.Rand {
	if recDiceR == nil {
		s := recSeed
		if s == 0 {
			s = time.Now().UnixNano()
		}
		recDiceR = rand.New(rand.NewSource(s))
	}
	return recDiceR
}

func recScoreKey(icon string, two bool) string {
	if two {
		return "best_score2_" + icon
	}
	return "best_score_" + icon
}
func recStreakLvKey(icon string) string { return "best_streak_" + icon }
func recFirstKey(icon string) string    { return "rec_first_" + icon }

// recIconOfIdx: the key of party idx (a party of the list or the secret island); "" for anything else.
func recIconOfIdx(idx int) string {
	if idx < 0 || idx >= len(levelDefs) {
		return ""
	}
	if idx == specialJurassic || (idx < campaignN && !campaignRetired(idx)) {
		return levelDefs[idx].Icon
	}
	return ""
}

// recIcon: the key of the party in course ("" when it keeps no records: hell, STEALTH, a RETO DE HOY, nothing loaded).
func (g *Game) recIcon() string {
	if g.lvl == nil || g.isHell() || g.stealth || g.dc != nil {
		return ""
	}
	return recIconOfIdx(g.levelIdx)
}

// levelRecords: the best score (in the mode now chosen: 1 or 2 players) and the best streak of party idx; 0 = none yet.
func (g *Game) levelRecords(idx int) (score, streak int) {
	icon := recIconOfIdx(idx)
	if icon == "" {
		return 0, 0
	}
	st := g.progress.Stats
	return st[recScoreKey(icon, twoPlayerMode)], st[recStreakLvKey(icon)]
}

// recSync: a new party (another Level, or the clock went back) forgets what the last one had shown.
func (g *Game) recSync() {
	r := &g.rec
	if r.lvl != g.lvl || g.time < r.lastTime {
		r.lvl, r.streakShown = g.lvl, false
	}
	r.lastTime = g.time
}

func (g *Game) recPush(t recToast) {
	if t.life <= 0 {
		t.life = recToastLife
	}
	g.rec.q = append(g.rec.q, t)
	g.recSfx()
}

// recStreakKill: the streak of player i just grew (streakKill, streak.go). It saves the records and, at most once per party,
// announces the first record beaten with a streak of recMinStreak or more.
func (g *Game) recStreakKill(i int) {
	if i < 0 || i > 1 {
		return
	}
	n := g.run.streakN[i]
	icon := g.recIcon()
	if n <= 0 || icon == "" {
		return
	}
	g.recSync()
	st := g.progress.Stats
	prevG, prevL := st[recStreakKey], st[recStreakLvKey(icon)]
	g.statMax(recStreakKey, n)
	g.statMax(recStreakLvKey(icon), n)
	if n < recMinStreak || g.rec.streakShown {
		return
	}
	switch {
	case n > prevG:
		g.rec.streakShown = true
		sub := fmt.Sprintf(tr("%d bajas seguidas"), n)
		if prevG > 0 {
			sub = fmt.Sprintf(tr("%d bajas seguidas · antes: %d"), n, prevG)
		}
		g.recPush(recToast{head: tr("¡RÉCORD DE RACHA!"), sub: sub})
	case n > prevL && prevL > 0:
		g.rec.streakShown = true
		g.recPush(recToast{head: tr("¡RÉCORD DE RACHA!"), sub: fmt.Sprintf(tr("%d seguidas en esta fiesta · antes: %d"), n, prevL)})
	}
	if g.rec.streakShown {
		saveProgress(g.progress)
	}
}

// recWin: the party was won (completeLevel, after finishScore: g.points is the final score). Saves the best score of the party
// and, if it beat a previous one, announces it (and Murrey celebrates the first time).
func (g *Game) recWin() {
	icon := g.recIcon()
	if icon == "" || g.points <= 0 {
		return
	}
	key := recScoreKey(icon, g.is2P())
	prev := g.progress.Stats[key]
	if g.points <= prev {
		return
	}
	g.statMax(key, g.points)
	if prev <= 0 { // the first score of this party: saved, nothing to announce
		return
	}
	t := recToast{head: tr("¡NUEVO MEJOR MARCADOR!"), sub: fmt.Sprintf(tr("%d puntos · antes: %d"), g.points, prev)}
	if g.progress.Stats[recFirstKey(icon)] == 0 {
		g.statMax(recFirstKey(icon), 1)
		t.murrey = recMurreyLine()
		t.life = recToastLife + 1.5
	}
	g.recPush(t)
	saveProgress(g.progress)
}

// recMurreyLine: one of Murrey's lines for the first record of a party (translated).
func recMurreyLine() string {
	l := recMurreyLines[recDice().Intn(len(recMurreyLines))]
	return tr(l[0])
}
