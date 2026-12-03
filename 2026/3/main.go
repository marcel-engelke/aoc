package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

// part 1

func solveOne(grid *Grid) int {
	totalSquares := 0
	for r, row := range grid.cells {
		for c, cell := range row {
			if cell {
				for dist := 1; c+dist < grid.size && r+dist < grid.size; dist++ {
					if row[c+dist] && grid.cells[r+dist][c] && grid.cells[r+dist][c+dist] {
						totalSquares++

					}
				}
			}
		}
	}

	return totalSquares
}

type Grid struct {
	cells [][]bool
	size  int
}

func newGrid(r io.Reader) *Grid {
	cells := [][]bool{}

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		rawRow := scanner.Text()
		row := make([]bool, len(rawRow))

		for i, token := range rawRow {
			if token == '#' {
				row[i] = true
			}
		}

		cells = append(cells, row)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return &Grid{
		cells: cells,
		size:  len(cells),
	}
}

// part 2

type Vec struct {
	x int
	y int
}

func (v Vec) add(v2 Vec) Vec {
	return Vec{x: v.x + v2.x, y: v.y + v2.y}
}

func (v Vec) sub(v2 Vec) Vec {
	return Vec{x: v.x - v2.x, y: v.y - v2.y}
}

func (v Vec) rotate() Vec {
	return Vec{x: v.y, y: -v.x}
}

func findFilledCells(grid *Grid) []Vec {
	cells := []Vec{}
	for r, row := range grid.cells {
		for c, cell := range row {
			if cell {
				cells = append(cells, Vec{x: r, y: c})
			}
		}
	}
	return cells
}

func solveTwo(grid *Grid) int {
	cellSlice := findFilledCells(grid)
	totalSquares := 0
	for i, first := range cellSlice[:len(cellSlice)-1] {
		for _, second := range cellSlice[i+1:] {
			connection := second.sub(first).rotate()
			third := second.add(connection)
			if third.x < 0 || third.x >= grid.size || third.y < 0 || third.y >= grid.size {
				continue
			}
			if !grid.cells[third.x][third.y] {
				continue
			}

			connection = connection.rotate()
			last := third.add(connection)
			if last.x < 0 || last.x >= grid.size || last.y < 0 || last.y >= grid.size {
				continue
			}
			if !grid.cells[last.x][last.y] {
				continue
			}
			if last.x <= first.x {
				continue
			}
			totalSquares++
		}
	}
	return totalSquares
}

func main() {
	f, err := os.Open("input.txt")
	// f, err := os.Open("example.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	grid := newGrid(f)

	// part 1
	fmt.Println(solveOne(grid))

	// part 2
	fmt.Println(solveTwo(grid))

}
