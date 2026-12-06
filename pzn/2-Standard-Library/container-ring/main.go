package main

import (
	"container/ring"
	"fmt"
	"strconv"
)

func main() {
	var data *ring.Ring = ring.New(6)

	for i := 0; i < data.Len(); i++ {
		data.Value = "Value " + strconv.Itoa(i)
		data = data.Next()
	}

	data.Do(func(val any) {
		fmt.Println(val)
	})

	servers := []string{"server-A", "server-B", "server-C"}
	r := ring.New(len(servers))
	for _, s := range servers {
		r.Value = s
		r = r.Next()
	}

	for req := 1; req <= 7; req++ {
		fmt.Printf("request %d -> %s\n", req, r.Value)
		r = r.Next()
	}
}
