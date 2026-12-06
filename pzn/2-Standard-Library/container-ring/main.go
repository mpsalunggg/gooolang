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

	r2 := ring.New(4)
	for i := 1; i <= 4; i++ {
		r2.Value = i
		r2 = r2.Next()
	}

	fmt.Println(r2.Value)        
	fmt.Println(r2.Next().Value)  
	fmt.Println(r2.Prev().Value)  
	fmt.Println(r2.Move(6).Value) 
}
