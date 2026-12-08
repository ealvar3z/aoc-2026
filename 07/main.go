package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
)

type Row struct {
	coef map[string]*big.Rat
	rhs  [2]*big.Rat
}

// row-echelon basis, indexed by pivot var
type System map[string]*Row

// gaussian elimination could have fractions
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

func (s System) resolve(name string) [2]*big.Rat {
	r := row(name, -1)
	if p := s.reduce(r); p != "" {
		log.Fatalf("%s: not uniquely determined", name)
	}
	return r.rhs
}

func coordinates(r *Row, text string) {
	var x, y int64
	if _, err := fmt.Sscanf(text, "%d,%d", &x, &y); err != nil {
		log.Fatal(err)
	}
	r.rhs = [2]*big.Rat{rat(x), rat(y)}
}

func parse(line string) *Row {
	f := strings.Fields(line)
	switch len(f) {
	case 4:
		r := row(f[0], 1)
		coordinates(r, f[3])
		return r
	case 5:
		r := row(f[0], 1)
		r.add(f[4], rat(-1))
		coordinates(r, f[2])
		return r
	case 6:
		r := row(f[0], 2)
		r.add(f[3], rat(-1))
		r.add(f[5], rat(-1))
		return r
	}
	log.Fatalf("invalid instruction: %q", line)
	return nil
}

func main() {
	sys := make(System)
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		if strings.TrimSpace(s.Text()) != "" {
			sys.insert(parse(s.Text()))
		}
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	for i, name := range []string{"SHOVEL", "X"} {
		p := sys.resolve(name)
		fmt.Printf("Part %d: %s,%s\n",
			i+1, p[0].RatString(), p[1].RatString())
	}
}
