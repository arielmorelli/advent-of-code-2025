// Package utils contains utilities
package utils

import (
	"fmt"
	"os"
	"path"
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
