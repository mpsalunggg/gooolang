package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func createNewFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)

	if err != nil {
		return err
	}

	defer file.Close()

	_, err = file.WriteString(message)
	return err

}

func readFile(name string) (string, error) {
	file, err := os.OpenFile(name, os.O_RDONLY, 0644)

	if err != nil {
		return "", err
	}

	defer file.Close()
	reader := bufio.NewReader(file)

	var message string
	for {
		line, _, err := reader.ReadLine()
		if err == io.EOF {
			break
		}
		message += string(line) + "\n"
	}

	return message, nil
}

func addFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_RDWR|os.O_APPEND, 0666)
	if err != nil {
		return err
	}

	defer file.Close()
	file.WriteString(message)
	return nil
}

func main() {
	err := createNewFile("sample.log", "baris pertama2222\n")
	fmt.Println(err)

	s, err := readFile("data.txt")
	fmt.Println(s)

	addFile("sample.log", "test123\n")
	addFile("sample.log", "32131\n")
}
