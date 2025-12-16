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

type Grid struct {
	tiles [][]Tile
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

func (grid *Grid) killLessNeighbors(count int) {
	var arrCount [][]int
	for _, row := range grid.tiles {
		var r []int
		for _, tile := range row {
			neighCount := grid.CountNeighbors(tile)
			r = append(r, neighCount)
		}
		arrCount = append(arrCount, r)
	}

	for y := range len(grid.tiles) {
		for x := range len(grid.tiles[y]) {
			if arrCount[y][x] <= count && grid.tiles[y][x].TileType == PaperRoll {
				grid.tiles[y][x].TileType = Empty
			}
		}
	}

}

func determineEnd(count int, grid Grid) bool {
	for _, row := range grid.tiles {
		for _, tile := range row {
			if grid.CountNeighbors(tile) <= count && tile.TileType == PaperRoll {
				return false
			}
		}
	}
	return true
}

func (grid Grid) CountNeighbors(tile Tile) int {
	if tile.TileType != PaperRoll {
		return 0
	}
	counter := 0
	for y := -1; y <= 1; y++ {
		if tile.Y+y < 0 || tile.Y+y > len(grid.tiles)-1 {
			continue
		}
		row := grid.tiles[tile.Y+y]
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
	return counter
}
func main() {
	path := "input.txt"
	// path := "test.txt"
	bytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	rollGrid := &Grid{tiles: parseInput(bytes)}

	counter := 0
	for !determineEnd(4, *rollGrid) {

		for _, row := range rollGrid.tiles {
			for _, tile := range row {
				fmt.Printf("%s", tile.TileType)
			}
			fmt.Println()
		}

		fmt.Println()

		for _, row := range rollGrid.tiles {
			for _, tile := range row {
				if rollGrid.CountNeighbors(tile) <= 4 && tile.TileType == PaperRoll {
					counter++
				}
			}
		}

		rollGrid.killLessNeighbors(4)

		for _, row := range rollGrid.tiles {
			for _, tile := range row {
				fmt.Printf("%s", tile.TileType)
			}
			fmt.Println()
		}

		fmt.Println()
	}

	fmt.Println(counter)
}
