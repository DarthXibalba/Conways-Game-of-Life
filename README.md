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

On Linux, the game prefers native Wayland in a Wayland session and falls back to X11 if SDL cannot initialize Wayland. SDL chooses the video driver on other sessions and platforms. To select a specific Linux backend, set `SDL_VIDEO_DRIVER` to `wayland` or `x11` before launching.

Edit `config.json` to select a grid from `grids/`. The grid file specifies the cell size (`pixelSize`) and the number of generations per second (`refreshRate`).
