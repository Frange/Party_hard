package game

// ---------------------------------------------------------------------------
// The GOLD SUIT is really put on (2026-11-12, owner: "coger el traje estando esposado: sigues con esposas y no
// cambia la ropa"). Picking it up (putOnSuit, vip.go) changes the clothes of the player while it lasts and, as a
// change of look, it takes the handcuffs mark off him exactly like the disguise does (useDisguise, items.go): he is
// no longer the suspect and, when nobody else is wanted, the case is closed. The 8 s in which nobody sees him are
// unchanged.
//
// v1.4.1 (owner: "con otro traje/skin puesto, coger el traje no hace nada"): the suit used to be painted over a COPY
// of what he wore, name included. A character worn from the wardrobe (a famous skin) is drawn by its own artist
// (genChar dispatches by name: the sponge, the heroes, the turtles, the beans...) or by an edited drawing
// (overrideCharSet, by name too), so the gold colours were ignored and nothing changed on screen. Now the suit is
// built on the plain protagonist (playerSpec, never an edited drawing) keeping only his person (skin, hair, build),
// so it REPLACES whatever he wore; the witnesses still on their way to warn about him forget it (otherwise their
// report put the cuffs back a moment later) and the metal detector mark goes too. When the suit ends (updateSuit)
// his own look comes back untouched (suitUndress); a new party builds a new player, so nothing is lost either.
// ---------------------------------------------------------------------------

// suitWear: what the player wore before the gold suit (prev) and the suit set itself (cs), to know whether he still
// wears it when it ends (a disguise or the prison suit put on meanwhile wins).
type suitWear struct {
	prev, cs *CharSet
}

// suitGoldLook: the gold dinner suit (the same colours as the "Traje dorado de gala" of the shop).
func suitGoldLook(s *CharSpec) {
	s.Top, s.Shirt, s.Shirt2, s.Pants, s.Accent = TopSuit, hx(0xd8b040), hx(0xf4e8a0), hx(0xd8b040), hx(0xa01020)
}

// suitSpecFrom: the gold suit on the plain protagonist, keeping the person of `from` (skin, hair, build), never his
// name (a named character has its own drawing that ignores the clothes) nor what he wore (hat, mask, cape, ride...).
func suitSpecFrom(from *CharSpec) CharSpec {
	sp := playerSpec()
	if from != nil && from.Skin.A != 0 {
		sp.Skin = from.Skin
		if from.Hair.A != 0 {
			sp.Hair = from.Hair
		}
		sp.Hair2, sp.Beard, sp.Female, sp.Bust, sp.Hips = from.Hair2, from.Beard, from.Female, from.Bust, from.Hips
		if from.Body != BodyRobot {
			sp.Body = from.Body
		}
		sp.Stature = from.Stature
	}
	suitGoldLook(&sp)
	sp.noOverride = true // never an edited drawing: the suit must show
	return sp
}

// suitDress: p wears the gold suit (new clothes over whatever he wore) and loses the handcuffs mark like with a
// disguise; the witnesses about to report him forget it.
func (g *Game) suitDress(p *Player) {
	if p == nil {
		return
	}
	var from *CharSpec
	if p.cs != nil && p.cs.Spec != nil && p.cs.Spec.Skin.A != 0 && p.cs.rig == nil {
		from = p.cs.Spec
	}
	sp := suitSpecFrom(from)
	if p.suit.cs == nil || p.cs != p.suit.cs { // a second suit keeps the look of the first one to give back
		p.suit.prev = p.cs
	}
	p.cs = newCharSet(&sp)
	p.suit.cs = p.cs
	g.suitForgetWitnesses(p)
	if run := md; run != nil && run.target == p {
		run.markUntil = 0 // the metal detector mark goes with the change of look (metaldet.go)
	}
	if !g.isSuspectP(p) {
		return
	}
	old := g.p
	g.p = p
	defer func() { g.p = old }()
	p.disguised = true
	p.jail.sus = false // the cuffs mark leaves him (two players, twojail.go)
	if g.disguiseClosesCase() {
		g.closeCase()
	}
}

// suitForgetWitnesses: whoever saw p kill and has not warned yet loses him (nobody recognises him in the suit).
func (g *Game) suitForgetWitnesses(p *Player) {
	for _, gu := range g.guests {
		if g.witnessPending(gu, p) {
			gu.sawKiller, gu.sawP = false, nil
		}
	}
}

// suitUndress: the suit is over: p gets back what he wore, unless something else dressed him meanwhile.
func (g *Game) suitUndress(p *Player) {
	if p == nil {
		return
	}
	if p.suit.cs != nil && p.cs == p.suit.cs && p.suit.prev != nil {
		p.cs = p.suit.prev
	}
	p.suit = suitWear{}
}
