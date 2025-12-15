package main

import (
	"fmt"
	"os"
	"strings"
)

type TileType string

var (
	Empty     TileType = "."
	PaperRoll TileType = "@"
)

type Tile struct {
	X, Y     int
	TileType TileType
}

func parseInput(bytes []byte) [][]Tile {
	var result [][]Tile
	lines := strings.Split(string(bytes), "\n")
	for y, line := range lines {
		var row []Tile
		if string(line) == "" {
			continue
		}
		for x, ch := range string(line) {
			if string(ch) == "." {
				row = append(row, Tile{X: x, Y: y, TileType: Empty})
			} else if string(ch) == "@" {
				row = append(row, Tile{X: x, Y: y, TileType: PaperRoll})
			}
		}
		result = append(result, row)
	}
	return result
}

func (tile Tile) CountNeighbors(grid [][]Tile) int {
	if tile.TileType != PaperRoll {
		return 0
	}
	fmt.Printf("TILES: %d %d", tile.X, tile.Y)
	counter := 0
	for y := -1; y <= 1; y++ {
		if tile.Y+y < 0 || tile.Y+y > len(grid)-1 {
			continue
		}
		row := grid[tile.Y+y]
		for x := -1; x <= 1; x++ {
			if tile.X+x < 0 || tile.X+x > len(row)-1 {
				continue
			}
			tile := row[tile.X+x]

			if tile.TileType == PaperRoll {
				counter++
			}
		}
	}

	fmt.Printf(" %d\n", counter)
	return counter
}
func main() {
	path := "input.txt"
	bytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	rollGrid := parseInput(bytes)

	for _, line := range rollGrid {
		for _, el := range line {
			fmt.Printf("%s", el.TileType)
		}

		fmt.Printf(", ")
	}
	counter := 0
	for _, row := range rollGrid {
		for _, tile := range row {
			if tile.CountNeighbors(rollGrid) <= 4 && tile.TileType == PaperRoll {
				counter++
			}
		}

	}

	fmt.Println(counter, len(rollGrid), len(rollGrid[0]))
}
