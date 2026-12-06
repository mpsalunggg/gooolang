package main

import (
	"flag"
	"fmt"
)

func main() {
	var firstname *string = flag.String("firstname", "John", "The first name")
	var lastname *string = flag.String("lastname", "Doe", "The last name")
	var age *int = flag.Int("age", 30, "The age")
	flag.Parse()

	fmt.Println("First name:", *firstname)
	fmt.Println("Last name:", *lastname)
	fmt.Println("Age:", *age)
}
