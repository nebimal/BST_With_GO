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
    var valuesA []int
    var valuesB []int

    Transverse(a, &valuesA)
    Transverse(b, &valuesB)

    if len(valuesA) != len(valuesB) {
        return false
    }

    for i := range valuesA {
        if valuesA[i] != valuesB[i] {
            return false
        }
    }

    return true
}