package main

import (
	"fmt"
	"iter"
	"log"
	"os"
	"strings"
	"time"
)

type TileType string

const (
	Start    TileType = "S"
	Splitter TileType = "^"
	Empty    TileType = "."
	Beam     TileType = "|"
)

type Coordinates struct {
	X, Y int
}

type Size struct {
	width, height int
}

type Tile struct {
	TileType TileType
	position Coordinates
}

type Map struct {
	tiles [][]Tile
	size  Size
}

func parseInput(path string) (*Map, error) {
	input, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(input), "\n")
	var tiles [][]Tile
	for Y, line := range lines {
		var row []Tile
		for X, character := range strings.Split(line, "") {
			row = append(row, Tile{TileType: TileType(character), position: Coordinates{X, Y}})
		}
		tiles = append(tiles, row)
	}

	return &Map{tiles, Size{height: len(tiles), width: len(tiles[0])}}, nil
}

func (mp Map) Display() string {
	var b strings.Builder
	for _, row := range mp.tiles {
		for _, character := range row {
			fmt.Fprintf(&b, "%s", character.TileType)
		}
		fmt.Fprintf(&b, "\n")
	}
	return b.String()
}

// func (mp Map) Update() string {
// 	var b strings.Builder
// 	for _, row := range mp.tiles {
// 		for _, character := range row {
// 			fmt.Fprintf(&b, "%s", character.TileType)
// 		}
// 		fmt.Fprintf(&b, "\n")
// 	}
// 	return b.String()
// }

type Simulation struct {
	generations []Map
	mapSize     Size
	splits      int
}

func NewSimulation(startPosition Map) *Simulation {
	var arr []Map
	arr = append(arr, startPosition)
	return &Simulation{generations: arr, mapSize: startPosition.size}
}

func (sim *Simulation) Generations() iter.Seq[Map] {
	return func(yield func(Map) bool) {

		for i := 0; i < sim.mapSize.height; i++ {
			currentGeneration := sim.generations[len(sim.generations)-1]
			var newGeneration Map
			for _, row := range currentGeneration.tiles {
				var tiles []Tile
				for _, tile := range row {
					tiles = append(tiles, tile)
				}
				newGeneration.tiles = append(newGeneration.tiles, tiles)
			}

			newGeneration.size = currentGeneration.size
			fmt.Println(newGeneration.Display())
			isStart := len(sim.generations) == 1
			for y, row := range currentGeneration.tiles {
				for x, record := range row {
					if record.TileType == Start && isStart && y+1 < sim.mapSize.height-1 {
						newGeneration.tiles[y+1][x].TileType = Beam
						continue
					}
					if y+1 >= sim.mapSize.height || y-1 <= 0 {
						continue
					}
					if currentGeneration.tiles[y-1][x].TileType == Beam {
						if record.TileType == Splitter {
							if currentGeneration.tiles[y][x-1].TileType != Beam ||
								currentGeneration.tiles[y][x+1].TileType != Beam {
								sim.splits++
							}
							newGeneration.tiles[y][x-1].TileType = Beam
							newGeneration.tiles[y][x+1].TileType = Beam
						} else {
							newGeneration.tiles[y][x].TileType = Beam
						}

					}
				}
			}
			sim.generations = append(sim.generations, newGeneration)
			fmt.Println(i)
			yield(newGeneration)
		}
	}
}

// NOTE: Use iterators to move the beam down

func main() {
	// path := "test.txt"
	path := "input.txt"
	input, err := parseInput(path)
	if err != nil {
		log.Fatalf("%v\n", err)
		return
	}
	sim := NewSimulation(*input)

	for gen := range sim.Generations() {
		fmt.Print("\033[H\033[2J")
		fmt.Println(gen.Display())
		fmt.Printf("len(sim.generations): %v\n", len(sim.generations))
		time.Sleep(250 * time.Millisecond)
	}
	fmt.Println(sim.splits)
	_ = input
}
