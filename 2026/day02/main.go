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

	waypoints := "roygbv"
	pos := make(map[rune]int)
	for i,c := range waypoints {
		pos[c] = i
	}

	parsed := parseInput(input)
	total := 0
	cur := rune('r')
	for _, c := range parsed {

		// 012345012345
		// roygbvroygbvroygbv
		// ^     @ 
		
		d := (pos[c] - pos[cur] + 6)%6
		if d <= 0 {
			d += 6
		}
		total += d
		cur = c

	}
	return total
}

func part2(input string) int{
	fmt.Printf("input: %v\n", input)

	waypoints := "roygbv"
	pos := make(Pos)
	for i,c := range waypoints {
		pos[c] = i
	}

	parsed := parseInput(input)
	ctr := make(map[rune]int)

	for _, c := range parsed {
		ctr[c] += 1
	}

	last := 'r'
	total := 0
	for len(ctr) > 0 {

		// Find most distant waypoint
		maxDist := 0
		var maxWaypoint rune
		for r := range ctr {
			dist := pos.dist(r, last)		
			if dist >= maxDist {
				maxDist = dist
				maxWaypoint = r
			}
		}

			fmt.Printf("chosen maxWaypoint: %s, dist: %d\n", string(maxWaypoint), maxDist)

			c := ctr[maxWaypoint]

			total += maxDist
			total += (c-1)*6
			fmt.Printf("%s - %s*%d + %d \n", string(last), string(maxWaypoint), c, maxDist + (c-1)*6)
			last = maxWaypoint

			fmt.Printf("ctr: %v\n", ctr)
			delete(ctr, maxWaypoint)

	}
	

	return total
}

type Pos map[rune]int
func (pos Pos) dist(a, b rune) int {

		d := (pos[b] - pos[a])%6
		if d <= 0 {
			d += 6
		}

	return d
}

func parseInput(input string) (ans []rune) {

	for _, c := range input {
		ans = append(ans, c)
	}

	return ans

}
