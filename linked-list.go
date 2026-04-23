package main

/*
# Linked List

Examples:
- music playlist
- in hash maps for key collision resolution (?)

Pros
- dynamic sizing. It can grow and shrink in size unlike arrays
- insertion and deletion in O(1) for head (or tail in doubly linked list)

Cons
- cant perform random access

Operations
- insert, remove node
- reverse iterative - time O(N), space O(1)
- reverse recursive - time O(N), space O(N)
- find middle node (fast and slow pointer)
*/

// Node
type Node[E any] struct {
	value E
	next  *Node[E]
}

func (n *Node[E]) Next() *Node[E] {
	return n.next
}

func (n *Node[E]) SetNext(next *Node[E]) *Node[E] {
	n.next = next
	return n
}

func CreateNode[E any](val E) *Node[E] {
	node := Node[E]{val, nil}
	return &node
}

// Linked list
type LinkedList[E any] struct {
	root *Node[E]
}

func (ll *LinkedList[E]) Append(v E) *LinkedList[E] {
	lastNode := ll.GetLastNode()
	if lastNode == nil {
		ll.root = CreateNode(v)
		return ll
	}
	lastNode.SetNext(CreateNode(v))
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

func (ll *LinkedList[E]) Root() *Node[E] {
	return ll.root
}

func (ll *LinkedList[E]) SetRoot(n *Node[E]) *Node[E] {
	ll.root = n
	return n
}

func (ll *LinkedList[E]) FindMiddle() *Node[E] {
	n := ll.Root()
	if n == nil {
		return nil
	}
	result := n
	for {
		for range 2 {
			n = n.Next()
			if n == nil {
				return result
			}
		}
		result = result.Next()
	}
}

func (ll *LinkedList[E]) Len() int {
	n := ll.Root()
	len := 0
	for n != nil {
		len++
		n = n.Next()
	}
	return len
}

func (ll *LinkedList[E]) ReverseIterative() *Node[E] {
	if ll.Root() == nil {
		return nil
	}
	if ll.Root().Next() == nil {
		return ll.Root()
	}

	var prev *Node[E]
	curr := ll.Root()
	next := ll.Root().Next()

	for {
		curr.SetNext(prev)
		if next == nil {
			ll.SetRoot(curr)
			return curr
		}
		prev = curr
		curr = next
		next = next.Next()
	}
}

/* returns new root */
func (ll *LinkedList[E]) ReverseRecursive() *Node[E] {
	root := ll.Root()
	if root == nil {
		return nil
	}
	if root.Next() == nil {
		return root
	}

	newRoot := reverse(nil, root)
	ll.SetRoot(newRoot)
	return newRoot
}

func reverse[E any](prev *Node[E], curr *Node[E]) *Node[E] {
	if curr == nil {
		return prev
	}
	n := curr.Next()
	curr.SetNext(prev)
	return reverse(curr, n)
}

func CreateLinkedList[E any](items []E) *LinkedList[E] {
	ll := LinkedList[E]{}
	if items == nil {
		return &ll
	}

	for _, v := range items {
		ll.Append(v)
	}
	return &ll
}
