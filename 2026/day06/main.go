package main

import (
	_ "embed"
	"flag"
	"fmt"
	"math"
	"strings"

	"github.com/alexchao26/advent-of-code-go/algos"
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
		ans := part2(input, 2026, map[int][2]int{
			1: {47, 30},
			2: {29, 59},
			3: {56, 35},
		})
		util.CopyToClipboard(fmt.Sprintf("%v", ans))
		fmt.Println("Output:", ans)
	}
}

func part1(input string) int {
	// restrictions:
	// SQUARE
	// GRID
	// so CORNERS will have 2 connections
	//    EDGES will have 3 connections
	//    internal nodes will have 4 connections...

	// what if you flood filled from all corners to the last cell...

	// parse all nodes into graph
	// map[start][all connected nodes]
	graph := map[string][]string{}
	for _, line := range strings.Split(input, "\n") {
		parts := strings.Split(line, "-")
		neighbors := strings.Split(parts[1], ",")
		graph[parts[0]] = append(graph[parts[0]], neighbors...)
		// and backwards
		for _, n := range neighbors {
			graph[n] = append(graph[n], parts[0])
		}
	}

	corners := []string{}
	for node, edges := range graph {
		if len(edges) == 2 {
			corners = append(corners, node)
		}
	}

	orderFilled := corners
	// flood fill from corners...
	filled := map[string]bool{}

	for i := 0; i < len(orderFilled); i++ {
		node := orderFilled[i]
		filled[node] = true

		neighbors := graph[node]
		for _, n := range neighbors {
			if filled[n] {
				continue
			}
			filled[n] = true
			orderFilled = append(orderFilled, n)
		}
	}

	return cast.ToInt(orderFilled[len(orderFilled)-1])
}

func part2(input string, targetLight int, coordRemapping map[int][2]int) string {

	graph := map[string][]string{}
	for _, line := range strings.Split(input, "\n") {
		parts := strings.Split(line, "-")
		neighbors := strings.Split(parts[1], ",")
		graph[parts[0]] = append(graph[parts[0]], neighbors...)
		// and backwards
		for _, n := range neighbors {
			graph[n] = append(graph[n], parts[0])
		}
	}

	corners := []string{}
	for node, edges := range graph {
		if len(edges) == 2 {
			corners = append(corners, node)
		}
	}

	// 1: {47, 30},
	// 2: {29, 59},
	// 3: {56, 35},

	// need to assign all the coords first..
	// so from one corner... track all edges... then do next row... on next row, pick edge that contains edge of previous row (so above?..)

	firstCorner := corners[0]
	edgeLength := int(math.Sqrt(float64(len(graph))))

	grid := make([][]string, edgeLength)
	for i := range grid {
		grid[i] = make([]string, edgeLength)
	}

	grid[0][0] = firstCorner
	seen := map[string]bool{
		firstCorner: true,
	}
	// fill in top row...
	for c := 1; c < edgeLength; c++ {
		last := grid[0][c-1]
		for _, n := range graph[last] {
			if !seen[n] && (len(graph[n]) == 2 || len(graph[n]) == 3) {
				grid[0][c] = n
				seen[n] = true
				break
			}
		}
	}
	// maybe fill in four edges first?!
	for r := 1; r < edgeLength; r++ {
		last := grid[r-1][0]
		for _, n := range graph[last] {
			if !seen[n] && (len(graph[n]) == 2 || len(graph[n]) == 3) {
				grid[r][0] = n
				seen[n] = true
				break
			}
		}
	}
	for r := 1; r < edgeLength; r++ {
		last := grid[r-1][edgeLength-1]
		for _, n := range graph[last] {
			if !seen[n] && (len(graph[n]) == 2 || len(graph[n]) == 3) {
				grid[r][edgeLength-1] = n
				seen[n] = true
				break
			}
		}
	}
	for c := 1; c < edgeLength; c++ {
		last := grid[edgeLength-1][c-1]
		for _, n := range graph[last] {
			if !seen[n] && (len(graph[n]) == 2 || len(graph[n]) == 3) {
				grid[edgeLength-1][c] = n
				seen[n] = true
				break
			}
		}
	}

	// then fill in center... somehow
	for r := 1; r < edgeLength-1; r++ {
		for c := 1; c < edgeLength; c++ {
			// find overlap of neighboring nodes (only really need 2 neighbors for UNSEEN overlaps)
			above := grid[r-1][c]
			left := grid[r][c-1]

			counts := map[string]int{}
			for _, n := range graph[above] {
				if !seen[n] {
					counts[n]++
				}
			}
			for _, n := range graph[left] {
				if !seen[n] {
					counts[n]++
				}
			}

			for node, ct := range counts {
				if ct == 2 {
					if grid[r][c] != "" {
						panic("double assignment to " + node)
					}
					grid[r][c] = node
					seen[node] = true
				}
			}
		}
	}

	// now need to do some math vs coordRemappings... for example input...
	// 1: {11, 20},
	// 2: {10, 22},
	// 3: {12, 20},

	for i := 0; i < 4; i++ {
		// check it
		ans := checkOrientation(grid, coordRemapping, cast.ToString(targetLight))
		if ans != "" {
			return ans
		}
		// hacky but reusing existing algos i've written that mirror and rotate grids
		// to brute force check all combinations

		// mirror & check again if needed
		mirrored := algos.MirrorStringGrid(grid)
		ans = checkOrientation(mirrored, coordRemapping, cast.ToString(targetLight))
		if ans != "" {
			return ans
		}

		// rotate @ and of loop so next loop tries rotated version...
		grid = algos.RotateStringGrid(grid)
	}

	return "not found"
}

func checkOrientation(grid [][]string, coordRemapping map[int][2]int, targetLight string) string {

	coord1 := findCoordOf(grid, "1")
	dr, dc := coordRemapping[1][0]-coord1[0], coordRemapping[1][1]-coord1[1]

	coord2 := findCoordOf(grid, "2")
	coord3 := findCoordOf(grid, "3")

	if dr == coordRemapping[2][0]-coord2[0] && dc == coordRemapping[2][1]-coord2[1] {
		if dr == coordRemapping[3][0]-coord3[0] && dc == coordRemapping[3][1]-coord3[1] {
			target := findCoordOf(grid, targetLight)
			return fmt.Sprintf("%d,%d", target[0]+dr, target[1]+dc)
		}
	}
	return ""
}

func findCoordOf(grid [][]string, target string) [2]int {
	for r, row := range grid {
		for c, cell := range row {
			if cell == target {
				return [2]int{r, c}
			}
		}
	}
	panic("didn't find target")
}
