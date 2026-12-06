package day03

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type AocDay3 struct{}

const DIR = "day03/"

func (d AocDay3) Puzzle1(useSample int) {

	datafile := DIR + "data.txt"
	switch useSample {
	case 1:
		datafile = DIR + "sample.txt"
	case 2:
		datafile = DIR + "sample2.txt"
	case 3:
		datafile = DIR + "sample3.txt"
	case 4:
		datafile = DIR + "sample4.txt"
	case 5:
		datafile = DIR + "sample5.txt"
	case 6:
		datafile = DIR + "sample6.txt"
	case 7:
		datafile = DIR + "sample7.txt"
	case 8:
		datafile = DIR + "sample8.txt"
	case 9:
		datafile = DIR + "sample9.txt"
	case 10:
		datafile = DIR + "sample10.txt"
	}

	f, err := os.Open(datafile)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)

	var (
		line                 string
		width, height, count int
	)

	grid := make([][]bool, 0)

	for scanner.Scan() {

		line = scanner.Text()
		row := make([]bool, 0, len(line))

		for _, c := range line {
			if c == '#' {
				row = append(row, true)
			} else {
				row = append(row, false)

			}
		}

		grid = append(grid, row)

	}

	width = len(grid[0])
	height = len(grid)

	for x, row := range grid {
		for y, tree := range row {

			if !tree {
				continue
			}

			for z := y + 1; z < width; z++ {
				if !row[z] {
					continue
				}
				size := z - y
				if x+size >= height {
					continue
				}
				if grid[x+size][y] && grid[x+size][z] {
					count++
					if useSample > 0 {
						fmt.Printf("Square at (%d,%d) (%d,%d) (%d,%d) (%d,%d)\n", y, x, z, x, y, x+size, z, x+size)
					}
				}
			}

		}
	}

	fmt.Println("---")
	fmt.Println("Squares:", count)

}

func (d AocDay3) Puzzle2(useSample int) {

	datafile := DIR + "data.txt"
	switch useSample {
	case 1:
		datafile = DIR + "sample11.txt"
	case 2:
		datafile = DIR + "sample12.txt"
	case 3:
		datafile = DIR + "sample13.txt"
	case 4:
		datafile = DIR + "sample14.txt"
	case 5:
		datafile = DIR + "sample15.txt"
	case 6:
		datafile = DIR + "sample16.txt"
	case 7:
		datafile = DIR + "sample17.txt"
	case 8:
		datafile = DIR + "sample18.txt"
	}

	f, err := os.Open(datafile)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)

	var (
		line                 string
		width, height, count int
	)

	grid := make([][]bool, 0)

	for scanner.Scan() {

		line = scanner.Text()
		row := make([]bool, 0, len(line))

		for _, c := range line {
			if c == '#' {
				row = append(row, true)
			} else {
				row = append(row, false)

			}
		}

		grid = append(grid, row)

	}

	width = len(grid[0])
	height = len(grid)

	for x, row := range grid {
		for y, tree := range row {

			if !tree {
				continue
			}

			// Straight squares
			for z := y + 1; z < width; z++ {
				if !row[z] {
					continue
				}
				size := z - y
				if x+size >= height {
					continue
				}
				if grid[x+size][y] && grid[x+size][z] {
					count++
					if useSample > 0 {
						fmt.Printf("Square at (%d,%d) (%d,%d) (%d,%d) (%d,%d)\n", y, x, z, x, y, x+size, z, x+size)
					}
				}
			}

			// Angled squares
			for h := x + 1; h < height; h++ {
				for z := y + 1; z < width; z++ {
					if !grid[h][z] {
						continue
					}
					sh, sw := h-x, z-y

					x1, y1 := h+sw, z-sh
					if x1 >= height || y1 < 0 || !grid[x1][y1] {
						continue
					}

					x2, y2 := x+sw, y-sh
					if x2 >= height || y2 < 0 || !grid[x2][y2] {
						continue
					}

					count++
					if useSample > 0 {
						fmt.Printf("Square at (%d,%d) (%d,%d) (%d,%d) (%d,%d)\n", y, x, z, h, y1, x1, y2, x1)
					}

				}
			}

		}
	}

	fmt.Println("---")
	fmt.Println("Squares:", count)

}
