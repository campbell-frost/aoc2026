package day02

import (
	"testing"

	"github.com/campbell-frost/aoc2026/util"
)

const day = 2

func TestSolvePart1(t *testing.T) {
	input := util.ReadInput(t, day)
	res := Part1(input)
	util.Print(t, res)
}

func TestSolvePart2(t *testing.T) {
	input := util.ReadInput(t, day)
	res := Part2(input)
	util.Print(t, res)
}
