package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	names := []string{"putra", "budi", "ali", "joko", "andi"}
	values := []int{100, 95, 80, 21}

	fmt.Println("Min :", slices.Min(values))
	fmt.Println("Max :", slices.Min(values))

	fmt.Println("Contain :", slices.Contains(names, "ali"))
	fmt.Println("Index Joko :", slices.Index(names, "joko"))
	fmt.Println("Equal :", slices.Equal(values, []int{100, 95, 80, 22}))

	sortedValues := slices.Clone(values)
	slices.Sort(sortedValues)
	fmt.Println("Sort values   :", sortedValues)
	fmt.Println("Original      :", values)

	index, found := slices.BinarySearch(sortedValues, 95)
	fmt.Println("BinarySearch  :", index, found)

	reversed := slices.Clone(values)
	slices.Reverse(reversed)
	fmt.Println(reversed)

	inserted := slices.Insert(slices.Clone(names), 1, "Test123")
	fmt.Println("Insert :", inserted)

	deleted := slices.Delete(slices.Clone(names), 1, 2)
	// deleted := slices.Delete(slices.Clone(names), 1, 3)
	fmt.Println("Deleted :", deleted)

	duplicates := []int{1, 1, 2, 2, 2, 3, 1}
	fmt.Println("Compact :", slices.Compact(duplicates))

	idx := slices.IndexFunc(values, func(v int) bool {
		return v < 90
	})

	fmt.Println("Index func < 90 :", idx)

	words := []string{"golang", "go", "java", "python", "c"}
	slices.SortFunc(words, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(len(a), len(b)),
			cmp.Compare(a, b),
		)
	})

	fmt.Println("1. By length :", words)

}
