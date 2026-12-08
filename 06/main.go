package main

import (
	"bufio"
	"fmt"
	"image"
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

func readGraph() Graph {
	g := make(Graph)
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" {
			continue
		}
		a, b, ok := strings.Cut(line, "-")
		if !ok {
			log.Fatalf("invalid conn: %q", line)
		}
		u := number(a)
		for _, v := range strings.Split(b, ",") {
			g.connect(u, number(v))
		}
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	return g
}

func bfs(g Graph, start int) map[int]int {
	dist := make(map[int]int, len(g))
	dist[start] = 0
	queue := make([]int, 0, len(g))
	queue = append(queue, start)
	for i:= 0; i < len(queue); i++ {
		v := queue[i]
		for _, u := range g[v] {
			if _, ok := dist[u]; !ok {
				dist[u] = dist[v] + 1
				queue = append(queue, u)
			}
		}
	}
	return dist
}

func orient(p image.Point, i int) image.Point {
	if i/4 == 1 {
		p.X = -p.X
	}
	for range i % 4 {
		p = image.Pt(-p.Y, p.X)
	}
	return p
}

func solve(g Graph, q [3]image.Point, target int) (int, image.Point) {
	var corners []int
	for v, neighbors := range g {
		if len(neighbors) == 2 {
			corners = append(corners, v)
		}
	}
	if len(corners) != 4 {
		log.Fatal("expected four corners")
	}
	a := corners[0]
	da := bfs(g, a)
	b := corners[1]
	for _, c := range corners[1:] {
		if da[c] < da[b] {
			b = c
		}
	}
	db := bfs(g, b)
	side := da[b]

	if side%2 != 0 {
		log.Fatal("grid has no unique center")
	}
	var center int
	for v, d := range da {
		if d == side && db[v] == side {
			center = v
			break
		}
	}
	point := func(v int) image.Point {
		d1, ok := da[v]
		if !ok {
			log.Fatalf("unknown light: %d", v)
		}
		x := (d1 - db[v] + side) / 2
		return image.Pt(x, d1-x)
	}
	p1 := point(1)
	u := point(2).Sub(p1)
	v := point(3).Sub(p1)
	w := point(target).Sub(p1)

	for i := range 8 {
		if orient(u, i) == q[1].Sub(q[0]) && orient(v, i) == q[2].Sub(q[0]) {
				return center, q[0].Add(orient(w, i))
			}
	}
	log.Fatal("no matching orientation")
	return 0, image.Point{}
}

func main() {
	g := readGraph()
	q := [3]image.Point{
		image.Pt(47, 30),
		image.Pt(29, 59),
		image.Pt(56, 35),
	}
	p1, p2 := solve(g, q, 2026)
	fmt.Printf("Part 1: %d\n", p1)
	fmt.Printf("Part 2: (%d,%d)\n", p2.X, p2.Y)
}
