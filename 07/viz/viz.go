package main

import (
	"bufio"
	"flag"
	"fmt"
	"image"
	"log"
	"math/big"
	"os"
	"sort"
	"strings"
)

type Rule struct {
	text string
	deps []string
	p    image.Point
}

type Program map[string][]Rule

func read() Program {
	g := make(Program)
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) == 0 {
			continue
		}
		if len(f) < 4 || f[1] != "is" {
			log.Fatalf("invalid instruction: %s", s.Text())
		}
		r := Rule{text: strings.Join(f[2:], " ")}
		var coord string
		switch {
		case len(f) == 4 && f[2] == "at":
			coord = f[3]
		case len(f) == 5 && f[3] == "from":
			coord, r.deps = f[2], []string{f[4]}
		case len(f) == 6 && f[2] == "between" && f[4] == "and":
			r.deps = []string{f[3], f[5]}
		default:
			log.Fatalf("invalid instruction: %s", s.Text())
		}
		if coord != "" {
			if _, err := fmt.Sscanf(coord, "%d,%d", &r.p.X, &r.p.Y); err != nil {
				log.Fatal(err)
			}
		}
		g[f[0]] = append(g[f[0]], r)
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	return g
}

func tree(g Program, root string) {
	seen, active := map[string]bool{}, map[string]bool{}
	var walk func(string, string, string)
	walk = func(name, lead, pad string) {
		switch {
		case active[name]:
			fmt.Printf("%s%s [cycle]\n", lead, name)
			return
		case seen[name]:
			fmt.Printf("%s%s [shared]\n", lead, name)
			return
		case len(g[name]) == 0:
			fmt.Printf("%s%s [no direct equation]\n", lead, name)
			return
		}
		seen[name], active[name] = true, true
		rules := g[name]
		if len(rules) == 1 {
			fmt.Printf("%s%s: %s\n", lead, name, rules[0].text)
		} else {
			fmt.Printf("%s%s [%d equations]\n", lead, name, len(rules))
		}
		for i, r := range rules {
			base := pad
			if len(rules) > 1 {
				branch, next := "|-- ", "|   "
				if i == len(rules)-1 {
					branch, next = "`-- ", "    "
				}
				fmt.Printf("%s%s%s\n", pad, branch, r.text)
				base += next
			}
			for j, d := range r.deps {
				branch, next := "|-- ", "|   "
				if j == len(r.deps)-1 {
					branch, next = "`-- ", "    "
				}
				walk(d, base+branch, base+next)
			}
		}
		delete(active, name)
	}
	walk(root, "", "")
}

type Row struct {
	coef map[string]*big.Rat
	rhs  [2]*big.Rat
}

type System map[string]*Row

func rat(n int64) *big.Rat {
	return big.NewRat(n, 1)
}

func row(name string, c int64) *Row {
	return &Row{
		map[string]*big.Rat{name: rat(c)},
		[2]*big.Rat{rat(0), rat(0)},
	}
}

func (r *Row) add(name string, c *big.Rat) {
	v := new(big.Rat).Set(c)
	if old, ok := r.coef[name]; ok {
		v.Add(v, old)
	}
	if v.Sign() == 0 {
		delete(r.coef, name)
	} else {
		r.coef[name] = v
	}
}

func (r *Row) pivot() string {
	p := ""
	for name := range r.coef {
		if p == "" || name < p {
			p = name
		}
	}
	return p
}

func (r *Row) sub(s *Row, c *big.Rat) {
	k := new(big.Rat).Neg(c)
	for name, v := range s.coef {
		r.add(name, new(big.Rat).Mul(v, k))
	}
	for i := range r.rhs {
		r.rhs[i].Add(r.rhs[i], new(big.Rat).Mul(k, s.rhs[i]))
	}
}

func (r *Row) normalize(p string) {
	c := new(big.Rat).Set(r.coef[p])
	for _, v := range r.coef {
		v.Quo(v, c)
	}
	for _, v := range r.rhs {
		v.Quo(v, c)
	}
}

func (s System) reduce(r *Row) string {
	for {
		p := r.pivot()
		b, ok := s[p]
		if !ok {
			return p
		}
		r.sub(b, r.coef[p])
	}
}

func (s System) insert(r *Row) {
	if p := s.reduce(r); p != "" {
		r.normalize(p)
		s[p] = r
	} else if r.rhs[0].Sign() != 0 || r.rhs[1].Sign() != 0 {
		log.Fatal("inconsistent system")
	}
}

func (s System) resolve(name string) ([2]*big.Rat, bool) {
	r := row(name, -1)
	ok := s.reduce(r) == ""
	return r.rhs, ok
}

func equations(g Program) (System, []string) {
	sys := make(System)
	names := make(map[string]bool)
	keys := make([]string, 0, len(g))
	for name := range g {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		names[name] = true
		for _, rule := range g[name] {
			c := int64(1)
			if len(rule.deps) == 2 {
				c = 2
			}
			r := row(name, c)
			r.rhs = [2]*big.Rat{rat(int64(rule.p.X)), rat(int64(rule.p.Y))}
			for _, d := range rule.deps {
				names[d] = true
				r.add(d, rat(-1))
			}
			sys.insert(r)
		}
	}
	keys = keys[:0]
	for name := range names {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	return sys, keys
}

func positions(sys System, names []string) (map[string]image.Point, int) {
	points := make(map[string]image.Point)
	unique := 0
	for _, name := range names {
		p, ok := sys.resolve(name)
		if !ok {
			continue
		}
		unique++
		if !p[0].IsInt() || !p[1].IsInt() || !p[0].Num().IsInt64() || !p[1].Num().IsInt64() {
			continue
		}
		x, y := p[0].Num().Int64(), p[1].Num().Int64()
		if int64(int(x)) != x || int64(int(y)) != y {
			continue
		}
		points[name] = image.Pt(int(x), int(y))
	}
	return points, unique
}

func showPosition(sys System, name string) {
	if p, ok := sys.resolve(name); ok {
		fmt.Printf("%s: %s,%s\n", name, p[0].RatString(), p[1].RatString())
	} else {
		fmt.Printf("%s: not uniquely determined\n", name)
	}
}

type Cell struct {
	n    int
	s, x bool
}

func plot(g Program, w, h int) {
	sys, names := equations(g)
	points, unique := positions(sys, names)
	fmt.Printf("Rank %d/%d; uniquely determined %d; plotted %d integer locations\n", len(sys), len(names), unique, len(points))
	if len(points) == 0 {
		for _, name := range []string{"SHOVEL", "X"} {
			showPosition(sys, name)
		}
		return
	}
	var lo, hi image.Point
	first := true
	for _, p := range points {
		if first {
			lo, hi, first = p, p, false
		}
		lo = image.Pt(min(lo.X, p.X), min(lo.Y, p.Y))
		hi = image.Pt(max(hi.X, p.X), max(hi.Y, p.Y))
	}
	cells := make([]Cell, w*h)
	for name, p := range points {
		x := (p.X - lo.X) * (w - 1) / max(1, hi.X-lo.X)
		y := (hi.Y - p.Y) * (h - 1) / max(1, hi.Y-lo.Y)
		c := &cells[y*w+x]
		c.n++
		c.s = c.s || name == "SHOVEL"
		c.x = c.x || name == "X"
	}
	fmt.Printf("x: %d..%d; y: %d..%d (up)\n", lo.X, hi.X, lo.Y, hi.Y)
	border := "+" + strings.Repeat("-", w) + "+"
	fmt.Println(border)
	for y := 0; y < h; y++ {
		line := make([]byte, w)
		for x := range line {
			c := cells[y*w+x]
			switch {
			case c.s && c.x:
				line[x] = '@'
			case c.s:
				line[x] = 'S'
			case c.x:
				line[x] = 'X'
			case c.n > 1:
				line[x] = '+'
			case c.n == 1:
				line[x] = '.'
			default:
				line[x] = ' '
			}
		}
		fmt.Printf("|%s|\n", line)
	}
	fmt.Println(border)
	fmt.Println(". point  + overlap  S SHOVEL  X target  @ both targets")
	for _, name := range []string{"SHOVEL", "X"} {
		showPosition(sys, name)
	}
}

func main() {
	root := flag.String("tree", "", "show direct instruction references for a location")
	w := flag.Int("width", 72, "plot width")
	h := flag.Int("height", 24, "plot height")
	flag.Parse()
	if *w < 1 || *w > 1000 || *h < 1 || *h > 1000 {
		log.Fatal("width and height must be between 1 and 1000")
	}
	g := read()
	if *root != "" {
		tree(g, *root)
		sys, _ := equations(g)
		showPosition(sys, *root)
		return
	}
	plot(g, *w, *h)
}
