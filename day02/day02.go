package day02

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type AocDay2 struct{}

const DIR = "day02/"

const SEQ = "roygbv"

var DIST [6][6]int
var LOOKUP = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func init() {

	var i, j int

	for i = range 6 {
		for j = range 6 {
			DIST[i][j] = 1 + (5+j-i)%6
		}
	}

}

func (d AocDay2) Puzzle1(useSample int) {

	datafile := DIR + "data.txt"
	if useSample == 1 {
		datafile = DIR + "sample.txt"
	} else if useSample == 2 {
		datafile = DIR + "sample2.txt"
	} else if useSample == 3 {
		datafile = DIR + "sample3.txt"
	} else if useSample == 4 {
		datafile = DIR + "sample4.txt"
	}

	f, err := os.Open(datafile)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)

	var (
		line     string
		waypoint int
		distance int
	)

	for scanner.Scan() {
		line = scanner.Text()
	}

	for i := range line {

		next := line[i]
		w := LOOKUP[next]

		if useSample > 0 {
			fmt.Println("\t", waypoint, w, DIST[waypoint][w], distance)
		}

		distance += DIST[waypoint][w]
		waypoint = w

	}

	fmt.Println("---")
	fmt.Println("Distance:", distance)

}

func (d AocDay2) Puzzle2(useSample int) {

	datafile := DIR + "data.txt"
	if useSample == 1 {
		datafile = DIR + "sample5.txt"
	} else if useSample == 2 {
		datafile = DIR + "sample6.txt"
	} else if useSample == 3 {
		datafile = DIR + "sample7.txt"
	} else if useSample == 4 {
		datafile = DIR + "sample8.txt"
	}

	f, err := os.Open(datafile)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)

	var (
		freq     [6]int
		line     string
		waypoint int
		distance int
		sb       strings.Builder
	)

	for scanner.Scan() {
		line = scanner.Text()
	}

	for i := range line {
		x := LOOKUP[line[i]]
		freq[x]++
	}

	sb.Grow(len(line))

	for range freq[0] {
		sb.WriteByte('r')
	}
	for range freq[5] {
		sb.WriteByte('v')
	}
	for range freq[4] {
		sb.WriteByte('b')
	}
	for range freq[3] {
		sb.WriteByte('g')
	}
	for range freq[2] {
		sb.WriteByte('y')
	}
	for range freq[1] {
		sb.WriteByte('o')
	}

	line = sb.String()
	if useSample > 0 {
		fmt.Println(line)
	}

	for i := range line {

		next := line[i]
		w := LOOKUP[next]

		if useSample > 0 {
			fmt.Println("\t", waypoint, w, DIST[waypoint][w], distance)
		}

		distance += DIST[waypoint][w]
		waypoint = w

	}

	fmt.Println("---")
	fmt.Println("Distance:", distance)

}
