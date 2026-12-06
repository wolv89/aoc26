package day05

import (
	"fmt"
	"strconv"
	"strings"
)

type Button interface {
	Press(int) int
	Print() string
}

type AppendButton struct {
	value int
}

func (b AppendButton) Press(x int) int {
	return (x * 10) + b.value
}

func (b AppendButton) Print() string {
	return fmt.Sprintf("[%d]", b.value)
}

type MultiplyButton struct {
	value int
}

func (b MultiplyButton) Press(x int) int {
	return x * b.value
}

func (b MultiplyButton) Print() string {
	return fmt.Sprintf("[*%d]", b.value)
}

type DivideButton struct {
	value int
}

func (b DivideButton) Press(x int) int {
	return x / b.value
}

func (b DivideButton) Print() string {
	return fmt.Sprintf("[/%d]", b.value)
}

type ReplaceButton struct {
	from, to string
}

func (b ReplaceButton) Press(x int) int {

	str := fmt.Sprintf("%d", x)
	str = strings.ReplaceAll(str, b.from, b.to)

	// Safe as houses
	res, _ := strconv.Atoi(str)
	return res

}

func (b ReplaceButton) Print() string {
	return fmt.Sprintf("[%s->%s]", b.from, b.to)
}

type OctalButton struct{}

func (b OctalButton) Press(x int) int {

	result, place := 0, 1
	for x != 0 {
		result += (x % 8) * place
		x /= 8
		place *= 10
	}
	return result

}

func (b OctalButton) Print() string {
	return "[oct]"
}

type BackspaceButton struct{}

func (b BackspaceButton) Press(x int) int {
	return x / 10
}

func (b BackspaceButton) Print() string {
	return "[bksp]"
}
