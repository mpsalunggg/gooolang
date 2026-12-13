package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	text := strings.NewReader("ini baris pertama, \n baris kedua, \n baris ketiga")
	reader := bufio.NewReader(text)

	for {
		line, _, err := reader.ReadLine()

		if err == io.EOF {
			break
		}

		fmt.Println(string(line))
	}

	reader2 := bufio.NewReader(os.Stdin)

	fmt.Print("Siapa nama kamu? ")
	name, _ := reader2.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Println("Halo, ", name)

	scanner := bufio.NewScanner(strings.NewReader("satu\ndua\ntiga"))

	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}

	file, err := os.Open("data.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner2 := bufio.NewScanner(file)
	nomor := 1
	for scanner2.Scan() {
		fmt.Println(nomor, scanner2.Text())
		nomor++
	}
	if err := scanner2.Err(); err != nil {
		fmt.Println("error:", err)
	}

	writer := bufio.NewWriter(os.Stdout)
	writer.WriteString("halo dari bufio\n")
	fmt.Fprintf(writer, "angka %d\n", 7)
	defer writer.Flush()

	w := bufio.NewWriter(os.Stdout)
	w.WriteString("Haloo dari bufioasdasdad\n")
	defer w.Flush()

	file2, err := os.Create("hasil.txt")
	if err != nil {
		panic(err)
	}
	defer file2.Close()

	writer2 := bufio.NewWriter(file2)
	defer writer2.Flush()

	for i := 1; i < 1000; i++ {
		fmt.Fprintf(writer2, "bari ke-%d\n", i)
	}

}
