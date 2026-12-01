package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

func invalidPartOne(id int) bool {
	idStr := strconv.Itoa(id)
	if len(idStr)&1 == 1 {
		return false
	}

	l := len(idStr)

	return idStr[0:l/2] == idStr[l/2:]
}

func invalidPartTwo(id int) bool {
	idStr := strconv.Itoa(id)

	for step := 1; step <= len(idStr)/2; step++ {
		if len(idStr)%step != 0 {
			continue
		}

		base := idStr[0:step]

		invalid := true
		for pos := step; pos <= len(idStr)-step; pos += step {
			cmp := idStr[pos : pos+step]
			if base != cmp {
				invalid = false
				break
			}
		}

		if invalid {
			return true
		}
	}

	return false

}

func main() {
	// f, err := os.Open("example.txt")
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	raw, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	raw = bytes.TrimSpace(raw)

	invalid := []int{}
	invalid2 := []int{}

	for idRange := range bytes.SplitSeq(raw, []byte(",")) {
		idr := bytes.Split(idRange, []byte("-"))

		start, err := strconv.Atoi(string(idr[0]))
		if err != nil {
			log.Fatal(err)
		}
		end, err := strconv.Atoi(string(idr[1]))
		if err != nil {
			log.Fatal(err)
		}

		for id := start; id <= end; id++ {
			if invalidPartOne(id) {
				invalid = append(invalid, id)
			}
			if invalidPartTwo(id) {
				invalid2 = append(invalid2, id)
			}
		}
	}

	// part one
	{
		sum := 0
		for _, i := range invalid {
			sum += i
		}
		fmt.Println(sum)
	}

	// part two
	{
		sum := 0
		for _, i := range invalid2 {
			sum += i
		}
		fmt.Println(sum)
	}
}
