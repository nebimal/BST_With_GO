package main

import (
	"fmt"
	"strings"
)

type Node struct {
	val int
	left *Node
	right *Node
}

func Insert(root *Node, val int) (*Node) {
	
	if root == nil {
		return &Node{val: val}
	}
	// Move left
	if val < root.val {
        root.left = Insert(root.left, val)

    } else { // Move right
        root.right = Insert(root.right, val)
    }
    return root
}

func Transverse(root *Node, acc *[]int) {
	
	if root == nil {
		return
	}
	Transverse(root.left, acc)
	*acc = append(*acc, root.val)
	Transverse(root.right, acc)
}

func generateHash(root *Node) (string) {
	
	var values []int
	Transverse(root, &values)
	
	// Convert slice of ints to a comma-separated string hash
	var sb strings.Builder
	for i, v := range values {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(fmt.Sprintf("%d", v))
	}
	return sb.String()
}

// AreIdentical recursively checks if two BST roots have the exact same structure and values
func areIdentical(a *Node, b *Node) bool {
	// If both nodes are null, we've reached the end of matching branches successfully
	if a == nil && b == nil {
		return true
	}
	// If one is nil and the other isn't, they don't match
	if a == nil || b == nil {
		return false
	}
	// Check if current values match, then recursively check both left and right subtrees
	return a.val == b.val &&
		areIdentical(a.left, b.left) &&
		areIdentical(a.right, b.right)
}