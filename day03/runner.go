// Package day provides the solution for the given day
package day

import (
	"fmt"

	"github.com/arielmorelli/advent-of-code-2025/utils"
)

type Runner struct{}

func (r Runner) Task1() error {
	rawLines := utils.ReadFileFromModule("day03/input1")

	sum := 0

	for _, s := range rawLines {
		if len(s) == 0 {
			continue
		}
		p0 := findIndexOfHighestValue(s[:len(s)-1])
		p1 := findIndexOfHighestValue(s[p0+1:]) + p0 + 1

		arr := [2]byte{s[p0], s[p1]}
		val := string(arr[:])
		sum += utils.Atoi(val)
	}

	fmt.Println(sum)
	return nil
}

func (r Runner) Task2() error {
	rawLines := utils.ReadFileFromModule("day03/input1")

	sum := 0

	for _, s := range rawLines {
		if len(s) == 0 {
			continue
		}

		// prevIndex := 0
		var arr [12]byte

		start := findIndexOfHighestValue(s[0 : len(s)-11])
		arr[0] = s[start]
		for i := 1; i < 12; i++ {
			start += 1
			start = findIndexOfHighestValue(s[start:len(s)-11+i]) + start
			arr[i] = s[start]
		}

		val := string(arr[:])
		sum += utils.Atoi(val)
	}

	fmt.Println(sum)
	return nil
}

func findIndexOfHighestValue(s string) int {
	index := 0
	higher := int(s[0] - '0')

	for i := 1; i < len(s); i++ {
		asNum := int(s[i] - '0')
		if asNum > higher {
			index = i
			higher = asNum
		}
	}
	return index
}
