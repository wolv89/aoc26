package day04

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type AocDay4 struct{}

const DIR = "day04/"

func (d AocDay4) Puzzle1(useSample int) {

	datafile := DIR + "data.txt"
	if useSample == 1 {
		datafile = DIR + "sample.txt"
	}

	f, err := os.Open(datafile)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)

	var (
		line  string
		total int
	)

	for scanner.Scan() {

		line = scanner.Text()

		seen := make(map[rune]struct{})
		unique := 0

		for _, c := range line {
			if c == '?' {
				continue
			}
			if _, ok := seen[c]; !ok {
				unique++
				seen[c] = struct{}{}
			}
		}

		if unique <= 1 {
			total++
			if useSample > 0 {
				fmt.Printf("%d | %s\n", unique, line)
			}
			continue
		}

		seq := []byte(line)
		n := len(line)
		w := 2

		for ; w < n; w++ {

			pattern := make([]byte, w)
			copy(pattern, seq)
			valid := true

		check:
			for x := 0; x < n; x += w {
				for y := 0; y < w && x+y < n; y++ {
					if seq[x+y] == '?' || seq[x+y] == pattern[y] {
						continue
					}
					if pattern[y] == '?' {
						pattern[y] = seq[x+y]
						continue
					}
					valid = false
					break check
				}
			}

			if valid {
				if useSample > 0 {
					fmt.Println("   ~", string(pattern))
				}
				break
			}

		}

		total += w

		if useSample > 0 {
			fmt.Printf("%d | %s\n", w, line)
		}

	}

	fmt.Println("---")
	fmt.Println("Total:", total)

}

func (d AocDay4) Puzzle2(useSample int) {

	datafile := DIR + "data.txt"
	if useSample == 1 {
		datafile = DIR + "sample2.txt"
	}

	f, err := os.Open(datafile)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)

	var (
		sb   strings.Builder
		line string
	)

	for scanner.Scan() {

		line = scanner.Text()
		sb.WriteString(line)

	}

	line = sb.String()
	n := len(line)

	seq := []byte(line)
	w := 2

	for ; w < n; w++ {

		pattern := make([]byte, w)
		copy(pattern, seq)
		valid := true

	check:
		for x := 0; x < n; x += w {
			for y := 0; y < w && x+y < n; y++ {
				if seq[x+y] == '?' || seq[x+y] == pattern[y] {
					continue
				}
				if pattern[y] == '?' {
					pattern[y] = seq[x+y]
					continue
				}
				valid = false
				break check
			}
		}

		if valid {
			if useSample > 0 {
				fmt.Println("P:", string(pattern))
			}
			break
		}

	}

	if useSample > 0 {
		fmt.Printf("%d | %s\n", w, line)
	}

	fmt.Println("---")
	fmt.Println("Total:", w)

}
