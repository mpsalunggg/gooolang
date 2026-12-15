package main

import (
	"fmt"
	"strings"
)

func HelloWorld(name string) string {
	return "Helloo " + name
}

func GabungPlus(n int) string {
	result := ""

	for i := 0; i < n; i++ {
		result += "a"
	}

	return result
}

func GabungBuilder(n int) string {
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteString("a")
	}

	return sb.String()
}

func main() {
	fmt.Println(HelloWorld("yeyuuuuu"))
}
