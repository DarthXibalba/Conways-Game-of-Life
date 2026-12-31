package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/DarthXibalba/Conways-Game-of-Life/game"
)

const ConfigFilePath = "config.json"

type Config struct {
	GridFile string `json:"gridFile"`
}

type GridConfig struct {
	Grid        [][]int `json:"grid"`
	PixelSize   int     `json:"pixelSize"`
	RefreshRate float64 `json:"refreshRate"`
}

func ReadConfig(filePath string) (Config, GridConfig, error) {
	var input struct {
		Config
		GridConfig
	}
	if err := readJSON(filePath, &input); err != nil {
		return Config{}, GridConfig{}, err
	}

	gridPath := input.GridFile
	if gridPath == "" {
		if input.Grid == nil {
			return input.Config, GridConfig{}, fmt.Errorf("%q must contain a grid or gridFile", filePath)
		}
		return input.Config, input.GridConfig, nil
	}
	if !filepath.IsAbs(gridPath) {
		gridPath = filepath.Join(filepath.Dir(filePath), gridPath)
	}
	gridConfig, err := ReadGridConfig(gridPath)
	return input.Config, gridConfig, err
}

func ReadGridConfig(filePath string) (GridConfig, error) {
	var gridConfig GridConfig
	err := readJSON(filePath, &gridConfig)
	return gridConfig, err
}

func readJSON(filePath string, target any) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("parse %q: %w", filePath, err)
	}
	return nil
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage\n  %s [grid-or-config.json]\n\nWith no argument, the game reads %s.\n", filepath.Base(os.Args[0]), ConfigFilePath)
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}

	filePath := ConfigFilePath
	if flag.NArg() == 1 {
		filePath = flag.Arg(0)
	}

	_, gridConfig, err := ReadConfig(filePath)
	if err != nil {
		log.Fatal(err)
	}

	thisGame, err := game.NewGame(gridConfig.Grid, gridConfig.RefreshRate)
	if err != nil {
		log.Fatalf("invalid grid in %q: %v", filePath, err)
	}

	if err := thisGame.Run(gridConfig.PixelSize); err != nil {
		log.Fatal(err)
	}
}
