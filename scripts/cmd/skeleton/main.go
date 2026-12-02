// https://github.com/alexchao26/advent-of-code-go/blob/main/scripts/cmd/skeleton/main.go
package main

import (
	"flag"
	"time"

	"github.com/antoniguss/advent-of-code/scripts/skeleton"
)

func main() {

	day := flag.Int("Day", time.Now().Day(), "day number to prepare")
	year := flag.Int("Year", time.Now().Year(), "year number to prepare")
	flag.Parse()

	skeleton.Run(*day, *year)

}
