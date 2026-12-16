package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"regexp"
	"strconv"
)

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Get the edges from the thing
	neighbors := map[int]map[int]bool{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		i := ints(line)
		light := i[0]
		if neighbors[light] == nil {
			neighbors[light] = map[int]bool{}
		}
		for _, n := range i[1:] {
			neighbors[light][n] = true
			if neighbors[n] == nil {
				neighbors[n] = map[int]bool{}
			}
			neighbors[n][light] = true
		}
	}

	// A little analysis
	buckets := map[int]int{}
	for _, ns := range neighbors {
		buckets[len(ns)]++
	}
	fmt.Printf("%v\n", buckets)

	// Start building the graph
	locationById := map[int]loc{}
	idByLocation := map[loc]int{}

	// Find an element with 2 neighbors and start from there
	target := -1
	for node, ns := range neighbors {
		if len(ns) == 2 {
			target = node
			break
		}
	}
	fmt.Printf("starting with %d\n", target)

	assignToLoc := func(id int, l loc) {
		fmt.Printf("Assigning %d to %v (%d neighbors)\n", id, l, len(neighbors[id]))
		if v, ok := locationById[id]; ok && v != l {
			panic(fmt.Sprintf("Id %d was at location %v, not %v", id, locationById[id], l))
		}
		if v, ok := idByLocation[l]; ok && v != id {
			panic(fmt.Sprintf("Location %v held %d, not %d", l, idByLocation[l], id))
		}
		locationById[id] = l
		idByLocation[l] = id
	}

	assignToLoc(target, loc{0, 0})

	rmin, rmax, cmin, cmax := 0, 0, 0, 0
	placed := map[int]bool{target: true}
	toVisit := []int{target}
	for len(toVisit) > 0 {
		id := toVisit[0]
		loc := locationById[id]
		toVisit = toVisit[1:]
		for n, _ := range neighbors[id] {
			if placed[n] {
				continue
			}
			{
				// Only place if there are two or fewer free neighbors
				freeneighbors := 0
				for neighbor, _ := range neighbors[n] {
					if !placed[neighbor] {
						freeneighbors++
					}
				}
				if freeneighbors > 2 {
					toVisit = append(toVisit, n)
					fmt.Printf("Skipping %d because it has %d free neighbors", n, freeneighbors)
					continue
				}
			}
			for _, dir := range dirs {
				l := add(loc, dir)
				if _, ok := idByLocation[l]; !ok {
					// We could add a node here. Let's see if its already-placed neighbors are correct.
					viable := true
					for neighbor := range neighbors[n] {
						if placed[neighbor] {
							if mdist(locationById[neighbor], l) > 1 {
								viable = false
								break
							}
						}
					}
					if !viable {
						continue
					}
					assignToLoc(n, l)
					placed[n] = true
					toVisit = append(toVisit, n)
					if l.r < rmin {
						rmin = l.r
					}
					if l.r > rmax {
						rmax = l.r
					}
					if l.c < cmin {
						cmin = l.c
					}
					if l.c > cmax {
						cmax = l.c
					}
					break
				}
			}
			if _, ok := placed[n]; !ok {
				panic(fmt.Sprintf("couldn't place %d", n))
			}
		}
	}

	fmt.Printf("grid is %v to %v\n", loc{rmin, cmin}, loc{rmax, cmax})
	fmt.Printf("middle of grid: %d\n", idByLocation[loc{(rmin + rmax) / 2, (cmin + cmax) / 2}])

	// Figure out offsets
	// Pin ID 1 to zero (we'll translate it back later)
	transform := func(l loc) loc {
		return loc{
			l.r - locationById[1].r,
			l.c - locationById[1].c,
		}
	}
	// Flip until 3 lands in the right quadrant
	if transform(locationById[3]).r < 0 {
		old_transform := transform
		transform = func(l loc) loc {
			lprime := old_transform(l)
			// Flip
			return loc{
				-lprime.r,
				lprime.c,
			}
		}
	}
	if transform(locationById[3]).c < 0 {
		old_transform := transform
		transform = func(l loc) loc {
			lprime := old_transform(l)
			// Flip
			return loc{
				lprime.r,
				-lprime.c,
			}
		}
	}
	// Make 2 land correctly with a diagonal flip
	if transform(locationById[2]).c < 0 {
		old_transform := transform
		transform = func(l loc) loc {
			lprime := old_transform(l)
			// Rotate right around origin
			return loc{
				lprime.c,
				lprime.r,
			}
		}
	}

	// Translate back
	old_transform := transform
	transform = func(l loc) loc {
		lprime := old_transform(l)
		// Rotate right around origin
		return loc{
			lprime.r + 47,
			lprime.c + 30,
		}
	}
	fmt.Printf("1: %v\n", transform(locationById[1]))
	fmt.Printf("2: %v\n", transform(locationById[2]))
	fmt.Printf("3: %v\n", transform(locationById[3]))
	fmt.Printf("2026: %v\n", transform(locationById[2026]))
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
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

var dirs = []loc{south, east, north, west}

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
func mdist(p1, p2 loc) int {
	var dist int
	dist += abs(p1.r - p2.r)
	dist += abs(p1.c - p2.c)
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
	re := regexp.MustCompile(`\b\d+\b`)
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
