package game

import "testing"

// The trophy pill over the OBJETIVOS panel (trophies screen and in-game window) goes to the left column: 16 px from
// the screen edge, 16 px from the panel (x = 230), 12+ px under the logo and over the ATRÁS button, so it hides no
// header, tab, counter or button.
func TestTrophyToastSideClear(t *testing.T) {
	const panelX, logoBottom, backY = 230.0, 120.0, 500.0
	if toastSideX < 16 {
		t.Errorf("edge margin %v", toastSideX)
	}
	if panelX-(toastSideX+toastSideW) < 12 {
		t.Errorf("gap to the panel %v", panelX-(toastSideX+toastSideW))
	}
	if toastSideY-logoBottom < 12 {
		t.Errorf("gap to the logo %v", toastSideY-logoBottom)
	}
	if backY-(toastSideY+toastSideH) < 12 {
		t.Errorf("gap to the back button %v", backY-(toastSideY+toastSideH))
	}
	// the top pill is only used over other screens
	if !trophyPill(trophyToast{name: "x"}) {
		t.Fatal("a trophy is a pill")
	}
}
