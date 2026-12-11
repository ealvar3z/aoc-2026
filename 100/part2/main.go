package main

import (
	"fmt"
	"image"
	"io"
	"math"
	"math/big"
	"os"
	"strings"
)

var directions = [...]image.Point{
	{0, -1}, {0, 1}, {-1, 0}, {1, 0},
}

type maze struct {
	goal int
	move [][4]int
	prev [][4][]int
}

type product struct {
	mazes []maze
	stride []int
	size, goal int
}

type pattern struct {
	robots []int
	dist []int
}

func compile(rows []string) []maze {
	grid := image.NewGray(image.Rect(0, 0, len(rows[0]), len(rows)))
	var starts []image.Point
	shelters := 0

	for y, row := range rows {
		if len(row) != grid.Rect.Dx() {
			panic("nonrectangular grid")
		}
		copy(grid.Pix[y*grid.Stride:], row)

		for x := range row {
			switch row[x] {
			case '@':
				starts = append(starts, image.Pt(x, y))
			case 'S':
				shelters++
			case '.', '#':
			default:
				panic("invalid tile")
			}
		}
	}

	if len(starts) != shelters || shelters == 0 {
		panic("invalid robot and shelter counts")
	}

	var mazes []maze
	for _, start := range starts {
		mazes = append(mazes, component(grid, start))
	}
	return mazes
}

func component(grid *image.Gray, start image.Point) maze {
	cells := []image.Point{start}
	index := map[image.Point]int{start: 0}

	for head := 0; head < len(cells); head++ {
		for _, d := range directions {
			p := cells[head].Add(d)
			if !p.In(grid.Rect) || grid.GrayAt(p.X, p.Y).Y == '#' {
				continue
			}
			if _, ok := index[p]; !ok {
				index[p] = len(cells)
				cells = append(cells, p)
			}
		}
	}

	m := maze{
		goal: -1,
		move: make([][4]int, len(cells)),
		prev: make([][4][]int, len(cells)),
	}

	for i, p := range cells {
		switch grid.GrayAt(p.X, p.Y).Y {
		case '@':
			if i != 0 {
				panic("multiple robots in component")
			}
		case 'S':
			if m.goal >= 0 {
				panic("multiple shelters in component")
			}
			m.goal = i
		}

		for d, offset := range directions {
			next, ok := index[p.Add(offset)]
			if !ok {
				next = i
			}
			m.move[i][d] = next
			m.prev[next][d] = append(m.prev[next][d], i)
		}
	}

	if m.goal < 0 {
		panic("missing shelter")
	}
	return m
}

func compose(mazes []maze) product {
	p := product{
		mazes: mazes,
		stride: make([]int, len(mazes)),
		size: 1,
	}

	for i, m := range mazes {
		if p.size > math.MaxInt/len(m.move) {
			panic("product exceeds integer capacity")
		}
		p.stride[i] = p.size
		p.goal += m.goal * p.size
		p.size *= len(m.move)
	}
	return p
}

func (p product) position(state, robot int) int {
	return state / p.stride[robot] % len(p.mazes[robot].move)
}

func (p product) broadcast(state, direction int) int {
	next := 0
	for i, m := range p.mazes {
		next += m.move[p.position(state, i)][direction] * p.stride[i]
	}
	return next
}

func (p product) predecessors(state, direction int, yield func(int)) {
	var walk func(int, int)

	walk = func(robot, previous int) {
		if robot == len(p.mazes) {
			yield(previous)
			return
		}

		pos := p.position(state, robot)
		for _, v := range p.mazes[robot].prev[pos][direction] {
			walk(robot+1, previous+v*p.stride[robot])
		}
	}

	walk(0, 0)
}

func distances(p product) []int {
	dist := make([]int, p.size)
	dist[p.goal] = 1
	queue := []int{p.goal}

	for head := 0; head < len(queue); head++ {
		state := queue[head]

		for d := range directions {
			p.predecessors(state, d, func(prev int) {
				if dist[prev] == 0 {
					dist[prev] = dist[state] + 1
					queue = append(queue, prev)
				}
			})
		}
	}

	return dist
}

func patterns(mazes []maze) []pattern {
	const tripleLimit = 1 << 16
	var result []pattern

	add := func(robots ...int) {
		var subset []maze
		for _, i := range robots {
			subset = append(subset, mazes[i])
		}

		p := compose(subset)
		if len(robots) == 3 && p.size > tripleLimit {
			return
		}

		result = append(result, pattern{
			robots: robots,
			dist: distances(p),
		})
	}

	for i := range mazes {
		for j := i + 1; j < len(mazes); j++ {
			add(i, j)

			for k := j + 1; k < len(mazes); k++ {
				add(i, j, k)
			}
		}
	}

	return result
}

func (p product) project(state int, robots []int) int {
	index, stride := 0, 1

	for _, i := range robots {
		index += p.position(state, i) * stride
		stride *= len(p.mazes[i].move)
	}

	return index
}

func (p product) bound(state int, patterns []pattern) int {
	bound := 0

	for _, q := range patterns {
		d := q.dist[p.project(state, q.robots)]

		if d == 0 {
			return -1
		}
		bound = max(bound, d-1)
	}

	return bound
}

func search(p product, patterns []pattern) int {
	limit := p.bound(0, patterns)
	if limit < 0 {
		panic("unsolvable region")
	}

	seen := make(map[int]int)

	for {
		clear(seen)
		nextLimit := math.MaxInt
		answer := -1

		var visit func(int, int) bool

		visit = func(state, depth int) bool {
			if previous, ok := seen[state]; ok && previous <= depth {
				return false
			}
			seen[state] = depth

			h := p.bound(state, patterns)
			if h < 0 {
				return false
			}

			if depth+h > limit {
				nextLimit = min(nextLimit, depth+h)
				return false
			}

			if state == p.goal {
				answer = depth
				return true
			}

			for d := range directions {
				next := p.broadcast(state, d)
				if next != state && visit(next, depth+1) {
					return true
				}
			}

			return false
		}

		if visit(0, 0) {
			return answer
		}
		if nextLimit == math.MaxInt {
			panic("unsolvable region")
		}

		limit = nextLimit
	}
}

func solve(mazes []maze) int {
	p := compose(mazes)

	if len(mazes) <= 2 || p.size <= 1<<16 {
		d := distances(p)[0]
		if d == 0 {
			panic("unsolvable region")
		}
		return d - 1
	}

	return search(p, patterns(mazes))
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	input := strings.ReplaceAll(string(data), "\r\n", "\n")
	regions := strings.Split(strings.TrimSpace(input), "\n\n")
	results := make(chan int)

	for i, region := range regions {
		go func(i int, region string) {
			cost := solve(compile(strings.Split(region, "\n")))
			fmt.Fprintf(os.Stderr, "region %d: %d\n", i+1, cost)
			results <- cost
		}(i, region)
	}

	total := big.NewInt(1)
	for range regions {
		total.Mul(total, big.NewInt(int64(<-results)))
	}

	fmt.Println(total)
}
