// Package day provides the solution for the given day
package day

import (
	"fmt"
	"sort"

	"github.com/arielmorelli/advent-of-code-2025/utils"
)

type Range struct {
	start, end int
}

type LinkedProd struct {
	start, end int
	next       *LinkedProd
}

type Runner struct{}

func (r Runner) Task1() {
	var totalProducts int

	prodRange := []Range{}

	rawLines := utils.ReadFileFromModule("day05/input1")
	cLine := 0

	for rawLines[cLine] != "" {
		entries := utils.SplitString(rawLines[cLine], '-')
		start, end := utils.Atoi(entries[0]), utils.Atoi(entries[1])
		prodRange = append(prodRange, Range{start, end})
		cLine++
	}
	cLine++

	for ; cLine < len(rawLines); cLine++ {
		val := utils.Atoi(rawLines[cLine])
		for _, entry := range prodRange {
			if entry.start <= val && val <= entry.end {
				totalProducts++
				break
			}
		}
	}
	fmt.Println(totalProducts)
}

func (r Runner) Task2() {
	var totalProducts int
	var root *LinkedProd

	prodRange := []Range{}

	rawLines := utils.ReadFileFromModule("day05/input1")
	cLine := 0

	for rawLines[cLine] != "" {
		entries := utils.SplitString(rawLines[cLine], '-')
		start, end := utils.Atoi(entries[0]), utils.Atoi(entries[1])
		prodRange = append(prodRange, Range{start, end})
		cLine++
	}

	sort.Slice(prodRange, func(i, j int) bool {
		return prodRange[i].start < prodRange[j].start
	})

	root = &LinkedProd{prodRange[0].start, prodRange[0].end, nil}
	last := root

	for i := 1; i < len(prodRange); i++ {
		last.next = &LinkedProd{prodRange[i].start, prodRange[i].end, nil}
		last = last.next
	}

	merge := true
	for merge {
		merge = false

		n := root
		for n != nil {
			if n.next == nil {
				break
			}
			if n.start <= n.next.start && n.next.start <= n.end {
				n.start = min(n.start, n.next.start)
				n.end = max(n.end, n.next.end)
				n.next = n.next.next
				continue
			}
			n = n.next
		}
	}

	n := root
	for n != nil {
		totalProducts += n.end - n.start + 1
		n = n.next
	}
	fmt.Println(totalProducts)
}
