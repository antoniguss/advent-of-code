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
	fmt.Println("empty")
	return total
}

func part2(nput string) int{
	return 0
}

func parseInput(input string) (ans []rune) {

	for _, c := range input {
		ans = append(ans, c)
	}

	return ans

}
