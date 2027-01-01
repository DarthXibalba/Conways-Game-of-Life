# Conways-Game-of-Life

A Go implementation of Conway's Game of Life with a native desktop window.

## Run locally

Install Go 1.26.5 or later and the SDL3 3.4 runtime for your platform. The desktop build supports Linux, macOS, and Windows on amd64 and arm64.

| Platform | SDL3 setup |
| --- | --- |
| Fedora | `sudo dnf install SDL3` |
| Other Linux distributions | Install the package that provides `libSDL3.so.0`. |
| macOS | Run `brew install sdl3` and make `libSDL3.dylib` available on the library search path. |
| Windows | Get `SDL3.dll` for your architecture from the [SDL releases](https://github.com/libsdl-org/SDL/releases) and put it on `PATH` or alongside the built executable. |

From the repository root, run `go run .`. On macOS with a Homebrew install, you can use `DYLD_LIBRARY_PATH="$(brew --prefix sdl3)/lib" go run .`. To run with `SDL3.dll` beside the executable on Windows, build first with `go build -o conway.exe .`, then run `./conway.exe` from the repository root.

Press `q` or `Esc` in the game window to quit.

On Linux, the game prefers native Wayland in a Wayland session and falls back to X11 if SDL cannot initialize Wayland. SDL chooses the video driver on other sessions and platforms. To select a specific Linux backend, set `SDL_VIDEO_DRIVER` to `wayland` or `x11` before launching.

## Pick a pattern

Pass a grid JSON directly from the repository root.

```sh
go run . grids/60x40/gosper_glider_gun.json
```

You can also pass a config JSON with a `gridFile` entry. Relative `gridFile` paths are resolved from the config file's directory. With no argument, the game uses `config.json`. A grid JSON specifies the starting cells (`grid`), cell size (`pixelSize`), and generations per second (`refreshRate`).

| Pattern | What to watch for |
| --- | --- |
| [Gosper glider gun](grids/60x40/gosper_glider_gun.json) | A glider launches every 30 generations. A fishhook eater absorbs each glider before it wraps around. [Glider gun](https://conwaylife.com/wiki/Gosper_glider_gun), [fishhook eater](https://conwaylife.com/wiki/Eater_1) |
| [Oscillator gallery](grids/60x40/oscillator_gallery.json) | A pulsar, a pentadecathlon, a toad, a beacon, and a blinker cycle at different rates. |
| [Spaceship fleet](grids/60x40/spaceship_fleet.json) | Five ships travel in formation and wrap around the board together. |
| [R-pentomino](grids/60x40/r_pentomino.json) | Five starting cells grow into a sprawling, changing pattern. |
| [Die Hard](grids/60x40/die_hard.json) | Seven starting cells spread across the board, then vanish completely at generation 130. [Die Hard](https://mail.conwaylife.com/wiki/Diehard) |
