package game

import "fmt"

// -skatedemo N: scripted scenes of the robbed boards for the captures (debug flag, progress frozen like every flag).
// 1 two kids with their boards, 2 their boards on the floor (one killed, one stunned), 3 riding, 4 a trick in the air,
// 5 a ram, 6 police on electric scooters.
var skateDemo int

type skateDemoState struct {
	lvl  *Level
	t0   float64
	done map[string]bool
	kids []*Guest
}

var skDemo skateDemoState

func (g *Game) skateDemoStep(dt float64) {
	if skDemo.lvl != g.lvl {
		skDemo = skateDemoState{lvl: g.lvl, t0: g.time, done: map[string]bool{}}
	}
	t := g.time - skDemo.t0
	p := g.p
	once := func(k string, at float64) bool {
		if t >= at && !skDemo.done[k] {
			skDemo.done[k] = true
			return true
		}
		return false
	}
	if skateDemo >= 3 {
		g.dbg.skateAlways = true
		if skateDemo != 5 && skateDemo != 6 && t < 1.0 { // facing the camera sideways (p1) and front (p2) so the boards can be seen
			g.first().dir = DirRight
			if g.p2 != nil {
				g.p2.dir = DirDown
			}
		}
	}
	switch skateDemo {
	case 1, 2:
		if once("kids", 0.2) {
			a := g.addKid("diego", Vec{p.pos.X + 30, p.pos.Y + 4})
			b := g.addKid("sam_sam", Vec{p.pos.X - 30, p.pos.Y + 6})
			for _, k := range []*Guest{a, b} {
				if k != nil {
					k.state, k.timer, k.path = gIdle, 99, nil
				}
			}
			skDemo.kids = []*Guest{a, b}
			p.dir = DirRight
		}
		if skateDemo == 2 && once("hit", 0.6) && len(skDemo.kids) == 2 {
			g.killGuest(skDemo.kids[0], true)
			skDemo.kids[1].vipStun = 3
		}
		for _, k := range skDemo.kids {
			if k != nil && !k.out() && k.vipStun <= 0 {
				k.path, k.state, k.timer = nil, gIdle, 99
			}
		}
	case 4:
		if once("ollie", 0.3) {
			for _, pl := range g.players() {
				g.skateTrick(pl, g.skateRider(pl))
			}
		}
		if once("spin", 0.55) {
			for _, pl := range g.players() {
				g.skateTrick(pl, g.skateRider(pl))
			}
		}
	case 7, 8, 9, 10, 11: // 7 kickflip, 8 backflip, 9 manual, 10 the blow, 11 grind
		for _, pl := range g.players() {
			r := g.skateRider(pl)
			switch skateDemo {
			case 7, 8:
				if once("ollie", 0.1) {
					g.skateTrickPick(pl, r, false)
				}
				if once("flip", 0.3) {
					if skateDemo == 8 {
						r.rot.run = 3 // the backflip
					}
					g.skateTrickPick(pl, r, true)
				}
			case 9:
				if once("manual", 0.2) {
					pl.moving = true
					g.skateTrickPick(pl, r, true)
				}
			case 10:
				if once("kid", 0.1) {
					if gu := g.addKidAt("cesar", Vec{pl.pos.X + 22, pl.pos.Y}); gu != nil {
						g.kidToPlain(gu)
						gu.state, gu.timer, gu.path = gIdle, 99, nil
					}
				}
				if once("hit", 0.5) {
					g.skateAttack(pl)
				}
			case 11:
				if once("grind", 0.2) {
					pl.moving = true
					g.lvl.Props = append(g.lvl.Props, &Prop{Name: "bench", K: propKinds["bench"], X: pl.pos.X, Y: pl.pos.Y + 4, Foot: Rect{pl.pos.X - 10, pl.pos.Y - 4, 20, 8}, Sort: pl.pos.Y + 4})
					g.skateTrickPick(pl, r, false)
				}
			}
		}
	case 12: // one trick held half way (PH_SKTRICK = its number, PH_SKPROG = percent), to look at it
		for _, pl := range g.players() {
			r := g.skateRider(pl)
			id := envInt("PH_SKTRICK", stOllie)
			if id <= stNone || id >= stCount {
				return
			}
			if once(fmt.Sprintf("t%d", pl.idx), 0.1) {
				r.hintT = 0
				g.skateDoTrick(pl, r, id)
			}
			r.msgT = 1
			r.trick, r.trickD, r.trickT = id, 1, 1-float64(envInt("PH_SKPROG", 35))/100
			switch id {
			case stPogo, stManual, stNoseManual:
				r.manualT, r.manualK = 0.5, id
			case stGrind, st5050, stBoardslide, stTailslide, stNosegrind:
				r.grindT, r.grindK = 0.5, id
			default:
				r.airDur, r.airE, r.airT = 1, 0.5, 0.5
			}
		}
	case 5:
		if once("guest", 0.1) {
			for i, pl := range g.players() {
				gu := g.addKidAt("cesar", Vec{pl.pos.X + 40, pl.pos.Y + float64(i)*0})
				if gu != nil {
					g.kidToPlain(gu)
					gu.state, gu.timer, gu.path = gIdle, 99, nil
					skDemo.kids = append(skDemo.kids, gu)
				}
			}
		}
		if t > 0.3 && t < 1.2 {
			for _, pl := range g.players() {
				r := g.skateRider(pl)
				pl.dir, pl.moving = DirRight, true
				r.v = skateBaseSpeed
				pl.pos.X += skateBaseSpeed * paceK * dt
			}
			for _, k := range skDemo.kids {
				if !k.out() && k.vipStun <= 0 {
					k.path, k.state, k.timer = nil, gIdle, 99
				}
			}
		} else {
			for _, pl := range g.players() {
				pl.moving = false
			}
		}
	case 6:
		if once("cops", 0.2) {
			for i := 0; i < 3; i++ {
				c := &Cop{pos: Vec{p.pos.X + 52 + float64(i)*30, p.pos.Y + float64(i-1)*22}, dir: DirLeft, state: cChase, maxChase: 99, onSceneT: 1, lastSeen: p.pos}
				g.cops = append(g.cops, c)
			}
		}
		for _, c := range g.cops {
			if c.state == cChase {
				c.state, c.chaseT, c.lost, c.dir = cChase, 0, 0, DirLeft
				c.path = nil
			}
		}
	}
}
