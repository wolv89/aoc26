package day05

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type AocDay5 struct{}

const DIR = "day05/"

func (d AocDay5) Puzzle1(useSample int) {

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
		ok    bool
	)

	for scanner.Scan() {
		line = scanner.Text()
	}

	rawButtons := strings.Split(line, " ")
	buttons := make([]Button, 0, len(rawButtons))

	for _, rawb := range rawButtons {
		buttons = append(buttons, parseButton(rawb))
	}

	seen := make(map[int]struct{})

	for _, btn := range buttons {

		a := 0
		a = btn.Press(a)
		if a == 0 {
			continue
		}

		if _, ok = seen[a]; !ok {
			seen[a] = struct{}{}
			total += a
			if useSample > 0 {
				fmt.Printf("%d: %s\n", a, btn.Print())
			}
		}

		for _, btn2 := range buttons {

			b := btn2.Press(a)

			if _, ok = seen[b]; !ok {
				seen[b] = struct{}{}
				total += b
				if useSample > 0 {
					fmt.Printf("%d: %s%s\n", b, btn.Print(), btn2.Print())
				}
			}

			for _, btn3 := range buttons {

				c := btn3.Press(b)

				if _, ok = seen[c]; !ok {
					seen[c] = struct{}{}
					total += c
					if useSample > 0 {
						fmt.Printf("%d: %s%s%s\n", c, btn.Print(), btn2.Print(), btn3.Print())
					}
				}

			}

		}

	}

	fmt.Println("")
	fmt.Println("Total:", total)

}

func parseButton(input string) Button {

	input = strings.Trim(input, "[]")

	if input == "oct" {
		return OctalButton{}
	} else if input == "bksp" {
		return BackspaceButton{}
	} else if input[0] == '*' {
		input = strings.TrimLeft(input, "*")
		val, _ := strconv.Atoi(input)
		return MultiplyButton{
			value: val,
		}
	} else if input[0] == '/' {
		input = strings.TrimLeft(input, "/")
		val, _ := strconv.Atoi(input)
		return DivideButton{
			value: val,
		}
	} else if strings.Contains(input, "->") {
		parts := strings.Split(input, "->")
		return ReplaceButton{
			from: parts[0],
			to:   parts[1],
		}
	}

	val, _ := strconv.Atoi(input)

	return AppendButton{
		value: val,
	}

}

func (d AocDay5) Puzzle2(useSample int) {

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
		seen  [10_000]bool
		line  string
		total int
	)

	for scanner.Scan() {
		line = scanner.Text()
	}

	rawButtons := strings.Split(line, " ")
	buttons := make([]Button, 0, len(rawButtons))

	for _, rawb := range rawButtons {
		buttons = append(buttons, parseButton(rawb))
	}

	var pressAgain func(int)
	pressAgain = func(x int) {

		seen[x] = true
		for _, btn := range buttons {

			next := btn.Press(x)
			if next != 0 && next <= 9999 && !seen[next] {
				pressAgain(next)
			}

		}

	}

	for _, button := range buttons {

		start := button.Press(0)
		if start == 0 {
			continue
		}

		pressAgain(start)

	}

	for x, s := range seen {
		if s {
			total += x
		}
	}

	fmt.Println("")
	fmt.Println("Total:", total)

}
