package game

// ---------------------------------------------------------------------------
// RETIRED PARTIES (v1.4.0, user: "quitar las pantallas CINE y DISCOTECA"; v1.7.0: also the PARQUE DE ATRACCIONES,
// kind/icon "funfair", index 8). The DISCOTECA (kind "club", icon "disco",
// index 9) and the CINE (kind "cinema", icon "cinema", index 13) are no longer played, but they are NOT removed from
// campaignLevels: every index, every "won_N" stat, every editor key (cNN_icon) and every album/medal entry of a save
// stays exactly where it was, so no save of the testers breaks and nothing has to be renumbered. They are only:
//   - hidden from the party list (the list shows "slots": the parties that are played, numbered 1..campaignShown(),
//     in the order of campaignOrder since v1.7.0; Progress.Unlocked counts open ROWS since CampaignRev 7);
//   - skipped by the unlock chain (unlockNext, migrateRev4: a frontier that sat on one moves to the next party);
//   - skipped when the next party is started (campaignNext) and by the interludes (they go by slot: after the 5th,
//     10th and 15th party of the list);
//   - left out of the counts (careerLevelsDone, campaignShown) and of the random mode and the RETO DE HOY.
// The 70s disco (DISCO SETENTERA, icon "disco70") is NOT retired. A custom background set (assets_game.go) replaces the
// campaign wholesale and retires nothing (campaignCustom).
// ---------------------------------------------------------------------------

// campaignCustom: the levels on disk replaced the built-in campaign (rebuildLevels).
var campaignCustom bool

// campaignLen: the campaign parties (campaignN once the levels are built; the list itself before that).
func campaignLen() int {
	if campaignN > 0 {
		return campaignN
	}
	return len(campaignLevels)
}

// campaignRetired: campaign party i is retired (kept for the saves, never played).
func campaignRetired(i int) bool {
	return !campaignCustom && i >= 0 && i < len(campaignLevels) && campaignLevels[i].retired
}

// campaignSlots: the campaign indices the party list shows, in order (campaignOrder, v1.7.0; a custom campaign keeps
// its own order). A party that is played but missing from campaignOrder goes at the end, before the space station.
func campaignSlots() []int {
	n := campaignLen()
	if campaignCustom {
		out := make([]int, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, i)
		}
		return out
	}
	out := make([]int, 0, n)
	used := make([]bool, n)
	for _, icon := range campaignOrder {
		if i := campaignIdx(icon); i >= 0 && i < n && !used[i] && !campaignRetired(i) {
			out, used[i] = append(out, i), true
		}
	}
	st := campaignIdx("station")
	for i := 0; i < n; i++ { // a played party missing from campaignOrder: before the station (never lost)
		if !used[i] && !campaignRetired(i) && i != st {
			at := len(out)
			if at > 0 && out[at-1] == st {
				at--
			}
			out = append(out[:at], append([]int{i}, out[at:]...)...)
			used[i] = true
		}
	}
	if st >= 0 && st < n && !used[st] && !campaignRetired(st) {
		out = append(out, st)
	}
	return out
}

// campaignShown: how many campaign parties are played (the list, the counts "x/N").
func campaignShown() int {
	n := 0
	for i := 0; i < campaignLen(); i++ {
		if !campaignRetired(i) {
			n++
		}
	}
	return n
}

// campaignSlotOf: the position (0 based) of campaign party idx in the list, -1 if it is retired or not a campaign party.
func campaignSlotOf(idx int) int {
	if idx < 0 || idx >= campaignLen() || campaignRetired(idx) {
		return -1
	}
	for s, i := range campaignSlots() {
		if i == idx {
			return s
		}
	}
	return -1
}

// campaignAtSlot: the campaign index shown at list position s, -1 if there is none.
func campaignAtSlot(s int) int {
	sl := campaignSlots()
	if s < 0 || s >= len(sl) {
		return -1
	}
	return sl[s]
}

// campaignNext: the party that follows idx in the list (campaignOrder; the retired ones are not in it). After the last
// row (the space station) it is campaignLen(); past the campaign (random mode) it is idx+1. A retired party started by
// hand (-level N) goes on to the next index that is played.
func campaignNext(idx int) int {
	if s := campaignSlotOf(idx); s >= 0 {
		if n := campaignAtSlot(s + 1); n >= 0 {
			return n
		}
		return campaignLen()
	}
	n := idx + 1
	for n < campaignLen() && campaignRetired(n) {
		n++
	}
	return n
}

// campaignFrontier: Unlocked (CampaignRev 7: how many rows of the list are open) clamped to the list.
func campaignFrontier(u int) int {
	return clampI(u, 1, maxI(campaignShown(), 1))
}

// campaignNumber: the number a campaign party shows ("N ITALIA", the newspaper): its position in the list, 1 based.
func campaignNumber(idx int) int {
	if s := campaignSlotOf(idx); s >= 0 {
		return s + 1
	}
	return idx + 1
}

// campaignMenuSel: the list row of the newest open party (where CONTINUAR puts the cursor).
func (g *Game) campaignMenuSel() int {
	return clampI(campaignFrontier(g.progress.Unlocked)-1, 0, maxI(campaignShown()-1, 0))
}

// retiredParties: the indices of the retired campaign parties.
func retiredParties() []int {
	var out []int
	for i, e := range campaignLevels {
		if e.retired {
			out = append(out, i)
		}
	}
	return out
}
