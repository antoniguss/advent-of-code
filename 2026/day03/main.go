package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strings"

	"github.com/antoniguss/advent-of-code/util"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input,"\n")
	if len(input)==0 {
		panic("empty input.txt file")
	}
}

func main() {
	part := flag.Int("part", 1, "part 1 or 2")
	flag.Parse()

	fmt.Printf("Running part %d\n", part)

	var ans int
	if *part == 1 {
		ans = part1(input)
	} else  {
		ans = part2(input)
	}

	util.CpToClipboard(fmt.Sprintf("%v", ans))
	fmt.Printf("Output: %v", ans)
}


func part1(input string) int{
	g := parseInput(input)

	r := len(g)
	c := len(g[0])

	total := 0
	for i := range r {
		for j := range c {

			if !g.isTree(i,j) {
				continue
			}

			for k := j + 1; k < c; k++ {

				if !g.isTree(i, k) {
					continue
				}
				d := k - j
				// fmt.Printf("Checking %d:%d, %d:%d, %d:%d, %d:%d\n", i,j, i,k, i+d,j, i+d,k)

				if g.isTree(i+d, j) && g.isTree(i+d, k) {
					// fmt.Printf("Found: %d:%d, %d:%d, %d:%d, %d:%d\n", i,j, i,k, i+d,j, i+d,k)
					total += 1
				}

			}
		}
	}
	return total
}


func part2(input string) int{
	fmt.Println()
	g := parseInput(input)

	r := len(g)
	c := len(g[0])

	total := 0
	for i := range r {
		for j := range c {

			if !g.isTree(i,j) {
				continue
			}

			for l := i+1; l < r; l++ {
				for k := j+1; k < c; k++ {
					
					if l == i && k == j{
						continue
					}

					if ! g.isTree(l,k)  {
						continue
					}
					// fmt.Printf("%d:%d, %d:%d\n", i,j, l,k)

					dr := l - i
					dc := k - j
					// fmt.Printf("dr: %v, dc: %v\n", dr, dc)

					if g.isTree(i+dc,j-dr ) && g.isTree(l+dc, k-dr){
						fmt.Printf("Checking %d:%d, %d:%d, %d:%d, %d:%d\n", i,j, l,k, i+dc,j-dr, l+dc,k-dr)
						total += 1
					}

				}

			}
		}
	}
	return total + part1(input)
}

type grid [][]bool

func (g grid) isTree(i int, j int) bool {

	if i >= len(g) || j >= len(g[0]) || i < 0 || j < 0{
		return false
	}

	// fmt.Printf("%d:%d is %v\n", i, j, g[i][j])
	return g[i][j]


}

func parseInput(input string) (in grid) {

	for line := range strings.FieldsSeq(input) {
		arr := make([]bool, len(line))

		for j, c := range line {
			arr[j] = c == '#'
		}
		in = append(in, arr)
	}

	return in

}
