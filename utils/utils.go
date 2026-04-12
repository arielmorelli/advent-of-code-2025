// Package utils contains utilities
package utils

import (
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"
)

func ReadFileFromModule(s string) []string {
	wd, _ := os.Getwd()
	filepath := path.Join(wd, s)
	content, err := os.ReadFile(filepath)
	if err != nil {
		fmt.Println("Error:", err)
		panic(fmt.Sprintf("Couldn't load %s", s))
	}
	return strings.Split(string(content), "\n")
}

func SplitString(s string, separator byte) []string {
	return strings.Split(s, string(separator))
}

func Atoi(s string) int {
	val, _ := strconv.Atoi(s)
	return val
}

func Itoa(v int) string {
	return strconv.Itoa(v)
}
