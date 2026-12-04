package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strings"

	"github.com/alexchao26/advent-of-code-go/util"
)

//go:embed input.txt
var input string

func init() {
	// do this in init (not main) so test file has same input
	input = strings.TrimRight(input, "\n")
	if len(input) == 0 {
		panic("empty input.txt file")
	}
}

func main() {
	var part int
	flag.IntVar(&part, "part", 1, "part 1 or 2")
	flag.Parse()
	fmt.Println("Running part", part)

	if part == 1 {
		ans := part1(input)
		util.CopyToClipboard(fmt.Sprintf("%v", ans))
		fmt.Println("Output:", ans)
	} else {
		ans := part2(input)
		util.CopyToClipboard(fmt.Sprintf("%v", ans))
		fmt.Println("Output:", ans)
	}
}

func part1(input string) int {
	// input = robot's program
	// roygbv repeating pattern of waypoints, robot starts at r

	// brute force is to just keep traversing... likely will not work for part 2
	// splitting so it's easy string matching instead of chars...
	pattern := strings.Split("roygbv", "")

	location := 0
	moves := 0
	for _, next := range strings.Split(input, "") {
		location++
		moves++
		location %= len(pattern)

		for pattern[location] != next {
			location++
			moves++
			location %= len(pattern)
		}
	}

	return moves
}

func part2(input string) int {
	// could brute force all possibilities through part 1... should work b/c there are only like 6 colors so it's fairly straightforward...
	// more clever way to calculate it but meh

	colorCounts := map[string]int{}
	for _, color := range strings.Split(input, "") {
		colorCounts[color]++
	}

	// now need to make all combos...
	// could make a backtracking recursive function...
	// or just calculate the furthest and just add that on...

	pattern := strings.Split("roygbv", "")

	location := 0
	moves := 0
	for len(colorCounts) > 0 {
		// pick next color to go to
		// by manually counting steps to next of a color
		nextColor := ""
		maxDistance := 0
		for color := range colorCounts {
			if color == pattern[location] {
				maxDistance = len(pattern)
				nextColor = color
				break
			}

			distance := 0
			for pattern[(location+distance)%len(pattern)] != color {
				distance++
			}
			if distance > maxDistance {
				maxDistance = distance
				nextColor = color
			}
		}

		nextColorsCount := colorCounts[nextColor]
		moves += maxDistance
		moves += (nextColorsCount - 1) * len(pattern)
		location += maxDistance
		location %= len(pattern)

		delete(colorCounts, nextColor)

	}
	return moves
}
