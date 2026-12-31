package game

import (
	"errors"
	"math"
	"time"
)

var ErrorInvalidDimensions = errors.New("game dimensions cannot be zero")

type Game struct {
	Grid         [][]int
	width        int
	height       int
	tickerPeriod time.Duration
	lastUpdate   time.Time
}

func NewGame(grid [][]int, tickerFreq float64) (*Game, error) {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return nil, ErrorInvalidDimensions
	}
	width := len(grid[0])
	for _, row := range grid {
		if len(row) != width {
			return nil, errors.New("grid rows must have the same width")
		}
	}

	period := float64(time.Second) / tickerFreq
	if !(period >= float64(time.Millisecond) && period < float64(math.MaxInt64)) {
		return nil, errors.New("refreshRate must be positive and specify a valid interval of at least 1ms")
	}
	return &Game{
		Grid:         grid,
		width:        width,
		height:       len(grid),
		tickerPeriod: time.Duration(period),
		lastUpdate:   time.Now(),
	}, nil
}

func (g *Game) Height() int {
	return g.height
}

func (g *Game) Width() int {
	return g.width
}
