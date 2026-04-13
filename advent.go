package main

import (
	"fmt"

	d01 "github.com/arielmorelli/advent-of-code-2025/day01"
	d02 "github.com/arielmorelli/advent-of-code-2025/day02"
	d03 "github.com/arielmorelli/advent-of-code-2025/day03"
	d04 "github.com/arielmorelli/advent-of-code-2025/day04"
	d05 "github.com/arielmorelli/advent-of-code-2025/day05"
	// d06 "github.com/arielmorelli/advent-of-code-2025/day06"
	// d06 "github.com/arielmorelli/advent-of-code-2025/day06"
	// d07 "github.com/arielmorelli/advent-of-code-2025/day07"
	// d08 "github.com/arielmorelli/advent-of-code-2025/day08"
	// d09 "github.com/arielmorelli/advent-of-code-2025/day09"
	// d10 "github.com/arielmorelli/advent-of-code-2025/day10"
	// d11 "github.com/arielmorelli/advent-of-code-2025/day11"
	// d12 "github.com/arielmorelli/advent-of-code-2025/day12"
	// d13 "github.com/arielmorelli/advent-of-code-2025/day13"
	// d14 "github.com/arielmorelli/advent-of-code-2025/day14"
	// d15 "github.com/arielmorelli/advent-of-code-2025/day15"
	// d16 "github.com/arielmorelli/advent-of-code-2025/day16"
	// d16 "github.com/arielmorelli/advent-of-code-2025/day16"
	// d17 "github.com/arielmorelli/advent-of-code-2025/day17"
	// d18 "github.com/arielmorelli/advent-of-code-2025/day18"
	// d19 "github.com/arielmorelli/advent-of-code-2025/day19"
	// d20 "github.com/arielmorelli/advent-of-code-2025/day20"
	// d21 "github.com/arielmorelli/advent-of-code-2025/day21"
	// d22 "github.com/arielmorelli/advent-of-code-2025/day22"
	// d23 "github.com/arielmorelli/advent-of-code-2025/day23"
	// d24 "github.com/arielmorelli/advent-of-code-2025/day24"
)

type DayTask interface {
	Task1()
	Task2()
}

func main() {
	fmt.Println("Hello world")

	tasks := []DayTask{
		d01.Runner{},
		d02.Runner{},
		d03.Runner{},
		d04.Runner{},
		d05.Runner{},
	}

	for i, m := range tasks {
		fmt.Printf("\n---\nDay %d\n", i+1)
		fmt.Print("Part1: ")
		m.Task1()
		fmt.Print("Part2: ")
		m.Task2()
	}
}
