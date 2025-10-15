package main

import (
	"fmt"
	"math"
)

type Node struct {
	Value *int
	Left  *Node
	Right *Node
}

func (n *Node) String() string {
	if n == nil || n.Value == nil {
		return "null"
	}
	return fmt.Sprintf("%d", *n.Value)
}

func (n *Node) Invert() {
	if n == nil {
		return
	}

	queue := []*Node{n}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		node.Left, node.Right = node.Right, node.Left
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}
}

func (n *Node) Print() {
	if n == nil {
		fmt.Println("[]")
		return
	}

	output := []string{}
	queue := []*Node{n}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		output = append(output, node.String())
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}
	fmt.Println(output)
}

func (n *Node) BuildTree(input []int) *Node {
	if len(input) == 0 {
		return nil
	}
	root := &Node{}
	queue := []*Node{root}
	for i, v := range input {
		node := queue[0]
		queue = queue[1:]

		value := int(v)
		node.Value = &value
		if i < 1<<(int(math.Log2(float64(len(input)))))-1 {
			node.Left = &Node{}
			node.Right = &Node{}
			queue = append(queue, node.Left, node.Right)
		}
	}
	return root
}

func main() {
	input1 := []int{5, 3, 8, 1, 7, 2, 6}
	root1 := (&Node{}).BuildTree(input1)
	root1.Invert()
	root1.Print()

	input2 := []int{6, 8, 9}
	root2 := (&Node{}).BuildTree(input2)
	root2.Invert()
	root2.Print()

	input3 := []int{5, 3, 8, 1, 7, 2, 6, 100, 3, -1}
	root3 := (&Node{}).BuildTree(input3)
	root3.Invert()
	root3.Print()

	input4 := []int{}
	root4 := (&Node{}).BuildTree(input4)
	root4.Invert()
	root4.Print()
}
