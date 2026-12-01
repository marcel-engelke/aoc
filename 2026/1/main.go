package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type item struct {
	id    int64
	count int
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	idMap := make(map[int64]int)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		id, err := strconv.ParseInt(scanner.Text(), 10, 64)
		if err != nil {
			log.Fatal(err)
		}

		idMap[id] = idMap[id] + 1
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	itemList := make([]*item, len(idMap))

	i := 0
	for id, count := range idMap {
		itemList[i] = &item{id: id, count: count}
		i++
	}

	slices.SortFunc(itemList, func(a *item, b *item) int {
		return cmp.Compare(b.count, a.count)
	})

	// part 1
	fmt.Println(itemList[0].id * itemList[1].id * itemList[2].id)

	// part 2
	l := len(itemList)
	fmt.Println(itemList[l-1].id * itemList[l-2].id * itemList[l-3].id)
}
