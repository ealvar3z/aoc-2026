package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Graph map[int][]int

func number(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return n
}

func (g Graph) connect(u, v int) {
	g[u] = append(g[u], v)
	g[v] = append(g[v], u)
}

func center(g Graph) int {
	seen := make(map[int]bool)
	var queue []int
	var last int

	for v, neighbors := range g {
		if len(neighbors) < 4 {
			queue = append(queue, v)
			seen[v] = true
		}
	}

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		last = v

		for _, u := range g[v] {
			if !seen[u] {
				seen[u] = true
				queue = append(queue, u)
			}
		}
	}
	return last
}

func main() {
	g := make(Graph)
	s := bufio.NewScanner(os.Stdin)

	for s.Scan() {
		a, b, ok := strings.Cut(s.Text(), "-")
		if !ok {
			log.Fatalf("invalid connection: %q", s.Text())
		}
		u := number(a)
		for _, v := range strings.Split(b, ",") {
			g.connect(u, number(v))
		}
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Part 1: %d\n", center(g))
}
