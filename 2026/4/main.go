package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// part 1

type Barcode string
type Color rune

const (
	ColorAny Color = '?'
)

func (code Barcode) colors() []Color {
	colors := []Color{}
	colorMap := map[Color]bool{}
	for _, c := range code {
		c := Color(c)
		if c == ColorAny {
			continue
		}
		if !colorMap[c] {
			colors = append(colors, c)
			colorMap[c] = true
		}
	}
	return colors
}

func (code Barcode) isRepeating(pattern Barcode) bool {
	size := len(pattern)
	i := 0
	for j := range code {
		if pattern[i] != code[j] {
			return false
		}
		i++
		if i == size {
			i = 0
		}
	}
	return true
}

func (code Barcode) replace(pos int, color Color) Barcode {
	prefix := code[:pos]
	suffix := code[pos+1:]
	return prefix + Barcode(color) + suffix
}

func minInstructions(b Barcode, colors []Color) int {
	for i, c := range b {
		c := Color(c)
		if c == ColorAny {
			min := 0
			for _, repColor := range colors {
				instructions := minInstructions(b.replace(i, repColor), colors)
				if min == 0 || instructions < min {
					min = instructions
				}
			}
			return min
		}
	}

	for i := 1; i < len(b); i++ {
		pattern := b[:i]
		if b.isRepeating(pattern) {
			return i
		}
	}
	return len(b)
}

func solveOne(r io.Reader) int {
	scanner := bufio.NewScanner(r)

	totalInstructions := 0
	for scanner.Scan() {
		barcode := Barcode(strings.TrimSpace(scanner.Text()))
		colors := barcode.colors()

		if len(colors) == 0 {
			totalInstructions++
			continue
		}

		totalInstructions += minInstructions(barcode, colors)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return totalInstructions
}

// part 2

func (code Barcode) isRepeatingFast(pattern Barcode) bool {
	size := len(pattern)
	i := 0
	for j := range code {
		p := Color(pattern[i])
		c := Color(code[j])
		if p != c {
			if c != ColorAny {
				if p == ColorAny {
					pattern = pattern.replace(i, c)
				} else {
					return false
				}
			}
		}
		i++
		if i == size {
			i = 0
		}
	}
	return true
}

func minInstructionsFast(b Barcode) int {
	for i := 1; i < len(b); i++ {
		pattern := b[:i]
		if b.isRepeatingFast(pattern) {
			return len(pattern)
		}
	}
	return -1
}

func solveTwo(r io.Reader) int {
	scanner := bufio.NewScanner(r)

	var barcode strings.Builder
	for scanner.Scan() {
		barcode.WriteString((strings.TrimSpace(scanner.Text())))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return minInstructionsFast(Barcode(barcode.String()))
}

func main() {
	f, err := os.Open("input.txt")
	// f, err := os.Open("example.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// part 1
	// fmt.Println(solveOne(f))

	// part 2
	fmt.Println(solveTwo(f))

}
