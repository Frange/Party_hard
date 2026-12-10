package game

// ---------------------------------------------------------------------------
// AUTOMATIC UPDATE, part 3: the window over the main menu (keyboard, mouse and pad), the switch of CRÉDITOS and the
// restart. Nothing is downloaded until the player says ACTUALIZAR; the cursor starts on AHORA NO.
// Captures: PH_UPDATE_DEMO=ask|down|install|done|fail (only with a frozen progress, nothing is read from the network).
// ---------------------------------------------------------------------------

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

type updPhase int

const (
	updOff updPhase = iota
	updAsk
	updDown
	updInst
	updDone
	updFailed
)

// updater: one per program. mu guards what the background goroutines write.
type updater struct {
	mu          sync.Mutex
	phase       updPhase
	rel         *updRelease
	done, total int64
	err         error
	cancel      context.CancelFunc
	client      *updClient
	gameDir     func() (string, error)
	sel         int
	shownAt     int // g.tick of the last frame the window held the menu (its first frame takes no input)
}

var upd updater

func updExeGameDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", errUpdFolder
	}
	return updGameDirOf(exe)
}

// updMayCheck: the network is only for a normal run of the game: never captures, tests, quiet runs or debug flags.
func updMayCheck(quiet, frozen bool, env string) bool { return !quiet && !frozen && env != "1" }

// updStartup is called once by Main.
func (g *Game) updStartup(quiet bool) {
	if demo := os.Getenv("PH_UPDATE_DEMO"); demo != "" && progressFrozen {
		updDemo(demo)
		return
	}
	name := updAssetName(runtime.GOOS)
	if g.mode == ModeEditor || name == "" || !updMayCheck(quiet, progressFrozen, os.Getenv("PH_QUIET")) {
		return
	}
	if d, err := updExeGameDir(); err == nil {
		updCleanup(d, time.Now())
	}
	if !updCheckEnabled() {
		return
	}
	upd.client, upd.gameDir = newUpdClient(updAPI, updAllowedURL), updExeGameDir
	go upd.check(gameVersion, name, updSkipped())
}

// check runs in the background; any failure is silent.
func (u *updater) check(current, zipName, skip string) {
	ctx, cancel := context.WithTimeout(context.Background(), updCheckTimeout)
	defer cancel()
	rel, err := u.client.latest(ctx, current, zipName)
	if err != nil || rel == nil || rel.Version == skip {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.rel, u.phase, u.sel = rel, updAsk, 1
}

func (u *updater) state() (updPhase, *updRelease, int64, int64, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.phase, u.rel, u.done, u.total, u.err
}

func (u *updater) set(p updPhase, sel int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.phase, u.sel = p, sel
}

// start: the player said yes.
func (u *updater) start() {
	ctx, cancel := context.WithCancel(context.Background())
	u.mu.Lock()
	u.phase, u.sel, u.done, u.total, u.err, u.cancel = updDown, 0, 0, u.rel.Zip.Size, nil, cancel
	rel, client, dirFn := u.rel, u.client, u.gameDir
	u.mu.Unlock()
	go func() {
		defer cancel()
		dir, err := dirFn()
		if err == nil {
			err = client.install(ctx, rel, dir, func(done, total int64) {
				u.mu.Lock()
				defer u.mu.Unlock()
				u.done = done
				if total > 0 {
					u.total = total
				}
			}, func() {
				u.mu.Lock()
				defer u.mu.Unlock()
				u.phase = updInst
			})
		}
		u.mu.Lock()
		defer u.mu.Unlock()
		switch {
		case err == nil:
			u.phase = updDone
		case ctx.Err() != nil:
			u.phase = updOff // cancelled by the player
		default:
			u.phase, u.err = updFailed, err
		}
	}()
}

// ---- the window ----------------------------------------------------------------------------------------------------

const (
	updBoxX, updBoxY, updBoxW, updBoxH = 180.0, 116.0, 600.0, 308.0
	updBtnW, updBtnH, updBtnGap        = 420.0, 30.0, 12.0
	updBtnBottom                       = updBoxY + updBoxH - 48.0 // the last button ends here
	updHintY                           = updBoxY + updBoxH - 32.0
)

func updButtons(p updPhase) []string {
	switch p {
	case updAsk:
		return []string{"ACTUALIZAR", "AHORA NO", "NO AVISAR DE ESTA VERSIÓN"}
	case updDown:
		return []string{"CANCELAR"}
	case updDone:
		return []string{"REINICIAR AHORA", "MÁS TARDE"}
	case updFailed:
		return []string{"CERRAR"}
	}
	return nil
}

func updButtonRect(i, n int) (x, y, w, h float64) {
	return updBoxX + (updBoxW-updBtnW)/2, updBtnBottom - float64(n-i)*updBtnH - float64(n-1-i)*updBtnGap, updBtnW, updBtnH
}

// updatePopup: true while the window holds the main menu.
func (g *Game) updatePopup() bool {
	phase, rel, _, _, _ := upd.state()
	if phase == updOff {
		return false
	}
	first := g.tick-upd.shownAt > 1
	upd.shownAt = g.tick
	if first {
		return true
	}
	btns := updButtons(phase)
	if len(btns) == 0 {
		return true
	}
	n := len(btns)
	click := g.mouseMenu(func(mx, my float64) int {
		for i := range btns {
			if x, y, w, h := updButtonRect(i, n); mx >= x && mx < x+w && my >= y && my < y+h {
				return i
			}
		}
		return -1
	}, &upd.sel)
	upd.sel = clampI(upd.sel, 0, n-1)
	if actDown.just() || actRight.just() {
		upd.sel = (upd.sel + 1) % n
	}
	if actUp.just() || actLeft.just() {
		upd.sel = (upd.sel + n - 1) % n
	}
	choice := -1
	if click || actConfirm.just() {
		choice = upd.sel
	}
	back := actBack.just()
	switch phase {
	case updAsk:
		switch {
		case choice == 0:
			upd.start()
		case choice == 2:
			updPutSetting("update_skip", rel.Version)
			upd.set(updOff, 0)
		case choice == 1 || back:
			upd.set(updOff, 0)
		}
	case updDown:
		if choice == 0 || back {
			upd.mu.Lock()
			if upd.cancel != nil {
				upd.cancel()
			}
			upd.phase = updOff
			upd.mu.Unlock()
		}
	case updDone:
		switch {
		case choice == 0:
			updRestartWanted = true
		case choice == 1 || back:
			upd.set(updOff, 0)
		}
	case updFailed:
		if choice == 0 || back {
			upd.set(updOff, 0)
		}
	}
	return true
}

// updReason: what went wrong, for the player.
func updReason(err error) string {
	switch {
	case errors.Is(err, errUpdSum):
		return "La descarga no supera la comprobación SHA-256."
	case errors.Is(err, errUpdPackage):
		return "El paquete descargado no es válido."
	case errors.Is(err, errUpdFolder):
		return "Esta carpeta no es una copia instalada del juego."
	case errors.Is(err, errUpdWrite):
		return "No se puede escribir en la carpeta del juego."
	}
	return "Se ha cortado la descarga."
}

func (g *Game) drawUpdatePopup(dst *ebiten.Image) {
	phase, rel, done, total, err := upd.state()
	if phase == updOff || g.tick-upd.shownAt > 1 {
		return // not holding the menu (Murrey is talking)
	}
	cx := updBoxX + updBoxW/2
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x000000, 190))
	fillRect(dst, updBoxX, updBoxY, updBoxW, updBoxH, rgb(0x0a0812))
	fillRect(dst, updBoxX, updBoxY, updBoxW, 2, rgb(0xff6a8a))
	fillRect(dst, updBoxX, updBoxY+updBoxH-2, updBoxW, 2, rgb(0xff6a8a))
	title := func(s string) { g.drawTextC(dst, s, cx, updBoxY+18, rgb(0xff6a8a), 2) }
	line := func(i int, s string, c uint32) { g.drawTextC(dst, s, cx, updBoxY+62+float64(i)*20, rgb(c), 1) }
	switch phase {
	case updAsk:
		title("HAY UNA VERSIÓN NUEVA")
		line(0, fmt.Sprintf(tr("Party Rock! v%s (tienes la v%s)"), rel.Version, gameVersion), 0xffe060)
		line(1, "Tu partida y tus ajustes no se tocan.", 0xb8b0d0)
		g.drawTextC(dst, "Los avisos se quitan o se ponen en CRÉDITOS.", cx, updHintY, rgb(0x8a86a0), 1)
	case updDown:
		title("DESCARGANDO")
		frac := 0.0
		if total > 0 {
			frac = math.Min(1, float64(done)/float64(total))
		}
		bx, by, bw := updBoxX+90, updBoxY+84, updBoxW-180
		fillRect(dst, bx, by, bw, 18, rgb(0x2a2438))
		fillRect(dst, bx, by, math.Floor(bw*frac), 18, rgb(0x3fb59a))
		g.drawTextC(dst, fmt.Sprintf("%d %%  (%d / %d MB)", int(frac*100), done>>20, total>>20), cx, by+30, rgb(0xffe060), 1)
	case updInst:
		title("INSTALANDO")
		line(1, "No cierres el juego.", 0xffe060)
	case updDone:
		title("ACTUALIZADO")
		line(0, fmt.Sprintf(tr("Reinicia para jugar a la v%s."), rel.Version), 0xffe060)
	case updFailed:
		title("NO SE HA ACTUALIZADO")
		line(0, updReason(err), 0xffe060)
		if err != nil && strings.Contains(err.Error(), "(rollback:") {
			line(1, "No se ha podido deshacer: descarga el juego entero.", 0xff6a6a)
		} else {
			line(1, "El juego sigue como estaba.", 0xb8b0d0)
		}
		line(3, "Puedes descargarla a mano en:", 0xb8b0d0)
		line(4, updPage, 0x7ad0ff)
	}
	btns := updButtons(phase)
	for i, b := range btns {
		x, y, w, h := updButtonRect(i, len(btns))
		bg, edge, tc := rgb(0x16102a), rgb(0x6a4ab0), rgb(0xb8b0d0)
		if i == upd.sel {
			bg, edge, tc = rgb(0x3a2466), rgb(0xff6a8a), rgb(0xffffff)
		}
		fillRect(dst, x, y, w, h, bg)
		fillRect(dst, x, y, w, 1, edge)
		fillRect(dst, x, y+h-1, w, 1, edge)
		fillRect(dst, x, y, 1, h, edge)
		fillRect(dst, x+w-1, y, 1, h, edge)
		g.textInBox(dst, b, x, y, w, h, tc, 1, true)
	}
}

// ---- restart ---------------------------------------------------------------------------------------------------------

var updRestartWanted bool

// updRestartCmd: how the program starts again (a .app is opened as such).
func updRestartCmd(goos, exe string) *exec.Cmd {
	if goos == "darwin" && strings.HasSuffix(filepath.ToSlash(filepath.Dir(exe)), ".app/Contents/MacOS") {
		return exec.Command("open", "-n", filepath.Clean(filepath.Join(filepath.Dir(exe), "..", "..")))
	}
	cmd := exec.Command(exe)
	cmd.Dir = filepath.Dir(exe)
	return cmd
}

// updRestart launches the new program; true if this one has to close.
func updRestart() bool {
	updRestartWanted = false
	exe := updStartExe
	if exe == "" || updRestartCmd(runtime.GOOS, exe).Start() != nil {
		upd.set(updOff, 0) // it stays open: the new version is there for the next start
		return false
	}
	return true
}

// updStartExe: the path of the program as it was started, kept before an update moves it away.
var updStartExe, _ = os.Executable()

// ---- the switch in CRÉDITOS ------------------------------------------------------------------------------------------

const updTogX, updTogY, updTogW, updTogH = 340.0, 502.0, 480.0, 22.0

// updCreditsInput: ←→ or a click on the switch; true if it took the frame (anything else closes the credits as always).
func (g *Game) updCreditsInput() bool {
	hit := false
	if mouseClickFn() {
		mx, my := mouseCursorFn()
		hit = float64(mx) >= updTogX && float64(mx) < updTogX+updTogW && float64(my) >= updTogY && float64(my) < updTogY+updTogH
	}
	if !hit && !actLeft.just() && !actRight.just() {
		return false
	}
	updSetCheck(!updCheckEnabled())
	updTogState = updCheckEnabled()
	return true
}

// updTogState: what the switch shows (read when the credits are drawn, at most once a second).
var (
	updTogState bool
	updTogRead  time.Time
)

func (g *Game) drawUpdToggle(dst *ebiten.Image) {
	if time.Since(updTogRead) > time.Second {
		updTogState, updTogRead = updCheckEnabled(), time.Now()
	}
	s := "◄ Avisar de versiones nuevas: SÍ ►"
	if !updTogState {
		s = "◄ Avisar de versiones nuevas: NO ►"
	}
	fillRect(dst, updTogX, updTogY, updTogW, updTogH, rgb(0x05070e))
	fillRect(dst, updTogX, updTogY, updTogW, 1, rgb(0x6a4ab0))
	fillRect(dst, updTogX, updTogY+updTogH-1, updTogW, 1, rgb(0x6a4ab0))
	g.textInBox(dst, s, updTogX, updTogY, updTogW, updTogH, rgb(0xffe060), 1, true)
}

// updDemo: the window with made-up data, for captures.
func updDemo(s string) {
	upd.rel = &updRelease{Version: "9.9.999"}
	upd.done, upd.total = 46<<20, 99<<20
	upd.phase = map[string]updPhase{"ask": updAsk, "down": updDown, "install": updInst, "done": updDone, "fail": updFailed}[s]
	if upd.phase == updAsk {
		upd.sel = 1
	}
	upd.err = errUpdSum
}

func init() {
	for es, en := range map[string]string{
		"HAY UNA VERSIÓN NUEVA": "THERE IS A NEW VERSION", "Party Rock! v%s (tienes la v%s)": "Party Rock! v%s (you have v%s)",
		"Tu partida y tus ajustes no se tocan.":        "Your save and your settings are not touched.",
		"Los avisos se quitan o se ponen en CRÉDITOS.": "Notices are switched on and off in CREDITS.",
		"ACTUALIZAR": "UPDATE", "AHORA NO": "NOT NOW", "NO AVISAR DE ESTA VERSIÓN": "SKIP THIS VERSION",
		"CANCELAR": "CANCEL", "REINICIAR AHORA": "RESTART NOW", "MÁS TARDE": "LATER", "CERRAR": "CLOSE",
		"DESCARGANDO": "DOWNLOADING", "INSTALANDO": "INSTALLING", "No cierres el juego.": "Do not close the game.",
		"ACTUALIZADO": "UPDATED", "Reinicia para jugar a la v%s.": "Restart to play v%s.",
		"NO SE HA ACTUALIZADO": "NOT UPDATED", "El juego sigue como estaba.": "The game is as it was.",
		"No se ha podido deshacer: descarga el juego entero.": "It could not be undone: download the whole game.",
		"Puedes descargarla a mano en:":                       "You can download it yourself at:",
		"La descarga no supera la comprobación SHA-256.":      "The download fails the SHA-256 check.",
		"El paquete descargado no es válido.":                 "The downloaded package is not valid.",
		"Esta carpeta no es una copia instalada del juego.":   "This folder is not an installed copy of the game.",
		"No se puede escribir en la carpeta del juego.":       "The game folder cannot be written to.",
		"Se ha cortado la descarga.":                          "The download was cut off.",
		"◄ Avisar de versiones nuevas: SÍ ►":                  "◄ Tell me about new versions: YES ►",
		"◄ Avisar de versiones nuevas: NO ►":                  "◄ Tell me about new versions: NO ►",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}
