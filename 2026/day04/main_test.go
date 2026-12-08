package main

import (
	"fmt"
	"testing"
)


func Test_part1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{
			input: "rgbrgbrgbr",
			want:  3,
		},
		{
			input: "?rv",
			want:  2,
		},
		{
			input: "o??v???y",
			want:  5,
		},
		{
			input: "??bg?v??",
			want:  4,
		},
		{
			input: "??b?????",
			want:  1,
		},
		// {
		// 	input: input,
		// 	want:  0,
		// },
	}
	for i, tt := range tests {
		name := fmt.Sprintf("part1-example%d", i)
		t.Run(name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1(%s) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			input: "",
			want:  0,
		},
		// {
		// 	input: input,
		// 	want:  0,
		// },
	}
	for i, tt := range tests {
		name := fmt.Sprintf("part1-example%d", i)
		t.Run(name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
