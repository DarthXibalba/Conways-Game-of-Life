package game

import (
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"time"

	"github.com/Zyko0/go-sdl3/sdl"
)

// Run opens the game window and runs the simulation until the player exits.
// It must be called from main because SDL processes window events on the main thread.
func (g *Game) Run(pixelSize int) error {
	if pixelSize <= 0 || pixelSize > math.MaxInt32/g.Width() || pixelSize > math.MaxInt32/g.Height() {
		return fmt.Errorf("pixelSize %d gives an invalid window size", pixelSize)
	}
	width, height := g.Width()*pixelSize, g.Height()*pixelSize

	if err := sdl.LoadLibrary(sdl.Path()); err != nil {
		return fmt.Errorf("load SDL3 runtime (%s): %w", sdl.Path(), err)
	}
	defer sdl.CloseLibrary()

	// Prefer the native compositor on Wayland sessions, including when XWayland is running.
	if runtime.GOOS == "linux" &&
		(os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("WAYLAND_SOCKET") != "" || os.Getenv("XDG_SESSION_TYPE") == "wayland") &&
		os.Getenv(sdl.HINT_VIDEO_DRIVER) == "" && os.Getenv("SDL_VIDEODRIVER") == "" {
		if err := sdl.SetHint(sdl.HINT_VIDEO_DRIVER, "wayland,x11"); err != nil {
			return fmt.Errorf("set SDL video backend preference: %w", err)
		}
	}
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		return fmt.Errorf("initialize SDL video: %w", err)
	}
	defer sdl.Quit()

	window, renderer, err := sdl.CreateWindowAndRenderer("Conway's Game of Life", width, height, sdl.WINDOW_HIGH_PIXEL_DENSITY)
	if err != nil {
		return fmt.Errorf("create game window: %w", err)
	}
	defer window.Destroy()
	defer renderer.Destroy()

	if err := renderer.SetLogicalPresentation(int32(width), int32(height), sdl.LOGICAL_PRESENTATION_LETTERBOX); err != nil {
		return fmt.Errorf("set game window scaling: %w", err)
	}
	if err := g.draw(renderer, pixelSize); err != nil {
		return fmt.Errorf("render grid: %w", err)
	}
	log.Printf("Video backend: %s", sdl.GetCurrentVideoDriver())
	g.lastUpdate = time.Now()

	var event sdl.Event
	for {
		wait := time.Until(g.lastUpdate.Add(g.tickerPeriod))
		waitMS := math.Ceil(float64(wait) / float64(time.Millisecond))
		timeout := int32(min(max(waitMS, 0), math.MaxInt32))
		redraw := false
		if sdl.WaitEventTimeout(&event, timeout) {
			switch event.Type {
			case sdl.EVENT_QUIT, sdl.EVENT_WINDOW_CLOSE_REQUESTED:
				return nil
			case sdl.EVENT_KEY_DOWN:
				key := event.KeyboardEvent().Key
				if key == sdl.K_Q || key == sdl.K_ESCAPE {
					return nil
				}
			case sdl.EVENT_WINDOW_EXPOSED, sdl.EVENT_WINDOW_PIXEL_SIZE_CHANGED:
				redraw = true
			}
		}

		lastUpdate := g.lastUpdate
		if err := g.Update(); err != nil {
			return err
		}
		if redraw || g.lastUpdate != lastUpdate {
			if err := g.draw(renderer, pixelSize); err != nil {
				return fmt.Errorf("render grid: %w", err)
			}
		}
	}
}
