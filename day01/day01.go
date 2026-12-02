package day01

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type AocDay1 struct{}

const DIR = "day01/"

func (d AocDay1) Puzzle1(useSample int) {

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
		counts [999]int
		line   string
	)

	for scanner.Scan() {

		line = scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		counts[num]++

	}

	type Num struct {
		val, freq int
	}

	nums := make([]Num, 0)

	for n, c := range counts {
		if c == 0 {
			continue
		}
		nums = append(nums, Num{val: n, freq: c})
	}

	slices.SortFunc(nums, func(a, b Num) int {
		return cmp.Compare(b.freq, a.freq)
	})

	calc := 1

	for i := range 3 {
		calc *= nums[i].val
	}

	fmt.Println("Total:", calc)

}

func (d AocDay1) Puzzle2(useSample int) {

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
		counts [999]int
		line   string
	)

	for scanner.Scan() {

		line = scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		counts[num]++

	}

	type Num struct {
		val, freq int
	}

	nums := make([]Num, 0)

	for n, c := range counts {
		if c == 0 {
			continue
		}
		nums = append(nums, Num{val: n, freq: c})
	}

	// Same, same but different
	slices.SortFunc(nums, func(a, b Num) int {
		return cmp.Compare(a.freq, b.freq)
	})

	calc := 1

	for i := range 3 {
		calc *= nums[i].val
	}

	fmt.Println("Total:", calc)

}
