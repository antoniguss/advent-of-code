package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/antoniguss/advent-of-code/util"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
	if len(input) == 0 {
		panic("empty input.txt file")
	}
}

func main() {
	part := flag.Int("part", 1, "part 1 or 2")
	flag.Parse()

	fmt.Printf("Running part %d\n", *part)

	var ans int
	if *part == 1 {
		ans = part1(input)
	} else {
		ans = part2(input)
	}

	util.CpToClipboard(fmt.Sprintf("%v", ans))
	fmt.Printf("Output: %v", ans)
}

func part1(input string) int {
	parsed := parseInput(input)
	_ = parsed
	return 0
}

func part2(input string) int {
	return 0
}

func parseInput(input string) (ans []int) {
	for line := range strings.FieldsSeq(input) {
		i, err := strconv.Atoi(line)
		if err != nil {
			panic("cannot parse input")
		}

		ans = append(ans, i)
	}

	return ans
}
