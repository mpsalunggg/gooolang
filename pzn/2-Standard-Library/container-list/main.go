package main

import (
	"container/list"
	"fmt"
)

func printList(l *list.List) {
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
	fmt.Println()
}

func main() {
	var data *list.List = list.New()
	data.PushBack("Putra")
	data.PushBack("MPS")
	data.PushBack("M")

	for e := data.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}

	l := list.New()
	one := l.PushBack(1)
	three := l.PushBack(3)

	l.InsertAfter(2, one)
	l.InsertBefore(0, one)
	printList(l)

	l.Remove(three)
	printList(l)

	l.MoveToBack(one)
	printList(l)

}
