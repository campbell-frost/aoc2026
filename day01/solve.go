package day01

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func Part1(input string) int {
	return solve(input, false)
}

func Part2(input string) int {
	return solve(input, true)
}

func solve(input string, asc bool) int {
	m := make(map[string]int)
	for v := range strings.SplitSeq(input, "\n") {
		m[v]++
	}

	keys := slices.SortedFunc(maps.Keys(m), func(a, b string) int {
		if asc {
			return cmp.Compare(m[a], m[b])
		} else {
			return cmp.Compare(m[b], m[a])
		}
	})

	acc := 1
	for _, key := range keys[:3] {
		num, err := strconv.Atoi(key)
		if err != nil {
			return -1
		}
		acc *= num
	}
	return acc
}
