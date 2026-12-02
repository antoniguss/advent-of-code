package main

import (
	"testing"
)

var example = ``

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example 1",
			input: "roygbv",
			want:  11,
		},
		{
			name:  "example 2",
			input: "vbgyor",
			want:  30,
		},
		{
			name:  "example 3",
			input: "vvvvvv",
			want:  35,
		},
		// {
		// 	name:  "actual",
		// 	input: input,
		// 	want:  0,
		// },
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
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
			name:  "example 1",
			input: "vrvbvg",
			want:  33,
		},
		{
			name:  "example 2",
			input: "groovyyoyo",
			want:  55,
		},
		{
			name:  "example 3",
			input: "roygbvroygbvroygbv",
			want:  103,
		},
		{
			name : "example 4",
			input: "rybryb",
			want: 32,
		},
		// {
		// 	name:  "actual",
		// 	input: input,
		// 	want:  0,
		// },
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2(%s) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
