package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func conflictingDistances(s string) []bool {
	distances := make([]bool, len(s))
	for i := range len(s) {
		if s[i] == '?' {
			continue
		}
		for j := i + 1; j < len(s); j++ {
			if s[j] != '?' && s[i] != s[j] {
				distances[j-i] = true
			}
		}
	}
	return distances
}

func markDivisors(forbidden []bool, d int) {
	for k := 1; k <= d/k; k++ {
		if d%k == 0 {
			forbidden[k] = true
			forbidden[d/k] = true
		}
	}
}

func minimumInstructions(s string) int {
	forbidden := make([]bool, len(s)+1)
	for d, conflict := range conflictingDistances(s) {
		if conflict {
			markDivisors(forbidden, d)
		}
	}
	for p := 1; p <= len(s); p++ {
		if !forbidden[p] {
			return p
		}
	}
	return 0
}

func main() {
	var p1 int
	var barcode strings.Builder
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		line := s.Text()
		p1 += minimumInstructions(line)
		barcode.WriteString(line)
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	p2 := minimumInstructions(barcode.String())
	fmt.Printf("Part 1: %d\n", p1)
	fmt.Printf("Part 2: %d\n", p2)
}
