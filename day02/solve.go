package day02

import (
	"cmp"
	"slices"
	"strings"
)

func Part1(input string) int {
	return getDistance(input)
}

// vrvbvg -> rvvvbg
// rybryb -> rrbbyy
// we start at r always.
// if our input contains r, that is the best pick.
// if our input does not contain r, the best pick is the
// highest indexed element of the original colors that is contained in our input.
func Part2(input string) int {
	colors := []string{"r", "v", "b", "g", "y", "o"}
	dirs := strings.Split(input, "")

	rank := make(map[string]int)
	for i, color := range colors {
		rank[color] = i
	}

	slices.SortFunc(dirs, func(a, b string) int {
		return cmp.Compare(rank[a], rank[b])
	})

	return getDistance(strings.Join(dirs, ""))
}

func getDistance(input string) int {
	colors := []string{"r", "o", "y", "g", "b", "v"}
	dirs := strings.Split(input, "")
	dist := 0
	pos := 0
	for _, dir := range dirs {
		for {
			pos = (pos + 1) % len(colors)
			dist++
			if colors[pos] == dir {
				break
			}
		}
	}

	return dist
}
