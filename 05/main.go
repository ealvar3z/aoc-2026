package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
)

// types
type transition func(value, a, b string) string
type button struct {
	apply transition
	a, b string
}
// operations
func decimal(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || n.Sign() < 0 {
		log.Fatalf("invalid number: %q", s)
	}
	return n
}

func normalize(s string) string {
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0"
	}
	return s
}

func appendDigits(value, a, _ string) string {
	return normalize(value + a)
}

func multiply(value, a, _ string) string {
	n := decimal(value)
	return n.Mul(n, decimal(a)).String()
}

func divide(value, a, _ string) string {
	n := decimal(value)
	return n.Quo(n, decimal(a)).String()
}

func replace(value, a, b string) string {
	return normalize(strings.ReplaceAll(value, a, b))
}

func octal(value, _, _ string) string {
	return decimal(value).Text(8)
}

func backspace(value, _, _ string) string {
	return normalize(value[:len(value)-1])
}

var transitions = map[string]transition{
	"append": 	appendDigits,
	"*":		multiply,
	"/":		divide,
	"->":		replace,
	"oct":		octal,
	"bksp":		backspace,
}


// transformations

func tokenize(s string) (op, a, b string) {
	switch {
	case strings.Contains(s, "->"):
		a, b, _ = strings.Cut(s, "->")
		return "->", a, b
	case strings.HasPrefix(s, "*") ||
		strings.HasPrefix(s, "/"):
		return s[:1], s[1:], ""
	case s == "oct" || s == "bksp":
		return s, "", ""
	default:
		return "append", s, ""}
}


func parseButton(s string) button {
	op, a, b := tokenize(strings.Trim(s, "[]"))
	return button{transitions[op], a, b}
}

func reachable(buttons []button, presses, digits int) map[string]bool {
	seen := map[string]bool{"0": true}
	values := []string{"0"}

	for depth := 0; len(values) > 0 &&
		(presses < 0 || depth < presses); depth++ {
		var next []string 
		for _, v := range values {
			for _, b := range buttons {
				state := b.apply(v, b.a, b.b)
				if digits > 0 && len(state) > digits {
					continue
				}
				if !seen[state] {
					seen[state] = true
					next = append(next, state)
				}
			}
		}
		values = next
	}
	return seen
}

func sum(states map[string]bool) *big.Int {
	total := new(big.Int)
	for state := range states {
		total.Add(total, decimal(state))
	}
	return total
}

func main() {
	var buttons []button
	s := bufio.NewScanner(os.Stdin)
	s.Split(bufio.ScanWords)

	for s.Scan() {
		buttons = append(buttons, parseButton(s.Text()))
	}
	if err := s.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("P1: %s\n", sum(reachable(buttons, 3, 0)))
	fmt.Printf("P2: %s\n", sum(reachable(buttons, -1, 4)))
}

