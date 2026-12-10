package main

import (
	"fmt"
	"path"
	"strings"
)

func main() {
	fmt.Println("Dir :", path.Dir("hello/test/world.go"))
	fmt.Println("Dir :", path.Dir("file.go"))

	fmt.Println("Base :", path.Base("hello/world.go"))

	fmt.Println("Ext :", path.Ext("world.go"))
	fmt.Println("Ext :", path.Ext("world.tar.gz"))
	fmt.Println("Ext :", path.Ext("README"))

	file := path.Base("docs/laporan.pdf")
	fmt.Println("Name :", strings.TrimSuffix(file, path.Ext(file)))
}
