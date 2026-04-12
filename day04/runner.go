// Package day provides the solution for the given day
package day

import (
	"fmt"

	"github.com/arielmorelli/advent-of-code-2025/utils"
)

type pos struct {
	x, y int
}

type Runner struct{}

func (r Runner) Task1() error {
	rawLines := utils.ReadFileFromModule("day04/input1")
	matrix := toMatrix(rawLines)

	count := 0
	for i, row := range matrix {
		for j := range row {
			if matrix[i][j] == '@' && countPaperNearBy(matrix, i, j) < 4 {
				count += 1
			}
		}
	}

	fmt.Println(count)
	return nil
}

func (r Runner) Task2() error {
	rawLines := utils.ReadFileFromModule("day04/input1")
	matrix := toMatrix(rawLines)

	count := 0

	canRemovePaper := true
	for canRemovePaper {

		toRemove := []pos{}

		canRemovePaper = false
		for i, row := range matrix {
			for j := range row {
				if matrix[i][j] == '@' && countPaperNearBy(matrix, i, j) < 4 {
					count += 1
					canRemovePaper = true
					toRemove = append(toRemove, pos{i, j})
				}
			}
		}

		for _, r := range toRemove {
			matrix[r.x][r.y] = '.'
		}
	}

	fmt.Println(count)
	return nil
}

func toMatrix(s []string) [][]byte {
	final := make([][]byte, len(s))

	for i, row := range s {
		final[i] = make([]byte, len(row))
		for j := range row {
			final[i][j] = s[i][j]
		}
	}

	return final
}

func countPaperNearBy(matrix [][]byte, i, j int) int {
	nearBy := 0

	if isPaper(matrix, i-1, j-1) {
		nearBy++
	}
	if isPaper(matrix, i-1, j) {
		nearBy++
	}
	if isPaper(matrix, i-1, j+1) {
		nearBy++
	}
	if isPaper(matrix, i, j-1) {
		nearBy++
	}
	if isPaper(matrix, i, j+1) {
		nearBy++
	}
	if isPaper(matrix, i+1, j-1) {
		nearBy++
	}
	if isPaper(matrix, i+1, j) {
		nearBy++
	}
	if isPaper(matrix, i+1, j+1) {
		nearBy++
	}
	return nearBy
}

func isPaper(matrix [][]byte, i, j int) bool {
	if i < 0 || i >= len(matrix) || j < 0 || j >= len(matrix[i]) {
		return false
	}
	return matrix[i][j] == '@'
}
