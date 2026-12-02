package main

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
)

// part 1
type ringBuffer struct {
	buckets []byte
	size    int
	pos     int
}

func (r *ringBuffer) seek(token byte) int {
	distance := 0

	for {
		r.pos++
		if r.pos == r.size {
			r.pos = 0
		}
		distance++
		if r.buckets[r.pos] == token {
			break
		}
	}

	return distance
}

func newRingBuffer() *ringBuffer {
	buckets := []byte("roygbv")

	return &ringBuffer{
		buckets: buckets,
		size:    len(buckets),
		pos:     0,
	}
}

func solveOne(program []byte) int {
	// part 1
	ringBuffer := newRingBuffer()
	totalDistance := 0
	for _, waypoint := range program {
		totalDistance += ringBuffer.seek(waypoint)
	}
	return totalDistance
}

// end part 1

// part 2
type waypointMap map[byte]int

func newWaypointMap() waypointMap {
	m := waypointMap{}

	waypoints := []byte("roygbv")
	// start is always at first waypoint
	m[waypoints[0]] = 0
	waypoints = waypoints[1:]

	j := 1
	for _, waypoint := range slices.Backward(waypoints) {
		m[waypoint] = j
		j++
	}

	return m
}

func solveTwo(program []byte) int {
	wpm := newWaypointMap()

	slices.SortFunc(program, func(a byte, b byte) int {
		return cmp.Compare(wpm[a], wpm[b])
	})

	return solveOne(program)
}

// end part 2

func main() {
	f, err := os.Open("input.txt")
	// f, err := os.Open("example.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	raw, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	raw = bytes.TrimSpace(raw)

	// part 1
	fmt.Println(solveOne(slices.Clone(raw)))

	// part 2
	fmt.Println(solveTwo(slices.Clone(raw)))

}
