package main

import (
	"bufio"
	"fmt"
	"image"
	"iter"
	"log"
	"os"
)

// see Python's itertools.combinations
func combinations[T any](pool []T,  r int) iter.Seq[[]T] {
	if r < 0 {
		panic("negative combo size")
	}
	return func(yield func([]T) bool) {
		n := len(pool)
		if r > n {
			return
		}
		indices := make([]int, r)
		for i := range indices {
			indices[i] = i
		}
		for {
			choice := make([]T, r)
			for i, j := range indices {
				choice[i] = pool[j]
			}
			if !yield(choice) {
				return
			}
			i := r - 1
			for i >= 0 && indices[i] == i+n-r {
				i--
			}
			if i < 0 {
				return
			}
			indices[i]++
			for j := i + 1; j < r; j++ {
				indices[j] = indices[j-1] + 1
			}
		}
	}
}

func main() {
	var points []image.Point
	trees := make(map[image.Point]bool)

	s := bufio.NewScanner(os.Stdin)
	for y := 0; s.Scan(); y++ {
		for x, cell := range s.Bytes() {
			if cell == '#' {
				p := image.Pt(x, y)
				points = append(points, p)
				trees[p] = true
			}
		}
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	var p1, p2 int

	for pair := range combinations(points, 2) {
		p, q := pair[0], pair[1]
		vec := q.Sub(p)
		if vec.X <= 0 {
			continue
		}
		rot90 := image.Pt(-vec.Y, vec.X) // rotate 90
		if trees[p.Add(rot90)] && trees[q.Add(rot90)] {
			p2++
			if vec.Y == 0 {
				p1++
			}
		}
	}
	fmt.Printf("Part 1: %d\nPart 2: %d\n", p1, p2)
}
