package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Storage struct {
	res string
}

func (p *Storage) Write(b []byte) (int, error) {
	p.res += string(b)
	return len(b), nil
}

func tampilkan(r io.Reader) {
	io.Copy(os.Stdout, r)
}

func main() {
	reader := strings.NewReader("Haloo gaisss")
	buf := make([]byte, 5)

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			fmt.Printf("baca %d byte: %q\n", n, buf[:n])
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			panic(err)
		}
	}

	data, _ := io.ReadAll(strings.NewReader("Test gais 1,2,3"))
	fmt.Println(string(data))

	fmt.Println(string([]byte{72, 97, 105}))

	ember := make([]byte, 4)
	fmt.Println(ember)
	n := copy(ember, []byte("Halo"))
	fmt.Println(n, string(ember), ember)

	os.Stdout.Write([]byte("Halooo, gais"))

	fmt.Println("\n========")

	p := &Storage{}
	p.Write([]byte("testttt "))
	fmt.Fprint(p, "halo")
	fmt.Println(p.res)

	fmt.Println("\n========")
	tampilkan(strings.NewReader("dari string\n"))
	file, err := os.Open("data.txt")
	if err != nil {
		fmt.Println("gagal buka file:", err)
		return
	}
	defer file.Close()
	tampilkan(file)
}
