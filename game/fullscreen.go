package game

import "github.com/hajimehoshi/ebiten/v2"

// ---------------------------------------------------------------------------
// FULL SCREEN (1.9.213): a row of AJUSTES and F11 are the same switch, kept in settings.json ("fullscreen"; a file
// without it, so nobody ever chose: full screen, since 1.9.214) and applied when the program starts. A change made from outside the game (the green
// button of macOS) is followed too. Quiet and capture runs (fullscreenLive false) never touch the window nor the file.
// ---------------------------------------------------------------------------

var (
	fullscreenPref = true // full screen unless the player chose the window (1.9.214)
	fullscreenLive bool   // a normal run: the window follows the setting and a change is saved (main.go)
	fsSetFn        = ebiten.SetFullscreen
	fsGetFn        = ebiten.IsFullscreen
	fsSeen         bool // the state of the window last seen
	fsFrames       int  // frames watched (the first ones only look: the window is still settling)
)

const fsSettle = 120

func setFullscreen(v bool) {
	fullscreenPref = v
	if !fullscreenLive {
		return
	}
	fsSetFn(v)
	updPutSetting("fullscreen", v) // one entry; the others are kept
}

// fullscreenWatch runs every frame: F11, then a change made by the system.
func fullscreenWatch(f11 bool) {
	if f11 {
		if fullscreenLive {
			setFullscreen(!fsGetFn())
		} else {
			fsSetFn(!fsGetFn())
		}
	}
	if !fullscreenLive {
		return
	}
	cur := fsGetFn()
	if fsFrames < fsSettle {
		fsFrames++
		fsSeen = cur
		return
	}
	if cur != fsSeen {
		fsSeen = cur
		if cur != fullscreenPref {
			fullscreenPref = cur
			updPutSetting("fullscreen", cur)
		}
	}
}
