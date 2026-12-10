package game

import "testing"

// 1.9.212: wider and longer cones; the drawing and the detection come from the same numbers, at most about +20 %.
func TestWatcherConesGrow(t *testing.T) {
	for what, v := range map[string][2]float64{
		"camera range": {camRange, 150}, "camera half": {camHalf, 0.42},
		"torch range": {flashRange, 150}, "torch half": {flashHalf, 0.42}, "soldier range": {sthSoldRange, 150},
	} {
		if k := v[0] / v[1]; k <= 1.1 || k > 1.2+1e-9 {
			t.Errorf("%s: %.2f (x%.2f of the old one)", what, v[0], k)
		}
	}
	if sthSoldDot >= 0.5 || watchHaloW <= 1 || watchHaloH <= 1 {
		t.Errorf("not wider: dot %v halo %v x %v", sthSoldDot, watchHaloW, watchHaloH)
	}
}
