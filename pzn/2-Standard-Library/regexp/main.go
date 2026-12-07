package main

import (
	"fmt"
	"regexp"
)

func main() {
	var re *regexp.Regexp = regexp.MustCompile(`e([a-z])o`)

	var match1 bool = re.MatchString("ejo")
	var match2 bool = re.MatchString("eko")
	fmt.Println(match1)
	fmt.Println(match2)

	var pertama string = re.FindString("eko eka edo eto eyo")
	fmt.Println(pertama)

	var semua []string = re.FindAllString("eko eka edo eto eyo", -1)
	fmt.Println(semua)

	var dua []string = re.FindAllString("eko eka edo eto eyo", 2)
	fmt.Println(dua)
}
