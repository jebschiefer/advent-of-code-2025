package day01

import (
	"aoc2025/testing_utils"
	"aoc2025/utils"
	"testing"
)

func TestDay01Part1Sample(t *testing.T) {
	lines := utils.ReadFileToLines("../inputs/day01_sample.txt")

	got := Day01(lines, Part1)
	expected := 3
	testing_utils.CompareInts(t, got, expected)
}

func TestDay01Part1(t *testing.T) {
	lines := utils.ReadFileToLines("../inputs/day01_input.txt")

	got := Day01(lines, Part1)
	expected := 1078
	testing_utils.CompareInts(t, got, expected)
}

func TestDay01Part2Sample(t *testing.T) {
	lines := utils.ReadFileToLines("../inputs/day01_sample.txt")

	got := Day01(lines, Part2)
	expected := 6
	testing_utils.CompareInts(t, got, expected)
}

func TestDay01Part2(t *testing.T) {
	lines := utils.ReadFileToLines("../inputs/day01_input.txt")

	got := Day01(lines, Part2)
	expected := 6412
	testing_utils.CompareInts(t, got, expected)
}
