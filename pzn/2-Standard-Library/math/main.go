package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(math.Round(1.5))        // 2
	fmt.Println(math.Round(1.4))        // 1
	fmt.Println(math.Floor(1.9))        // 1
	fmt.Println(math.Ceil(1.1))         // 2
	fmt.Println(math.Max(10, 20))       // 20
	fmt.Println(math.Min(10, 20))       // 10
	fmt.Println(math.Abs(-7))           // 7
	fmt.Println(math.Pow(2, 10))        // 1024
	fmt.Println(math.Sqrt(16))          // 4
	fmt.Println(math.Mod(10, 3))        // 1
	fmt.Println(math.Trunc(-1.9))       // -1
	fmt.Println(math.Pi)                // 3.141592653589793
	fmt.Println(math.MaxInt64)          // 9223372036854775807
	fmt.Println(math.Inf(1))            // +Inf
	fmt.Println(math.IsNaN(math.NaN())) // true
}
