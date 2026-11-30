package game

import "testing"

// v1.9.206: a speech bubble keeps bubEdge (16 px) from the left and right edges of the screen, whoever speaks and
// wherever he stands (a chicken of the BATTLE ROYAL at the wall had its bubble glued to the edge). The picker
// (bubbles.go) and the painter (draw.go) both place the box with bubbleLeft.
func TestBubbleKeepsMarginFromScreenEdges(t *testing.T) {
	for _, w := range []float64{40, 120, 250} {
		for _, cx := range []float64{-40, 0, 6, 480, 954, 960, 1000} {
			x := bubbleLeft(cx, w)
			if x < bubEdge || x+w > screenW-bubEdge {
				t.Errorf("w %.0f cx %.0f: the bubble spans x %.0f..%.0f, closer than %.0f px to the edge", w, cx, x, x+w, bubEdge)
			}
		}
	}
	if x := bubbleLeft(480, 100); x != 430 {
		t.Errorf("a bubble in the middle must stay centred: x %.0f, want 430", x)
	}
}
