package game

import "github.com/Zyko0/go-sdl3/sdl"

func (g *Game) draw(renderer *sdl.Renderer, pixelSize int) error {
	if err := renderer.SetDrawColor(0, 0, 0, 255); err != nil {
		return err
	}
	if err := renderer.Clear(); err != nil {
		return err
	}

	var cells []sdl.FRect
	for y, row := range g.Grid {
		for x, cell := range row {
			if cell == int(Alive) {
				cells = append(cells, sdl.FRect{
					X: float32(x * pixelSize),
					Y: float32(y * pixelSize),
					W: float32(pixelSize),
					H: float32(pixelSize),
				})
			}
		}
	}
	if len(cells) > 0 {
		if err := renderer.SetDrawColor(255, 255, 255, 255); err != nil {
			return err
		}
		if err := renderer.RenderFillRects(cells); err != nil {
			return err
		}
	}
	return renderer.Present()
}
