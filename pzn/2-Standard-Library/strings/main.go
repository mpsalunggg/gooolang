package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("test", "es"))
	fmt.Println(strings.Count("test", "t"))
	fmt.Println(strings.HasPrefix("test", "te"))
	fmt.Println(strings.HasSuffix("test", "st"))
	fmt.Println(strings.Index("test", "e"))
	fmt.Println(strings.Join([]string{"test", "test"}, "-"))
	fmt.Println(strings.Repeat("test", 3))
	fmt.Println(strings.Replace("test", "t", "T", 1))
	fmt.Println(strings.Split("test", ""))
	fmt.Println(strings.ToLower("TEST"))
}
