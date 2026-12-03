package main

import (
	"fmt"
	"testing"
)

var example = ``

func Test_part1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{
			input: 
`#...#
.....
.....
.....
#...#`,
			want:  1,
		},
		// {
		// 	name:  "actual",
		// 	input: input,
		// 	want:  0,
		// },
	}
	for i, tt := range tests {
		name := fmt.Sprintf("part1-example%d", i)
		t.Run(name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{
			input: 
`.#...
....#
.....
#....
...#.`,
			want:  1,
		},
		{
			input: 
`..#..
.....
#...#
.....
..#..`,
			want:  1,
		},
		{
			input: 
`....#..
.......
#......
.......
......#
.......
..#....`,
			want:  1,
		},
		{
			input:`
			..#....
			....#..
			.#....#
			...#...
			#....#.
			..#....
			....#..
			`, 
			want: 6,
		},

		{input:
			`
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
			`, want: 6},

		// {
		// 	name:  "actual",
		// 	input: input,
		// 	want:  0,
		// },
	}
	for i, tt := range tests {
		name := fmt.Sprintf("part2-example%d", i)
		t.Run(name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
