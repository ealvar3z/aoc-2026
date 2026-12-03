package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

const colors = "roygbv"
const n = len(colors)

func delta(from, to int) int {
    return (to-from+n-1)%n+1
}

func main() {
    var count [n]int
    var p1, p2 int

	s := bufio.NewScanner(os.Stdin)
	s.Split(bufio.ScanBytes)

	for s.Scan() {
		c := s.Bytes()[0]
		if c == '\n' || c == '\r' {
			continue
		}
		to := strings.IndexByte(colors, c)
		if to < 0 {
			log.Fatalf("invalid color: %q", c)
		}
		count[to]++
		p1 += delta(p1%n, to)
	}
	total := 0
    for i, k := range count {
    	fmt.Printf("%c: %d\n", colors[i], k)
    	total += k
    }
    fmt.Printf("Total: %d\n", total)
    fmt.Printf("Final color: %c\n", colors[p1%n])
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	for i := range n {
	    to := (n - i) % n
	    k := count[to]
	    if k == 0 {
	        continue
	    }
	    p2 += delta(p2%n, to) + (k-1)*n
	}

	fmt.Printf("Part 1: %d\n", p1)
	fmt.Printf("Part 2: %d\n", p2)
}
