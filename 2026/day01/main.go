package main

import (
	_ "embed"
	"flag"
	"fmt"
	"sort"
	"strings"

	"github.com/alexchao26/advent-of-code-go/cast"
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

	ans := dustyShed(input, part)
	util.CopyToClipboard(fmt.Sprintf("%v", ans))
	fmt.Println("Output:", ans)
}

func dustyShed(input string, part int) int {
	ids := strings.Split(input, "\n")

	idCounts := map[int]int{}
	for _, id := range ids {
		idCounts[cast.ToInt(id)]++
	}

	allCounts := []int{}
	for _, count := range idCounts {
		allCounts = append(allCounts, count)
	}

	sort.Ints(allCounts)

	threeCounts := allCounts[len(allCounts)-3:]
	if part == 2 {
		threeCounts = allCounts[:3]
	}
	ans := 1

	for _, ct := range threeCounts {
		for id, count := range idCounts {
			if count == ct {
				ans *= id
				delete(idCounts, id)
				break
			}
		}
	}

	return ans
}
