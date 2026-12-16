package main

import (
	"fmt"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"
)

func iterate(funcs map[int](func(int) int), values map[int]bool) map[int]bool {
	newgen := map[int]bool{}
	for v, _ := range values {
		newgen[v] = true // we keep the old gen values
		for _, op := range funcs {
			result := op(v)
			if result < 10000 { // four-digit limit
				newgen[result] = true
			}
		}
	}
	return newgen
}
func results(funcs map[int](func(int) int), generations int) int {
	set := map[int]bool{0: true}
	for {
		newset := iterate(funcs, set)
		if len(newset) == len(set) {
			break
		}
		set = newset
	}
	sum := 0
	for k, _ := range set {
		sum += k
	}
	return sum
}

func main() {

	funcs := map[int](func(int) int){
		0: func(i int) int { return i / 10 },                               // bksp
		1: func(i int) int { return i*10 + 9 },                             // [9]
		2: func(i int) int { return atoi(strconv.FormatInt(int64(i), 8)) }, // oct
		3: func(i int) int { return i * 6 },                                // *6
		4: func(i int) int { return i*10 + 8 },                             // 8
		5: func(i int) int { return i / 2 },                                // /2
		6: func(i int) int { return i * 7 },                                // *7
		7: func(i int) int {
			return atoi(
				strings.ReplaceAll(
					strconv.FormatInt(int64(i), 10),
					"1", "9"))
		}, // 1->9
		8: func(i int) int {
			return atoi(
				strings.ReplaceAll(
					strconv.FormatInt(int64(i), 10),
					"0", "5"))
		}, // 0->5
	}

	fmt.Printf("%d\n", results(funcs, 3))
}

// absolute value
func abs[V Number](i V) V {
	return max(i, -i)
}

var (
	north = loc{-1, 0}
	east  = loc{0, 1}
	west  = loc{0, -1}
	south = loc{1, 0}
)

var dirs = []loc{north, south, east, west}

// location in a grid
type loc = struct {
	r int
	c int
}

func add(i, j loc) loc {
	return loc{i.r + j.r, i.c + j.c}
}

type point = []float64

// manhattan distance
func mdist[S Number](p1, p2 []S) S {
	if len(p1) != len(p2) {
		log.Fatalf("mismatched dimensions in %v, %v", p1, p2)
	}
	var dist S
	for i := range p1 {
		dist += abs(p1[i] - p2[i])
	}
	return dist
}

// euclidean distance
func dist[S Number](p1, p2 []S) float64 {
	if len(p1) != len(p2) {
		log.Fatalf("mismatched dimensions in %v, %v", p1, p2)
	}
	var squares S
	for i := range p1 {
		diff := (p1[i] - p2[i])
		squares += diff * diff
	}
	return math.Sqrt(float64(squares))
}

// return all ints in a string of text
func ints(s string) []int {
	re := regexp.MustCompile(`-?\b\d+\b`)
	intss := re.FindAllString(s, -1)
	ints := make([]int, len(intss))
	for i := 0; i < len(ints); i++ {
		ints[i] = atoi(intss[i])
	}
	return ints
}

// return all floats in a string of text
func floats(s string) []float64 {
	re := regexp.MustCompile(`-?\d+(\.\d+)?`)
	intss := re.FindAllString(s, -1)
	floats := make([]float64, len(intss))
	for i := 0; i < len(floats); i++ {
		f, err := strconv.ParseFloat(intss[i], 64)
		if err != nil {
			log.Fatalf("not an float: %q", s)
		}
		floats[i] = f
	}
	return floats
}

// cheap atoi
func atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("not an int: %q", s)
	}
	return i
}

// greatest common divisor
func gcd(values ...int) int {
	if len(values) == 0 {
		panic("no value in gcd function")
	}
	gcd := values[0]
	for _, i := range values[1:] {
		gcd = gcd_(gcd, i)
	}
	return gcd
}

func gcd_(a, b int) int {
	if b == 0 {
		return a
	}
	return gcd_(b, a%b)
}

func lcm(values ...int) int {
	if len(values) == 0 {
		panic("no value in lcm function")
	}
	lcm := values[0]
	for _, i := range values[1:] {
		lcm = lcm_(lcm, i)
	}
	return lcm
}

func lcm_(a, b int) int {
	return a / gcd_(a, b) * b
}

func multiply(values ...int) int {
	if len(values) == 0 {
		log.Fatalf("no value in sum function")
	}

	product := 1
	for _, value := range values {
		product *= value
	}
	return product
}

func sum(values ...int) int {
	if len(values) == 0 {
		panic("no value in sum function")
	}

	sum := 0
	for _, value := range values {
		sum += value
	}
	return sum
}

// Types from constraints package
type (
	Signed interface {
		~int | ~int8 | ~int16 | ~int32 | ~int64
	}
	Unsigned interface {
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
	}
	Integer interface{ Signed | Unsigned }
	Float   interface{ ~float32 | ~float64 }
	Complex interface{ ~complex64 | ~complex128 }
	Number  interface{ Integer | Float }
	Ordered interface{ Integer | Float | ~string }
)
