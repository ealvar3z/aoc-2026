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

func main() {
	const picks = 3
	count := make(map[int64]int64)
	s := bufio.NewScanner(os.Stdin)
	s.Split(bufio.ScanWords)
	for s.Scan() {
		id, err := strconv.ParseInt(s.Text(), 10, 64)
		if err != nil {
			log.Fatal(err)
		}
		count[id]++
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	n := len(count)
	if n < picks {
		log.Fatal("too few ids")
	}

	ids := make([]int64, 0, n)
	for id := range count {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int64) int {
		return cmp.Compare(count[b], count[a])
	})
	if count[ids[picks-1]] == count[ids[picks]] ||
		count[ids[n-picks-1]] == count[ids[n-picks]] {
		log.Fatal("frequency tie at a selection cutoff")
	}

	p1, p2 := int64(1), int64(1)
	for i := range picks {
		p1 *= ids[i]
		p2 *= ids[n-1-i]
	}
	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
