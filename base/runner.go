// Package day provides the solution for the given day
package day

import (
	"fmt"

	"github.com/arielmorelli/advent-of-code-2025/utils"
)

type Runner struct{}

func (r Runner) Task1() error {
	rawLines := utils.ReadFileFromModule("day01/input1")
	fmt.Println(rawLines)
	return nil
}

func (r Runner) Task2() error {
	return nil
}
