package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	arr := []int{1, 2, 3, 4, 5, 6}
	ll := CreateLinkedList(arr)

	n := ll.Root()
	for {
		fmt.Println(n.value)
		if n.Next() != nil {
			n = n.Next()
		} else {
			break
		}
	}
}
