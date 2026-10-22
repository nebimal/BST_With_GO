package main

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

func generateHash(root *Node) (int) {
	
	var values []int
	Transverse(root, &values)
	
	hash := 1
	for _, val := range values {
		newValue := val + 2
		hash = (hash * newValue + newValue) % 1000
	}
	return hash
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