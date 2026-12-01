package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

type direction string

const (
	left  direction = "L"
	right direction = "R"
)

type dial struct {
	pos     int64
	buckets []int
}

func (d *dial) rotate(dir direction, amount int64) {
	if dir == left {
		amount = amount * -1
	}

	d.pos += amount
	for d.pos > 99 {
		d.pos -= 100
	}
	for d.pos < 0 {
		d.pos += 100
	}

	d.buckets[d.pos] += 1
}

func (d *dial) rotatePartTwo(dir direction, amount int64) {
	var incr int64 = 1
	if dir == left {
		incr = -1
	}

	for range amount {
		d.pos += incr
		if d.pos > 99 {
			d.pos -= 100
		} else if d.pos < 0 {
			d.pos += 100
		}
		d.buckets[d.pos] += 1
	}
}

func newDial() *dial {
	return &dial{pos: 50, buckets: make([]int, 100)}
}

func main() {
	// f, err := os.Open("example.txt")
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	d := newDial()
	d2 := newDial()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		l := scanner.Text()
		dir := direction(l[0])

		amount, err := strconv.ParseInt(l[1:], 10, 64)
		if err != nil {
			log.Fatal(err)
		}

		d.rotate(dir, amount)
		d2.rotatePartTwo(dir, amount)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// part 1
	fmt.Println(d.buckets[0])
	// part 2
	fmt.Println(d2.buckets[0])
}
