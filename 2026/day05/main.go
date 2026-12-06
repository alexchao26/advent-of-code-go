package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strconv"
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
	buttons := parseInput(input)

	// three button presses max
	type state struct {
		presses int
		val     int
	}
	queue := []state{{0, 0}}
	for i := 0; i < 3; i++ {
		nextQueue := []state{}

		for _, item := range queue {
			for _, button := range buttons {
				// before := item.val
				nextQueue = append(nextQueue, state{
					presses: item.presses + 1,
					val:     press(item.val, button),
				})
				// after := nextQueue[len(nextQueue)-1].val

				// fmt.Println("before", before, "after", after, "button", button)
			}
		}

		queue = nextQueue
	}

	sum := 0
	seen := map[int]bool{}
	for _, item := range queue {
		if !seen[item.val] {
			sum += item.val
		}
		seen[item.val] = true
	}
	return sum
}

func press(start int, button string) int {
	// [9] [*9] [/2] [1->9] [oct] [bksp]
	switch {
	case button[0] == '*':
		return start * cast.ToInt(button[1:])
	case button[0] == '/':
		return start / cast.ToInt(button[1:])
	case strings.Contains(button, "->"):
		parts := strings.Split(button, "->")
		replaced := strings.ReplaceAll(cast.ToString(start), parts[0], parts[1])
		return cast.ToInt(replaced)
	case button == "oct":
		return cast.ToInt(strconv.FormatInt(int64(start), 8))
	case button == "bksp":
		return start / 10
	default:
		// is just a num
		return start*10 + cast.ToInt(button)
	}
}

func part2(input string) int {
	buttons := parseInput(input)

	queue := []int{0}
	seen := map[int]bool{}

	for len(queue) > 0 {
		val := queue[0]
		queue = queue[1:]

		for _, button := range buttons {
			next := press(val, button)

			if next < 10000 && !seen[next] {
				queue = append(queue, next)
				seen[next] = true
			}
		}
	}

	sum := 0
	for val := range seen {
		sum += val
	}
	return sum
}

func parseInput(input string) (ans []string) {
	for _, line := range strings.Split(input, " ") {
		// remove brackets
		ans = append(ans, line[1:len(line)-1])
	}
	return ans
}
