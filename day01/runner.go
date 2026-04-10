// Package day01 provides the solution for the day 01
package day01

import (
	"fmt"
	"strconv"

	"github.com/arielmorelli/advent-of-code-2025/utils"
)

type Runner struct{}

func (r Runner) Task1() error {
	var direction byte
	var toRotate, signal, total0 int

	var left byte = 'L'

	rawLines := utils.ReadFileFromModule("day01/input1")

	dial := 50

	for _, line := range rawLines {
		if len(line) < 1 {
			continue
		}
		direction, toRotate = getMove(line)

		if direction == left {
			signal = -1
		} else {
			signal = 1
		}

		dial = (dial + (signal * toRotate)) % 100

		if dial < 0 {
			dial = 100 + dial
		}

		if dial == 0 {
			total0 += 1
		}
	}

	fmt.Println(total0)
	return nil
}

func (r Runner) Task2() error {
	var direction byte
	var toRotate, step, total0 int

	var left byte = 'L'

	rawLines := utils.ReadFileFromModule("day01/input1")

	dial := 50

	for _, line := range rawLines {
		if len(line) < 1 {
			continue
		}
		direction, toRotate = getMove(line)

		if direction == left {
			step = -1
		} else {
			step = 1
		}

		// brute force, I'm not happy with this solution :(
		for ; toRotate > 0; toRotate -= 1 {
			dial += step
			switch dial {
			case 100:
				dial = 0
			case -1:
				dial = 99
			default:
			}
			if dial == 0 {
				total0 += 1
			}
		}

	}

	fmt.Println(total0)
	return nil
}

func getMove(s string) (byte, int) {
	v, _ := strconv.Atoi(s[1:])
	return s[0], v
}
