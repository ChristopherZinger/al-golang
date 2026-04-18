package main

import "fmt"

type Node[E any] struct {
	value E
	next  *Node[E]
}

func CreateNode[E any](val E) *Node[E] {
	node := Node[E]{val, nil}
	return &node
}

func (n *Node[E]) Next() *Node[E] {
	return n.next
}

func (n *Node[E]) SetNext(value E) *Node[E] {
	n.next = CreateNode(value)
	return n
}

type LinkedList[E any] struct {
	root *Node[E]
}

func (ll *LinkedList[E]) Append(v E) *LinkedList[E] {
	lastNode := ll.GetLastNode()
	if lastNode == nil {
		ll.root = CreateNode(v)
		return ll
	}
	lastNode.SetNext(v)
	return ll
}

func (ll *LinkedList[E]) GetLastNode() *Node[E] {
	n := ll.root
	for {
		if n == nil || n.Next() == nil {
			break
		}
		n = n.Next()
	}
	return n
}

func CreateLinkedList[E any](items []E) *LinkedList[E] {
	ll := LinkedList[E]{}
	for _, v := range items {
		ll.Append(v)
	}
	return &ll
}

func (ll *LinkedList[E]) Root() *Node[E] {
	return ll.root
}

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
