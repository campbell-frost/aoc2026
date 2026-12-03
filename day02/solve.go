package day02

import (
	"strings"
)

func Part1(input string) int {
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

func Part2(input string) int {
	return 0
}
