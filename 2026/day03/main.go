package main

import (
	_ "embed"
	"flag"
	"fmt"
	"sort"
	"strings"

	"github.com/alexchao26/advent-of-code-go/mathy"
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
	grid := parseInput(input)

	treeCoordinatesInOrder := [][2]int{}
	treeCoordinatesSet := map[[2]int]bool{}

	for r, row := range grid {
		for c, cell := range row {
			if cell == "#" {
				treeCoordinatesInOrder = append(treeCoordinatesInOrder, [2]int{r, c})
				treeCoordinatesSet[[2]int{r, c}] = true
			}
		}
	}

	foundBoxes := map[string]bool{}
	for i, coord := range treeCoordinatesInOrder {
		for _, coord2 := range treeCoordinatesInOrder[i+1:] {
			// only evaluate if rows and cols both differ, ie potentially opposite corners
			if coord[0] == coord2[0] || coord[1] == coord2[1] {
				continue
			}

			// square shaped
			if mathy.AbsInt(coord[0]-coord2[0]) != mathy.AbsInt(coord[1]-coord2[1]) {
				continue
			}

			// otherwise try to find the other two corners of their box
			otherCorner1 := [2]int{coord[0], coord2[1]}
			otherCorner2 := [2]int{coord2[0], coord[1]}

			if treeCoordinatesSet[otherCorner1] && treeCoordinatesSet[otherCorner2] {
				// hm need some kind of tracking for the already-found boxes
				memoCoordSets(foundBoxes, coord, coord2, otherCorner1, otherCorner2)
			}
		}
	}

	return len(foundBoxes)

}

func memoCoordSets(set map[string]bool, coords ...[2]int) {

	if len(coords) != 4 {
		panic(fmt.Sprintf("expected 4 coords, got %v: %v", len(coords), coords))
	}

	allCoords := []string{}
	for _, c := range coords {
		allCoords = append(allCoords, fmt.Sprint(c))
	}
	sort.Strings(allCoords)

	// actually unnecessary to return true or false because we can just return len(set)...
	set[fmt.Sprint(allCoords)] = true
}

func part2(input string) int {
	grid := parseInput(input)

	treeCoordinatesInOrder := [][2]int{}
	treeCoordinatesSet := map[[2]int]bool{}

	for r, row := range grid {
		for c, cell := range row {
			if cell == "#" {
				treeCoordinatesInOrder = append(treeCoordinatesInOrder, [2]int{r, c})
				treeCoordinatesSet[[2]int{r, c}] = true
			}
		}
	}

	foundBoxes := map[string]bool{}

	for i, coord1 := range treeCoordinatesInOrder {
		for _, coord2 := range treeCoordinatesInOrder[i+1:] {
			// ok based off of coord1 and coord2, we should be able to calculate the two boxes that _could_ be created with
			// these two points as one _edge_ of a box...
			dr := coord1[0] - coord2[0]
			dc := coord1[1] - coord2[1]

			// swapping those... for first set...
			maybeC3 := [2]int{coord1[0] + dc, coord1[1] - dr}
			maybeC4 := [2]int{coord2[0] + dc, coord2[1] - dr}
			if treeCoordinatesSet[maybeC3] && treeCoordinatesSet[maybeC4] {
				memoCoordSets(foundBoxes, coord1, coord2, maybeC3, maybeC4)
			}
			// then second set
			maybeC3 = [2]int{coord1[0] - dc, coord1[1] + dr}
			maybeC4 = [2]int{coord2[0] - dc, coord2[1] + dr}
			if treeCoordinatesSet[maybeC3] && treeCoordinatesSet[maybeC4] {
				memoCoordSets(foundBoxes, coord1, coord2, maybeC3, maybeC4)
			}
		}
	}

	return len(foundBoxes)
}

// O(n^4) = 5.7 trillion...
func part2BruteForce(input string) int {
	grid := parseInput(input)

	treeCoordinatesInOrder := [][2]int{}

	for r, row := range grid {
		for c, cell := range row {
			if cell == "#" {
				treeCoordinatesInOrder = append(treeCoordinatesInOrder, [2]int{r, c})
			}
		}
	}

	foundBoxes := map[string]bool{}
	for i, coord1 := range treeCoordinatesInOrder {
		fmt.Println(i, "out of ", len(treeCoordinatesInOrder))
		for _, coord2 := range treeCoordinatesInOrder[i+1:] {
			for _, coord3 := range treeCoordinatesInOrder[i+2:] {
				for _, coord4 := range treeCoordinatesInOrder[i+3:] {
					// or alternatively.. 4 nested loops, then checker for "is square" based on 4 coords... they should meet some reliable formula...
					if isBox(coord1, coord2, coord3, coord4) {
						memoCoordSets(foundBoxes, coord1, coord2, coord3, coord4)
					}
					// hm need some kind of tracking for the already-found boxes
				}
			}
		}
	}

	return len(foundBoxes)
}

//    0123456 c
// r0 ..#.... dr=1 dc =2
//  1 ....#.. r = 0 + 2, c = 2 - 1 ; r4 = 1 + 2, c4 = 1 - 1 (r+dc c-dr)
//  2 .#....#
//  3 ...#...
//  4 #....#.
//  5 ..#....
//  6 ....#..

func isBox(coords ...[2]int) bool {
	if len(coords) != 4 {
		panic(fmt.Sprintf("expected 4 coords, got %v: %v", len(coords), coords))
	}

	storedLengths := []int{}
	for i, c := range coords {
		lengths := []int{}
		for j, c2 := range coords {
			if i == j {
				continue
			}

			lengths = append(lengths, int(mathy.PythagoreanDistance(c[0], c[1], c2[0], c2[1])))
		}

		sort.Ints(lengths)
		if len(storedLengths) == 0 {
			storedLengths = lengths
		} else {
			if len(storedLengths) != 3 {
				panic(fmt.Sprintf("expect 3 stored lengths, got %d", len(storedLengths)))
			}

			// when sorted expect all 4 corners to produce the same 3 length calcs...
			for i := range storedLengths {
				if storedLengths[i] != lengths[i] {
					// fmt.Println("\t\t no")
					return false
				}
			}
			// also have to be square so at least two of the lengths have to be equal...

			if storedLengths[0] != storedLengths[1] && storedLengths[1] != storedLengths[2] {
				return false
			}
		}
	}
	return true
}

func parseInput(input string) (ans [][]string) {
	for _, line := range strings.Split(input, "\n") {
		ans = append(ans, strings.Split(line, ""))
	}
	return ans
}
