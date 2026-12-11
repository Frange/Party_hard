package game

import "math"

// ---------------------------------------------------------------------------
// THE SCENERY GOES DOWN UNDER THE BAND (v1.9.213). The parties of bandMaps (the first five rows of the list) have the
// band of topband.go for good: their scenario is lowered here, after the generator and after the editor's correction of
// the user (so that the editor keeps working with the original coordinates and an edited party goes down with the same
// map). Every height goes through a piecewise linear map of the level: nothing is left under the band, the street stays
// where it was and what no longer fits is moved or, if there is no room, taken out (LevelDef.bandCut).
// ---------------------------------------------------------------------------

// bandMaps: by icon, pairs {height before, height after}. Below the last pair nothing moves.
var bandMaps = map[string][][2]float64{
	"house":   {{0, 52}, {60, 90}, {356, 372}, {444, 444}},   // house wall 60 -> 90; the back garden is a strip
	"boat":    {{0, 22}, {482, 504}, {508, 524}, {540, 540}}, // the whole ship 22 px down
	"ranch":   {{0, 44}, {150, 194}, {444, 444}},             // BARCELONA: the painted backdrop 44 px down, the square shorter
	"stadium": {{0, 52}, {66, 110}, {444, 444}},              // the stands come down, the ground is a bit shorter
	"hunted":  {{0, 40}, {20, 56}, {90, 114}, {444, 444}},    // TODOS CONTRA TI (the skate park of the bonus)
}

// bandMapY: the height y after the map of knots k; bandMapInv is its inverse (ship outlines).
func bandMapY(k [][2]float64, y float64) float64 { return knotMap(k, y, 0, 1) }

func bandMapInv(k [][2]float64, y float64) float64 { return knotMap(k, y, 1, 0) }

func knotMap(k [][2]float64, y float64, from, to int) float64 {
	last := k[len(k)-1]
	if y >= last[from] {
		return y + last[to] - last[from]
	}
	i := 0
	for i < len(k)-2 && y > k[i+1][from] {
		i++
	}
	a, b := k[i], k[i+1]
	return a[to] + (y-a[from])*(b[to]-a[to])/(b[from]-a[from])
}

// lowerForBand lowers d if the party of that icon has the band.
func lowerForBand(d *LevelDef, icon string) {
	k := bandMaps[icon]
	if d == nil || k == nil || d.Band || d.Custom {
		return
	}
	d.Band = true
	f := func(y float64) float64 { return math.Round(bandMapY(k, y)) }
	d.lowY = f
	// an area: its edge on the top of the map stays there (ground, sea, painted sky fill the map as before)
	area := func(r Rect) Rect {
		y0 := 0.0
		if r.Y > 0 {
			y0 = f(r.Y)
		}
		return Rect{r.X, y0, r.W, f(r.Y+r.H) - y0}
	}
	walk := func(y float64) float64 { return math.Max(y, bandFoot) }
	// a place where people go: nothing of it under the line of bandFoot
	places := func(rs []Rect) []Rect {
		var out []Rect
		for _, r := range rs {
			y0, y1 := walk(f(r.Y)), f(r.Y+r.H)
			if y1-y0 >= 8 {
				out = append(out, Rect{r.X, y0, r.W, y1 - y0})
			}
		}
		return out
	}
	pt := func(p Vec) Vec { return Vec{p.X, f(p.Y)} }

	floors := append([]Floor(nil), d.Floors...)
	for i, fl := range floors {
		if fl.R.H <= 4 { // painted lines keep their width
			floors[i].R.Y = f(fl.R.Y)
		} else {
			floors[i].R = area(fl.R)
		}
	}
	d.Floors = floors
	ws := append([]Wall(nil), d.Walls...)
	for i, w := range ws {
		switch {
		case w.Style == WallVoid:
			ws[i].R = area(w.R)
		case w.R.W > w.R.H && w.R.H <= 24: // a horizontal wall keeps its thickness
			ws[i].R.Y = f(w.R.Y)
		default:
			ws[i].R = Rect{w.R.X, f(w.R.Y), w.R.W, f(w.R.Y+w.R.H) - f(w.R.Y)}
		}
	}
	d.Walls = ws
	doors := append([]Door(nil), d.Doors...)
	for i, dr := range doors {
		if dr.Horiz {
			doors[i].R.Y = f(dr.R.Y)
		} else {
			doors[i].R = Rect{dr.R.X, f(dr.R.Y), dr.R.W, f(dr.R.Y+dr.R.H) - f(dr.R.Y)}
		}
	}
	d.Doors = doors
	pools := append([]Rect(nil), d.Pools...)
	for i := range pools {
		pools[i] = area(pools[i])
	}
	d.Pools = pools
	slow := append([]Rect(nil), d.Slow...)
	for i := range slow {
		slow[i] = area(slow[i])
	}
	d.Slow = slow
	wins := append([]Rect(nil), d.Windows...)
	for i := range wins {
		wins[i] = area(wins[i])
	}
	d.Windows = wins
	d.Roam, d.Dance = places(d.Roam), places(d.Dance)
	d.Start = Vec{d.Start.X, walk(f(d.Start.Y))}
	d.CarFrom, d.CarTo = pt(d.CarFrom), pt(d.CarTo)
	pads := append([]Vec(nil), d.Pads...)
	for i := range pads {
		pads[i] = pt(pads[i])
	}
	d.Pads = pads
	perf := append([]Perf(nil), d.Performers...)
	for i := range perf {
		perf[i].Pos = pt(perf[i].Pos)
	}
	d.Performers = perf
	glows := append([]Glow(nil), d.Glows...)
	for i := range glows {
		glows[i].Pos = pt(glows[i].Pos)
	}
	d.Glows = glows
	an := append([]AnimalSpawn(nil), d.Animals...)
	for i, a := range an {
		an[i].Pos = Vec{a.Pos.X, walk(f(a.Pos.Y))}
		if rs := places([]Rect{a.Area}); len(rs) > 0 {
			an[i].Area = rs[0]
		}
	}
	d.Animals = an
	var guards [][]Vec
	for _, r := range d.Guards {
		var out []Vec
		for _, p := range r {
			out = append(out, Vec{p.X, walk(f(p.Y))})
		}
		guards = append(guards, out)
	}
	d.Guards = guards
	if d.Sign != "" {
		d.SignPos = pt(d.SignPos)
	}
	if d.Hull {
		d.HullRect = area(d.HullRect)
		d.HullRect.Y, d.HullRect.H = f(60), f(60+422)-f(60)
	}
	if shape := d.Shape; shape != nil {
		d.Shape = func(x, y, grow float64) bool { return shape(x, bandMapInv(k, y), grow) }
	}
	props := append([]PropInst(nil), d.Props...)
	for i := range props {
		props[i].Y = f(props[i].Y)
	}
	d.Props = props
	if !d.edited {
		resolveOverlaps(d) // what the shorter ground squeezed together
	}
	bandFitProps(d)
	bandClearRoom(d, bandRoom[icon])
}

// bandRoom: floor that must stay free for the VIP zone of the party (the shorter square of BARCELONA had none left):
// the small things standing there go elsewhere.
var bandRoom = map[string]Rect{"ranch": {756, 196, 180, 136}}

func bandClearRoom(d *LevelDef, room Rect) {
	if room.W == 0 {
		return
	}
	var geos []*geoProp
	var out, in []PropInst
	for _, p := range d.Props {
		g := mkGeo(p)
		if g != nil && !vipRemovable(p.Kind) && (g.foot.Hits(room) || g.base.Hits(room)) {
			in = append(in, p)
			continue
		}
		out = append(out, p)
		if g != nil {
			geos = append(geos, g)
		}
	}
	for _, p := range in {
		ok := false
		for r := 8.0; r <= 480 && !ok; r += 8 {
			for i := 0; i < 24 && !ok; i++ {
				q := p
				q.X = math.Round(p.X - r*math.Cos(float64(i)*math.Pi/12))
				q.Y = math.Round(p.Y + r*math.Sin(float64(i)*math.Pi/12))
				g := mkGeo(q)
				if q.X < 20 || q.X > d.W-20 || q.Y < bandFoot+20 || q.Y > 436 || g.foot.Hits(room) || g.base.Hits(room) ||
					bandPropTop(q.Kind, g.k, q.Y) < bandH || g.clashes(d, geos, nil) || !inWalkable(d, g.foot) {
					continue
				}
				geos, out, ok = append(geos, g), append(out, q), true
			}
		}
		if !ok {
			d.bandCut = append(d.bandCut, p.Kind)
		}
	}
	d.Props = out
}

// ---- the objects ------------------------------------------------------------------------------------------------

var propInkCache = map[*PropKind]float64{}

// propInkUp: how many pixels the picture of a prop rises over its anchor (the highest painted row of any variant).
func propInkUp(name string, k *PropKind) float64 {
	if v, ok := propInkCache[k]; ok {
		return v
	}
	up := 0.0
	row := func(b *pixBuf, oy float64) {
		for y := 0; y < b.h; y++ {
			for x := 0; x < b.w; x++ {
				if b.p[(y*b.w+x)*4+3] > 40 {
					up = math.Max(up, oy-float64(y))
					return
				}
			}
		}
	}
	if k.Native != nil {
		for _, fr := range k.Native {
			row(fr, k.NAY)
		}
	} else {
		for v := 0; v < maxI(k.Vars, 1); v++ {
			row(renderPropSprite(name, k, v), float64(k.H)+1)
		}
	}
	propInkCache[k] = up
	return up
}

// bandPropTop: the screen height where the picture of the prop begins.
func bandPropTop(name string, k *PropKind, y float64) float64 { return y - propInkUp(name, k) }

// bandFitProps: what would still reach into the band goes to the nearest free place under it; without one it is taken
// out and noted in d.bandCut.
func bandFitProps(d *LevelDef) {
	var geos []*geoProp
	var out []PropInst
	var high []PropInst
	for _, in := range d.Props {
		k := propKinds[in.Kind]
		if k != nil && bandPropTop(in.Kind, k, in.Y) < bandH {
			high = append(high, in)
			continue
		}
		out = append(out, in)
		if g := mkGeo(in); g != nil {
			geos = append(geos, g)
		}
	}
	for _, in := range high {
		k := propKinds[in.Kind]
		need := math.Ceil(bandH + propInkUp(in.Kind, k))
		ok := false
	search:
		for y := need; y <= need+40; y += 4 {
			for _, dx := range []float64{0, -12, 12, -24, 24, -40, 40, -60, 60} {
				p := in
				p.X, p.Y = in.X+dx, y
				g := mkGeo(p)
				if p.X < 20 || p.X > d.W-20 || g.clashes(d, geos, nil) {
					continue
				}
				geos, out, ok = append(geos, g), append(out, p), true
				break search
			}
		}
		if !ok {
			d.bandCut = append(d.bandCut, in.Kind)
		}
	}
	d.Props = out
}
