package main

import (
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func main() {
	name := "mpsaaa"

	encoded := base64.StdEncoding.EncodeToString([]byte(name))

	fmt.Println("Base 64 encode :", encoded)

	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		fmt.Println("Error :", err.Error())
	} else {
		fmt.Println(string(decoded))
	}

	csvString := "putra,satria,golang\n" +
		"budi,makan,nasi\n" +
		"joko,minum,air"

	reader := csv.NewReader(strings.NewReader(csvString))

	for {
		record, err := reader.Read()
		if err != nil {
			break
		}
		fmt.Println("CSV Row, ", record)
	}

	writer := csv.NewWriter(os.Stdout)

	_ = writer.Write([]string{"putra", "satria", "golang"})
	_ = writer.Write([]string{"budi", "makan", "nasi"})
	_ = writer.Write([]string{"jokoo", "minum", "air"})

	writer.Flush()
}
