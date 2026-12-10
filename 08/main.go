package main

import (
	"fmt"
	"log"
	"math/bits"
	"os"
	"sort"
)

func step(d int) int {
	return 1 + sort.Search(d, func(i int) bool {
		n := uint64(i) + 1
		hi, lo := bits.Mul64(n, n+1)
		return hi != 0 || lo >= 2*uint64(d)
	})
}

func triangular(n int) uint64 {
	u := uint64(n)
	if u%2 == 0 {
		return (u / 2) * (u + 1)
	}
	return u * ((u + 1) / 2)
}

func at(seed string, p int) byte {
	m := len(seed)
	for p > m {
		d := p - m
		n := step(d)
		p = n + int(triangular(n)-uint64(d))
	}
	return seed[p-1]
}

func password(seed string, start, length int) string {
	p := make([]byte, length)
	for i := range p {
		p[i] = at(seed, start+i)
	}
	return string(p)
}

func main() {
	var seed string
	var start, length int

	_, err := fmt.Fscanf(os.Stdin,
		"Seed: %s\nPassword start: %d\nPassword length: %d",
		&seed, &start, &length)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Part 1: %s\n", password(seed, start, length))
	fmt.Printf("Part 2: %s\n", password(seed, start+100_000_000_000_000, length))
}
