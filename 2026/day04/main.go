package main

import (
	_ "embed"
	"flag"
	"fmt"
	"iter"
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

type Set map[rune]struct{}

func (s Set) Add(v rune) {
	s[v] = struct{}{}
}

func (s Set) Strings() []string {
	result := make([]string, 0, len(s))

	for v := range s {
		result = append(result, string(v))
	}
	return result
}

func part1(input string) int {
	parsed := parseInput(input)
	result := 0

	for parsed := range parsed {
		found := false

		for l := 1; l <= len(parsed) && !found; l++ {
			options := make([]rune, l)

			works := true
			for i, c := range parsed {
				if c == '?' {
					continue
				}
				if options[i%l] != 0 && options[i%l] != c {
					works = false
					break
				}

				options[i%l] = c
			}

			if works {
				result += l
				found = true
				continue
			}

		}
	}

	return result
}

func part2(input string) int {
	parsed := parseInput(input)

	input = ""
	for s := range parsed {
		input += s
	}

	return part1(input)
}


func parseInput(input string) (ans iter.Seq[string]) {
	return strings.FieldsSeq(input)
}
