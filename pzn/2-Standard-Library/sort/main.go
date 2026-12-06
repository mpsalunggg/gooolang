package main

import (
	"fmt"
	"sort"
)

type User struct {
	Name string
	Age  int
}

type UserSlice []User

func (s UserSlice) Len() int {
	return len(s)
}

func (s UserSlice) Less(i, j int) bool {
	return s[i].Age < s[j].Age
}

func (s UserSlice) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func main() {
	angka := []int{5, 2, 8, 1, 9}
	sort.Ints(angka)
	fmt.Println(angka)

	nama := []string{"Caca", "Andi", "Budi"}
	sort.Strings(nama)
	fmt.Println(nama)

	nilai := []float64{3.5, 1.2, 2.8}
	sort.Float64s(nilai)
	fmt.Println(nilai)

	users := []User{
		{Name: "Mps", Age: 21},
		{Name: "Putra", Age: 30},
		{Name: "Satria", Age: 18},
	}

	sort.Sort(UserSlice(users))

	fmt.Println(users)
}
