// Package day02 provides the solution for the day 01
package day02

import (
	"fmt"

	"github.com/arielmorelli/advent-of-code-2025/utils"
)

type Runner struct{}

func (r Runner) Task1() error {
	var sum int

	rawLines := utils.ReadFileFromModule("day02/input1")

	entries := utils.SplitString(rawLines[0], ',')
	for _, entry := range entries {
		values := utils.SplitString(entry, '-')
		lower := utils.Atoi(values[0])
		upper := utils.Atoi(values[1])
		for ; lower <= upper; lower += 1 {
			asStr := utils.Itoa(lower)
			if isMirrored(asStr) {
				sum += lower
			}
		}
	}
	fmt.Println(sum)
	return nil
}

func (r Runner) Task2() error {
	var sum int

	rawLines := utils.ReadFileFromModule("day02/input1")

	entries := utils.SplitString(rawLines[0], ',')
	for _, entry := range entries {
		values := utils.SplitString(entry, '-')
		lower := utils.Atoi(values[0])
		upper := utils.Atoi(values[1])
		for ; lower <= upper; lower += 1 {
			asStr := utils.Itoa(lower)
			if isMirrored(asStr) || hasRepeated(asStr) {
				sum += lower
			}
		}
	}
	fmt.Println(sum)
	return nil
}

func isMirrored(s string) bool {
	if len(s)%2 == 1 {
		return false
	}
	return s[:len(s)/2] == s[len(s)/2:]
}

func hasRepeated(s string) bool {
	if len(s) == 1 {
		return false
	}

	for winL := 1; winL <= len(s)/2; winL++ {
		if len(s)%winL != 0 {
			continue
		}
		ref := s[:winL]
		loopHasEquals := true
		for start, end := winL, winL*2; end <= len(s); start, end = start+winL, end+winL {
			if ref != s[start:end] {
				loopHasEquals = false
				break
			}
		}
		if loopHasEquals {
			return true
		}
	}
	return false
}
