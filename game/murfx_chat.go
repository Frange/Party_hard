package game

import (
	"os"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// MURREY BY YOUR PROGRESS (area C, C1 C2 C3). The fixed Murrey of the menu (menu_murray.go) keeps chatting with his own quips, and
// now and then (murfxCtxChance) swaps one for a line that depends on the REAL save:
//   - the trophies you have, the % completed, the parties still missing, the Cloudy Island pending / won;
//   - the mode of the menu (bronze: distrustful, silver: starts to respect you, gold: respectful);
//   - a HINT for a trophy you still miss (his own words, murfxHintID / murfxHintTxt; any other trophy: its "how" when it is short,
//     else its name);
//   - the time away: Progress.Stats["last_played_unix"] is the last time the menu was open (kept every murfxStampEvery seconds and
//     when you leave); coming back after a day or more he greets you once. An old save has no key: no greeting.
// When you leave from the main menu (SALIR) with him in the room, he says a short goodbye for murfxByeSecs before the game closes.
// ---------------------------------------------------------------------------

const (
	murfxLastKey    = "last_played_unix"
	murfxStampEvery = 30.0 // seconds of menu between two stamps of the clock
	murfxByeSecs    = 1.4  // the goodbye stays this long before the program closes (<= 1.5)
	murfxCtxChance  = 60   // percent of the quips that come from the progress
	murfxShortHow   = 34   // a trophy without his own hint shows its "how" when it has at most this many letters
)

// murfxChatForce: debug (PH_MURFX_CHAT=trophies|percent|missing|island|tier|hint|away1|away7|bye): the chat starts with that line (captures).
var murfxChatForce = os.Getenv("PH_MURFX_CHAT")

// murfxNow: the clock (a test replaces it).
var murfxNow = func() int64 { return time.Now().Unix() }

// pickLang: the pair in the language of the screen.
func pickLang(p [2]string) string {
	if uiLang == "en" && p[1] != "" {
		return p[1]
	}
	return p[0]
}

// murfxFill replaces the {KEY} holes of a pair (both languages).
func murfxFill(p [2]string, kv ...string) [2]string {
	for i := 0; i+1 < len(kv); i += 2 {
		p[0] = strings.ReplaceAll(p[0], kv[i], kv[i+1])
		p[1] = strings.ReplaceAll(p[1], kv[i], kv[i+1])
	}
	return p
}

// murfxAwayBand: how long since the last time (0 none, else 1, 3, 7 or 30 days). prev <= 0 (an old save) or a clock that went back: 0.
func murfxAwayBand(prev, now int64) int {
	if prev <= 0 || now <= prev {
		return 0
	}
	switch d := (now - prev) / 86400; {
	case d >= 30:
		return 30
	case d >= 7:
		return 7
	case d >= 3:
		return 3
	case d >= 1:
		return 1
	}
	return 0
}

// murfxRnd: the next number of his own dice (a counter generator; never touches the game's dice).
func (c *murreyChatSt) murfxRnd(n int) int {
	if c.seed == 0 {
		c.seed = uint32(time.Now().UnixNano()) | 1
	}
	c.seed = c.seed*1664525 + 1013904223
	if n <= 1 {
		return 0
	}
	return int(c.seed>>16) % n
}

// murfxPick: one pair of a table.
func (c *murreyChatSt) murfxPick(tb [][2]string) [2]string {
	if len(tb) == 0 {
		return [2]string{}
	}
	return tb[c.murfxRnd(len(tb))]
}

// murfxMenuTick keeps the clock of the last time played: the first call reads the old value (the time away), then it writes the
// present every murfxStampEvery seconds of menu. Only in memory (the next save of the game writes it).
func (g *Game) murfxMenuTick(dt float64) {
	c := &g.murChat
	if murfxChatForce != "" {
		g.murfxForceChat()
	}
	if !c.stamped {
		c.stamped = true
		c.prev = int64(g.progress.Stats[murfxLastKey])
		g.murfxStamp()
		return
	}
	if c.stampT += dt; c.stampT >= murfxStampEvery {
		c.stampT = 0
		g.murfxStamp()
	}
}

// murfxStamp writes now as the last time played (a frozen save never reaches the disk: saveProgress ignores it).
func (g *Game) murfxStamp() {
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	g.progress.Stats[murfxLastKey] = int(murfxNow())
}

// murfxTrophyHints: id -> his hint.
func murfxTrophyHints() map[string][2]string {
	m := make(map[string][2]string, len(murfxHintID))
	for i, id := range murfxHintID {
		if i < len(murfxHintTxt) {
			m[id] = murfxHintTxt[i]
		}
	}
	return m
}

// murfxPendingTrophies: the trophies you still miss: the ones that count; the optional 2-player ones only when nothing else is missing.
func (g *Game) murfxPendingTrophies() []Trophy {
	var main, opt []Trophy
	for _, t := range trophyList {
		if g.trophyDone(t) {
			continue
		}
		if t.optional() {
			opt = append(opt, t)
		} else {
			main = append(main, t)
		}
	}
	if len(main) > 0 {
		return main
	}
	return opt
}

// murfxHintOf: what he says about a missing trophy: his own hint; else its "how" when it is short; else its name.
func murfxHintOf(t Trophy) [2]string {
	if h, ok := murfxTrophyHints()[t.id]; ok {
		return h
	}
	if len([]rune(t.how)) <= murfxShortHow {
		if en, ok := langDataEN[t.how]; ok && len([]rune(en)) <= murfxShortHow {
			return [2]string{t.how, en}
		}
	}
	return murfxHintGenericFor(t)
}

// murfxHintGenericFor builds the generic hint with each language's own name of the trophy; a long name goes alone (it must fit his bubble).
func murfxHintGenericFor(t Trophy) [2]string {
	en := t.name
	if e, ok := langDataEN[t.name]; ok {
		en = e
	}
	h := murfxFill(murfxHintGeneric, "{NAME}", t.name)
	h[1] = strings.ReplaceAll(murfxHintGeneric[1], "{NAME}", en)
	if len([]rune(h[0])) > murfxShortHow {
		h[0] = t.name
	}
	if len([]rune(h[1])) > murfxShortHow {
		h[1] = en
	}
	return h
}

// murfxCtxLines: the lines that depend on the save, by kind (a kind with nothing to say is left out).
func (g *Game) murfxCtxLines() map[string][2]string {
	c := &g.murChat
	out := map[string][2]string{}
	if n := g.trophyCount(); n > 0 {
		out["trophies"] = murfxFill(c.murfxPick(murfxTrophies), "{N}", itoa(n), "{T}", itoa(trophyMainTotal()))
	}
	if p := complPercent(g.complParts()); p > 0 {
		out["percent"] = murfxFill(c.murfxPick(murfxPercent), "{P}", itoa(p))
	}
	if miss := campaignShown() - g.careerLevelsDone(); miss > 0 {
		out["missing"] = murfxFill(c.murfxPick(murfxMissing), "{N}", itoa(miss))
	}
	if g.islandWon() {
		out["island"] = c.murfxPick(murfxIslandWon)
	} else {
		out["island"] = c.murfxPick(murfxIslandPending)
	}
	switch g.menuTier() {
	case tierBronze:
		out["tier"] = c.murfxPick(murfxBronze)
	case tierSilver:
		out["tier"] = c.murfxPick(murfxSilver)
	case tierGold:
		out["tier"] = c.murfxPick(murfxGold)
	}
	if pend := g.murfxPendingTrophies(); len(pend) > 0 {
		out["hint"] = murfxHintOf(pend[c.murfxRnd(len(pend))])
	}
	return out
}

// murfxCtxOrder: the kinds in the order they are tried (the hint twice: it is the useful one).
var murfxCtxOrder = []string{"trophies", "hint", "percent", "tier", "missing", "hint", "island"}

// murfxPickChat chooses what he says now: a quip of the progress (murfxCtxChance %) or none (the base quip stays).
func (g *Game) murfxPickChat() {
	c := &g.murChat
	c.has = false
	if c.murfxRnd(100) >= murfxCtxChance {
		return
	}
	lines := g.murfxCtxLines()
	var kinds []string
	for _, k := range murfxCtxOrder {
		if _, ok := lines[k]; ok && k != c.lastKind {
			kinds = append(kinds, k)
		}
	}
	if len(kinds) == 0 {
		return
	}
	k := kinds[c.murfxRnd(len(kinds))]
	c.cur, c.has, c.lastKind = lines[k], true, k
}

// murfxGreet: the first quip after coming back to the menu after a day or more away (once per session).
func (g *Game) murfxGreet() bool {
	c := &g.murChat
	var tb [][2]string
	switch murfxAwayBand(c.prev, murfxNow()) {
	case 1:
		tb = murfxAway1
	case 3:
		tb = murfxAway3
	case 7:
		tb = murfxAway7
	case 30:
		tb = murfxAway30
	default:
		return false
	}
	c.cur, c.has, c.lastKind = c.murfxPick(tb), true, "away"
	return true
}

// murreyChatText: the text of his bubble now, in the language of the screen.
func (g *Game) murreyChatText() string { return pickLang(g.murreyChatNow()) }

// ---- C3: the goodbye --------------------------------------------------------------------------------------------------

// murfxByeLines: every goodbye that fits the mode now.
func (g *Game) murfxByeLines() [][2]string {
	out := append([][2]string(nil), murfxBye...)
	switch g.menuTier() {
	case tierBronze:
		out = append(out, murfxByeBronze...)
	case tierSilver:
		out = append(out, murfxByeSilver...)
	case tierGold:
		out = append(out, murfxByeGold...)
	}
	return out
}

// murfxQuitStart: SALIR was chosen in the main menu. With Murrey in the room he says goodbye first (true: the game stays open a moment).
func (g *Game) murfxQuitStart() bool {
	c := &g.murChat
	if c.bye || !g.murrayIconShown() || g.murray.phase != murrayIdle {
		return false
	}
	g.murfxStamp()
	saveProgress(g.progress)
	c.cur, c.has, c.bye, c.byeT = c.murfxPick(g.murfxByeLines()), true, true, 0
	return true
}

// murfxQuitTick runs the goodbye: freeze = the menu is frozen this frame, quit = the program closes now.
func (g *Game) murfxQuitTick(dt float64) (freeze, quit bool) {
	c := &g.murChat
	if !c.bye {
		return false, false
	}
	if c.byeT += dt; c.byeT >= murfxByeSecs {
		return true, true
	}
	return true, false
}

// murfxForceChat: the capture hook (murfxChatForce).
func (g *Game) murfxForceChat() {
	c := &g.murChat
	switch murfxChatForce {
	case "bye":
		if g.tick == 40 {
			g.murfxQuitStart()
		}
		return
	case "away1", "away7":
		if !c.forced {
			c.forced, c.greeted = true, true
			c.prev = murfxNow() - 86400*map[string]int64{"away1": 1, "away7": 8}[murfxChatForce]
			g.murfxGreet()
		}
		return
	}
	if !c.forced {
		c.forced, c.greeted = true, true
		if strings.HasPrefix(murfxChatForce, "idx:") { // a sample line of every table, numbers filled in: PH_MURFX_CHAT=idx:12
			all := murfxSampleLines()
			if n := envInt("PH_MURFX_IDX", 0); len(all) > 0 {
				c.cur, c.has = all[n%len(all)], true
			}
			return
		}
		if l, ok := g.murfxCtxLines()[murfxChatForce]; ok {
			c.cur, c.has = l, true
		}
	}
}

// murfxSampleLines: every line that can reach the menu bubble (the progress, the hints, the greetings, the goodbyes) with numbers in
// the holes; the tests measure them and the captures can show any (PH_MURFX_CHAT=idx:, PH_MURFX_IDX=n).
func murfxSampleLines() [][2]string {
	var out [][2]string
	for _, tb := range [][][2]string{murfxTrophies, murfxPercent, murfxMissing, murfxIslandPending, murfxIslandWon, murfxBronze, murfxSilver,
		murfxGold, murfxAway1, murfxAway3, murfxAway7, murfxAway30, murfxBye, murfxByeBronze, murfxByeSilver, murfxByeGold, murfxHintTxt} {
		for _, p := range tb {
			out = append(out, murfxFill(p, "{N}", "88", "{T}", "88", "{P}", "99"))
		}
	}
	return append(out, murfxFill(murfxHintGeneric, "{NAME}", "El ejército toma la calle"))
}
