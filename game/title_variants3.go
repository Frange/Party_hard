package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Titles 24..30 (v1.9.201). Same method as title_variants2.go: backdrop + actors on a layer that is cleared over the logo and
// the subtitle.

// ---- 24: pizza -------------------------------------------------------------------------------------------------------

var titleBgPizza = tkBgNight(0x241008, 0x4a2010, 500, 0x301810, false, true)

func titleFgPizza(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		cx := 150.0
		tkLedge(o, true, false)
		const per = 1.5
		n := int(math.Floor((t - 0.4) / per))
		s := math.Mod(math.Max(t-0.4, 0), per) / per
		toss := t > 0.4 && t < 5.9
		up := s < 0.15 || s > 0.85
		arm := 0.5
		if toss && up {
			arm = 2.3
		}
		f := tkFig{x: cx, y: 314, aL: -arm, aR: arm, lL: -0.15, lR: 0.15, shirt: tkWhite, pants: rgb(0x303050)}
		tkDraw(o, f)
		hx, hy := f.head()
		tkR(o, hx-9, hy-22, 18, 14, tkWhite) // the chef hat
		tkD(o, hx-6, hy-24, 7, tkWhite)
		tkD(o, hx+6, hy-24, 7, tkWhite)
		tkD(o, hx, hy-28, 8, tkWhite)
		tkR(o, hx-6, hy+3, 12, 3, rgb(0x201820)) // moustache
		// the dough in the air, with more on it every toss
		dx, dy, ry := cx, 296.0, 6.0
		if toss {
			dy = 298 - 4*150*s*(1-s)
			ry = 3 + 9*math.Abs(math.Sin(s*15))
			if s < 0.1 || s > 0.9 {
				ry = 6
			}
		} else {
			dy, ry = 290, 8
		}
		st := clampI(n, 0, 3)
		if !toss {
			st = 3
		}
		tkE(o, dx, dy, 36, ry, rgb(0xe8c880))
		if st >= 1 {
			tkE(o, dx, dy, 30, math.Max(2, ry-3), rgb(0xd03020))
		}
		if st >= 2 {
			tkE(o, dx, dy, 26, math.Max(1, ry-4), rgb(0xf0c040))
			for k := 0; k < 3+st; k++ {
				tkD(o, dx-18+float64(k)*7, dy+math.Sin(float64(k)*2)*math.Max(1, ry-6), 3, rgb(0xb02020))
			}
		}
		if !toss && t >= 5.9 { // steam
			for k := 0; k < 3; k++ {
				m := math.Mod(t*25+float64(k)*14, 42)
				tkD(o, dx-14+float64(k)*14+math.Sin(t*3+float64(k))*3, dy-10-m, 4, fadeC(0xd0c8e0, 0.5*(1-m/42)))
			}
		}
		// the delivery scooter crosses the floor
		if t > 2.5 && t < 7.6 {
			x := lerp(-90, 1050, (t-2.5)/5.1)
			bob := math.Round(1.5 * math.Sin(t*30))
			tkD(o, x-24, 510, 12, rgb(0x201820))
			tkD(o, x+24, 510, 12, rgb(0x201820))
			tkD(o, x-24, 510, 5, rgb(0x8a86a0))
			tkD(o, x+24, 510, 5, rgb(0x8a86a0))
			tkR(o, x-26, 484+bob, 56, 14, rgb(0xe03040))
			tkR(o, x+14, 466+bob, 4, 22, rgb(0x8a86a0))
			tkR(o, x-44, 460+bob, 26, 24, rgb(0xe8c880)) // the box
			tkR(o, x-44, 460+bob, 26, 4, rgb(0xc09850))
			tkDraw(o, tkFig{x: x - 2, y: 476 + bob, ang: 0.15, aL: 2.2, aR: 2.2, lL: 1.1, lR: 1.3, shirt: rgb(0x40a0e0), pants: rgb(0x303050), hat: 0xffd030})
		}
	})
}

// ---- 25: the crowd ---------------------------------------------------------------------------------------------------

var titleBgCrowd = tkBgNight(0x060616, 0x1a1040, 600, 0, false, false)

func titleFgCrowd(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		in := smooth01((t - 0.2) / 0.6)
		for k := 0; k < 2; k++ { // the stage lamps sweep
			ox := 30.0 + float64(k)*900
			ex := 150 + float64(k)*660 + math.Sin(t*1.3+float64(k)*2)*110
			titleLine(o, ox, 0, ex, 326, 18, fadeC(titleRainbow[(k*3)%6], 0.10*in))
			titleLine(o, ox, 0, ex, 326, 6, fadeC(titleRainbow[(k*3)%6], 0.22*in))
			tkD(o, ox, 8, 10, rgb(0xf0e8c0))
		}
		for j := 0; j < 8; j++ { // the flashes of the cameras
			u := t - (0.9 + float64(j)*0.83)
			if u < 0 || u > 0.35 {
				continue
			}
			fx, fy := 60+thf(j, 1)*840, 440+thf(j, 2)*34
			l := 26 * (1 - u/0.35)
			tkR(o, fx-l, fy-1, 2*l, 3, fadeC(0xfff8d0, 1-u/0.35))
			tkR(o, fx-1, fy-l, 3, 2*l, fadeC(0xfff8d0, 1-u/0.35))
			tkD(o, fx, fy, 6*(1-u/0.35), rgb(0xffffff))
		}
		for r := 1; r >= 0; r-- {
			for i := 0; i < 23; i++ {
				x := float64(i)*44 + float64(r)*22 + thf(i, r)*10
				y := 494 + float64(r)*26 + 3*math.Sin(t*4+float64(i)*0.7+float64(r))
				sh := rgb(0x0c0a1c)
				if r == 1 {
					sh = rgb(0x060510)
				}
				if thf(i, 4+r) > 0.45 { // an arm up, with a lighter or a phone
					sway := 6 * math.Sin(t*3+float64(i))
					tkL(o, x+9, y+10, x+13+sway, y-28, 5, sh)
					if thf(i, 9+r) > 0.5 {
						tkE(o, x+13+sway, y-38-math.Sin(t*17+float64(i)), 3, 6, rgb(0xff9030))
						tkE(o, x+13+sway, y-36, 1, 3, rgb(0xffe070))
					} else {
						tkR(o, x+9+sway, y-44, 9, 14, rgb(0x70e0ff))
					}
				}
				tkD(o, x, y, 13, sh)
				tkR(o, x-18, y+10, 36, 60, sh)
			}
		}
	})
}

// ---- 26: conga line --------------------------------------------------------------------------------------------------

var titleBgConga = tkBgNight(0x082038, 0x1a4868, 500, 0xd8e8f8, true, true)

func tkPenguin(o *ebiten.Image, x, y, t float64, i int, hat uint32) {
	w := math.Round(3 * math.Sin(t*9-float64(i)*0.6))
	hop := math.Round(2 * math.Abs(math.Sin(t*9-float64(i)*0.6)))
	y -= hop
	tkR(o, x-12+w, y+14, 9, 4, rgb(0xff9030))
	tkR(o, x+3+w, y+14, 9, 4, rgb(0xff9030))
	tkE(o, x+w/2, y, 13, 18, rgb(0x181828))
	tkE(o, x+3+w/2, y+3, 8, 13, tkWhite)
	tkL(o, x-12+w/2, y-2, x-20, y+8-3*math.Sin(t*9-float64(i)*0.6), 4, rgb(0x181828))
	tkL(o, x+12+w/2, y-2, x+20, y+8+3*math.Sin(t*9-float64(i)*0.6), 4, rgb(0x181828))
	tkD(o, x+3+w/2, y-9, 2, rgb(0x101018))
	tkD(o, x+9+w/2, y-9, 2, rgb(0x101018))
	tkR(o, x+11+w/2, y-6, 8, 4, rgb(0xff9030))
	for k := 0; k < 9; k++ { // the hat
		tkR(o, x+w/2-float64(9-k)*0.5-1+3, y-18-float64(k)*1.5, float64(9-k), 2, rgb(hat))
	}
}

func titleFgConga(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		for i := 6; i >= 0; i-- {
			x := -50 + 135*(t-0.4) - float64(i)*44
			if x < -40 || x > screenW+40 {
				continue
			}
			tkPenguin(o, x, 482, t, i, titleRainbow[i%6])
		}
		for k := 0; k < 5; k++ { // notes rising from the line
			m := math.Mod(t*20+float64(k)*8, 36)
			lx := -50 + 135*(t-0.4) - float64(k)*70
			nx := lx + 10 + math.Sin(t*3+float64(k))*8
			if lx < 20 || lx > screenW-20 {
				continue
			}
			ny := 440 - m
			a := 1 - m/36
			tkD(o, nx, ny, 4, fadeC(0xffd030, a))
			tkR(o, nx+3, ny-14, 2, 14, fadeC(0xffd030, a))
			tkR(o, nx+3, ny-14, 7, 3, fadeC(0xffd030, a))
		}
	})
}

// ---- 27: dancing robot -----------------------------------------------------------------------------------------------

var titleBgRobot = tkBgNight(0x061018, 0x102838, 500, 0x0c1c28, false, false)

func titleFgRobot(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		cx := 170.0
		tkLedge(o, true, false)
		const sh = -110.0 // the robot stands on the ledge
		poses := [][4]float64{{-2.0, -3.0, 0.5, 0.3}, {-0.5, -0.3, 2.0, 3.0}, {-1.57, -1.57, 1.57, 1.57}, {-2.4, -2.4, 2.4, 2.4}}
		p := poses[int(t*124/60)%4]
		bob := math.Round(3 * titleBeat(t))
		metal, dark := rgb(0xa8b4c8), rgb(0x586478)
		for _, lx := range []float64{-22, 8} { // legs
			tkR(o, cx+lx, 400+sh+bob, 14, 28, dark)
			tkR(o, cx+lx-4, 320, 22, 8, metal)
		}
		tkR(o, cx-28, 336+sh+bob, 56, 64, metal) // body
		tkR(o, cx-18, 348+sh+bob, 36, 22, rgb(0x182030))
		for k := 0; k < 3; k++ {
			c := rgb(0x40e070)
			if int(t*8)%3 == k {
				c = rgb(0xff2a3a)
			}
			tkD(o, cx-10+float64(k)*10, 359+sh+bob, 3, c)
		}
		for s, sx := range []float64{-28, 28} { // the two arms with elbow
			a1, a2 := p[s*2], p[s*2+1]
			ex, ey := cx+sx+math.Sin(a1)*24, 346+sh+bob+math.Cos(a1)*24
			hx, hy := ex+math.Sin(a2)*24, ey+math.Cos(a2)*24
			tkL(o, cx+sx, 346+sh+bob, ex, ey, 8, dark)
			tkL(o, ex, ey, hx, hy, 8, metal)
			tkD(o, hx, hy, 6, rgb(0xff9030))
		}
		e := 0.0 // the head on its spring: it pops up at 4.5 s
		if u := t - 4.5; u > 0 {
			e = 110 * math.Exp(-u*2.2) * math.Abs(math.Cos(u*7))
		}
		hy := 336 + sh + bob - 8 - 34 - e
		for k := 0; k < 6; k++ { // spring
			y0, y1 := 336+sh+bob-float64(k)*(e+8)/6, 336+sh+bob-float64(k+1)*(e+8)/6
			tkL(o, cx-9+float64(k%2)*18, y0, cx+9-float64(k%2)*18, y1, 2, rgb(0x8a96aa))
		}
		tkR(o, cx-22, hy, 44, 34, metal)
		ec := rgb(0x40e0ff)
		if int(t*4)%4 == 3 {
			ec = rgb(0xff5ab4)
		}
		tkR(o, cx-14, hy+8, 9, 9, ec)
		tkR(o, cx+5, hy+8, 9, 9, ec)
		for k := 0; k < 5; k++ {
			tkR(o, cx-12+float64(k)*5, hy+24, 3, 5, dark)
		}
		tkL(o, cx, hy, cx, hy-16, 2, dark)
		an := rgb(0xff2a3a)
		if int(t*6)%2 == 0 {
			an = rgb(0xffd030)
		}
		tkD(o, cx, hy-18, 4, an)
		if u := t - 4.5; u > 0 && u < 0.8 { // sparks of the pop
			for k := 0; k < 12; k++ {
				a := float64(k) * math.Pi / 6
				tkR(o, cx+math.Cos(a)*u*90, 336+sh+math.Sin(a)*u*70-20, 4, 4, fadeC(0xffd030, 1-u/0.8))
			}
		}
		// a panel of blinking lights on the other side
		tkR(o, 790, 170, 130, 120, rgb(0x1c2c3c))
		for r := 0; r < 4; r++ {
			for c := 0; c < 5; c++ {
				on := thf(r*5+c, int(t*5)) > 0.5
				col := rgb(0x20384a)
				if on {
					col = rgb(titleRainbow[(r+c)%6])
				}
				tkR(o, 802+float64(c)*24, 182+float64(r)*26, 16, 16, col)
			}
		}
	})
}

// ---- 28: pie fight ---------------------------------------------------------------------------------------------------

var titleBgPies = tkBgNight(0x28100c, 0x502818, 500, 0x341810, false, true)

func titleFgPies(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		tkLedge(o, true, true)
		const fl = 1.0  // flight
		hit := [2]int{} // pies that have landed on the guest of each side
		for side := 0; side < 2; side++ {
			for j := 0; j < 5; j++ {
				t0 := 0.8 + 1.4*float64(j) + 0.7*float64(side)
				if t >= t0+fl {
					hit[1-side]++
				}
			}
		}
		for side := 0; side < 2; side++ { // the guests behind their tables
			x := 90.0
			sg := 1.0
			if side == 1 {
				x, sg = 870, -1
			}
			for k := 0; k < hit[side]; k++ { // the cream on the wall behind
				sx, sy := x+sg*(-10+float64(k)*14)+thf(k, side)*20, 250-float64(k%3)*24
				tkD(o, sx, sy, 9+float64(k%2)*3, tkWhite)
				tkD(o, sx+11, sy-6, 3, tkWhite)
				tkD(o, sx-10, sy+5, 2, tkWhite)
				tkR(o, sx-3, sy+8, 4, 12+float64(k%3)*4, tkWhite)
			}
			arm := 0.5
			for j := 0; j < 5; j++ {
				if u := t - (0.8 + 1.4*float64(j) + 0.7*float64(side)); u > 0 && u < 0.3 {
					arm = 2.6
				}
			}
			tkDraw(o, tkFig{x: x, y: 314, aL: -arm * sg, aR: arm * sg, lL: -0.1, lR: 0.1, shirt: rgb(0x40a0e0 + uint32(side)*0x0e3a20), pants: rgb(0x303060), hat: 0xffd030})
			hx, hy := (tkFig{x: x, y: 314}).head()
			if hit[side] > 0 { // the face and the drips
				tkD(o, hx, hy+1, 7, tkWhite)
				tkR(o, hx-5, hy+6, 3, 6+float64(hit[side]%3)*3, tkWhite)
				tkR(o, hx+2, hy+6, 3, 5, tkWhite)
			}
			tkR(o, x-44, 300, 88, 28, rgb(0x6a4a2a)) // the table
			tkR(o, x-44, 300, 88, 5, rgb(0x8a6a40))
		}
		for side := 0; side < 2; side++ { // the pies in the air
			for j := 0; j < 5; j++ {
				s := (t - (0.8 + 1.4*float64(j) + 0.7*float64(side))) / fl
				if s < 0 || s >= 1 {
					continue
				}
				if side == 1 {
					s = 1 - s
				}
				x := lerp(120, 840, s)
				y := 300 - 245*(1-math.Pow(math.Abs(2*s-1), 6))
				tkE(o, x, y, 11, 6, rgb(0xc89040))
				tkE(o, x, y-2, 10, 5, tkWhite)
				tkD(o, x, y-5, 2, rgb(0xe02030))
			}
		}
	})
}

// ---- 29: champagne ---------------------------------------------------------------------------------------------------

var titleBgBubbly = tkBgNight(0x14102a, 0x3a2848, 500, 0x241a34, false, true)

func titleFgBubbly(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		for i := 0; i < 22; i++ { // bubbles in the air
			x := 24 + thf(i, 1)*100
			if i%2 == 1 {
				x = 836 + thf(i, 1)*100
			}
			y := 520 - math.Mod(t*(30+thf(i, 2)*40)+thf(i, 3)*500, 500)
			ringAt(o, math.Round(x+3*math.Sin(t*2+float64(i))), math.Round(y), 4+float64(i%3), 1, fadeC(0xe0c860, 0.6))
		}
		tkLedge(o, false, true)
		const cx, base, tp = 800.0, 328.0, tiSlam
		jx := 0.0
		if t < tp {
			jx = math.Round(math.Sin(t*60) * 3 * tkPh(t, 0.5, tp))
		}
		bx := cx + jx
		tkR(o, bx-18, base-100, 36, 100, rgb(0x1c4a24))
		tkR(o, bx-7, base-150, 14, 52, rgb(0x1c4a24))
		tkR(o, bx-14, base-60, 28, 28, rgb(0xe8d8a0))
		tkR(o, bx-5, base-52, 10, 12, rgb(0xb09040))
		tkR(o, bx-9, base-168, 18, 24, rgb(0xe0b030))
		tkR(o, bx-12, base-132, 4, 40, rgb(0x2c6a34)) // a shine
		u := t - tp
		if u < 0 {
			tkR(o, bx-7, base-180, 14, 14, rgb(0xd8b878)) // the cork
		} else {
			cx2 := bx - 60*u
			cy := base - 180 - 520*u + 300*u*u
			if cy > 314 {
				cy = 314
			}
			tkR(o, cx2-7, cy, 14, 14, rgb(0xd8b878))
			for k := 0; k < 44; k++ { // foam gushing out
				d := u - thf(k, 1)*0.9
				if d < 0 || d > 2.4 {
					continue
				}
				a := -math.Pi/2 + (thf(k, 2)-0.5)*1.5
				v := 200 + thf(k, 3)*260
				fx := bx + math.Cos(a)*v*d*0.5
				fy := base - 170 + math.Sin(a)*v*d + 0.5*700*d*d
				if fy > 322 {
					continue
				}
				tkD(o, fx, fy, 4+float64(k%3), fadeC(0xfff8e0, math.Min(1, 1.8*(1-d/2.4))))
			}
			h := 70 * titleEase((u-0.1)/2.5) // the foam runs down the neck and the bottle
			tkE(o, bx, base-168, 14, 8, tkWhite)
			tkR(o, bx-10, base-168, 5, h, tkWhite)
			tkR(o, bx+5, base-168, 5, h*0.7, tkWhite)
			tkR(o, bx-2, base-168, 4, h*0.45, tkWhite)
		}
		for k, fx := range []float64{690, 730} { // two flutes that fill up
			lv := tkPh(t, tp+0.6+0.4*float64(k), tp+2.4)
			tkR(o, fx-9, base-46, 18, 46, fadeC(0xd0e0ff, 0.45))
			tkR(o, fx-8, base-lv*44, 16, lv*44, rgb(0xe8c040))
			tkR(o, fx-1, base, 3, 14, rgb(0xc0d0f0))
			tkR(o, fx-9, base+14, 19, 3, rgb(0xc0d0f0))
		}
	})
}

// ---- 30: ghosts ------------------------------------------------------------------------------------------------------

var titleBgGhosts = tkBgNight(0x0a0618, 0x261044, 500, 0x140c20, true, false)

func tkGhost(o *ebiten.Image, x, y, sc float64, t float64, i int, hat uint32, shades bool) {
	x += 8 * math.Sin(t*1.3+float64(i))
	y += 6 * math.Sin(t*2+float64(i)*1.7)
	r := math.Round(24 * sc)
	c := fadeC(0xf0eaff, 0.92)
	tkD(o, x, y-8*sc, r, c)
	tkR(o, x-r, y-8*sc, 2*r, 36*sc, c)
	for k := 0; k < 4; k++ {
		tkD(o, x-r*0.75+float64(k)*r*0.5, y+27*sc, r*0.26, c)
	}
	for _, ex := range []float64{-9, 9} {
		tkE(o, x+ex*sc, y-10*sc, 3*sc, 5*sc, rgb(0x181028))
	}
	tkE(o, x, y+4*sc, 4*sc, 3*sc, rgb(0x181028))
	if shades {
		tkR(o, x-16*sc, y-16*sc, 32*sc, 7*sc, rgb(0x101018))
		tkR(o, x-14*sc, y-12*sc, 12*sc, 7*sc, rgb(0x101018))
		tkR(o, x+3*sc, y-12*sc, 12*sc, 7*sc, rgb(0x101018))
	}
	for k := 0; k < 9; k++ { // the party hat
		tkR(o, x-float64(9-k)*0.7*sc, y-8*sc-r+3-float64(k)*2*sc, float64(9-k)*1.4*sc, 2*sc+1, rgb(hat))
	}
	if u := math.Mod(t+float64(i)*1.1, 2.4); u < 1.0 { // the party blower
		l := 30 * sc * math.Sin(u*math.Pi)
		tkR(o, x+5*sc, y+3*sc, l, 4, rgb(0xff5ab4))
		tkR(o, x+5*sc+l, y+1*sc, 3, 8, rgb(0xffd030))
		for k := 0; k < int(l/6); k++ {
			tkR(o, x+5*sc+float64(k)*6+3, y+3*sc, 2, 4, rgb(0xffd030))
		}
	}
}

func titleFgGhosts(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		tkD(o, 880, 52, 26, rgb(0xe8e0b0)) // the moon
		tkD(o, 870, 46, 5, rgb(0xcfc690))
		tkD(o, 890, 62, 3, rgb(0xcfc690))
		for _, gx := range []float64{60, 860} { // tombstones
			tkR(o, gx-24, 448, 48, 52, rgb(0x4a4a60))
			tkD(o, gx, 448, 24, rgb(0x4a4a60))
			tkR(o, gx-3, 440, 6, 28, rgb(0x303048))
			tkR(o, gx-10, 448, 20, 6, rgb(0x303048))
		}
		tkGhost(o, 120, 220, 1, t, 0, 0xff5ab4, false)
		tkGhost(o, 230, 270, 1, t, 1, 0x40e0ff, true)
		tkGhost(o, 800, 210, 1, t, 2, 0xffd030, false)
		tkGhost(o, 880, 270, 0.7, t, 3, 0x40e070, false)
		for i := 0; i < 3; i++ { // bats across the top
			x := math.Mod(t*90+float64(i)*400, 1100) - 70
			y := 30 + 10*math.Sin(t*5+float64(i))
			fl := math.Sin(t*18 + float64(i))
			tkE(o, x, y, 6, 4, rgb(0x181028))
			tkL(o, x-4, y, x-18, y-8*fl-2, 3, rgb(0x181028))
			tkL(o, x+4, y, x+18, y-8*fl-2, 3, rgb(0x181028))
		}
	})
}

var _ = ebiten.NewImage
