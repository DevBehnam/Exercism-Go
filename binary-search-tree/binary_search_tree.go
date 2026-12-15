package binarysearchtree

type BinarySearchTree struct {
	left  *BinarySearchTree
	data  int
	right *BinarySearchTree
}

// NewBst creates and returns a new BinarySearchTree.
func NewBst(i int) *BinarySearchTree {
	return &BinarySearchTree{
		left:  nil,
		data:  i,
		right: nil,
	}
}

// Insert inserts an int into the BinarySearchTree.
// Inserts happen based on the rules of a binary search tree
func (bst *BinarySearchTree) Insert(i int) {
	for {
		if bst.data < i {
			if bst.right == nil {
				bst.right = NewBst(i)
				break
			}

			bst = bst.right

		} else if bst.data >= i {
			if bst.left == nil {
				bst.left = NewBst(i)
				break
			}

			bst = bst.left
		}
	}
}

// SortedData returns the ordered contents of BinarySearchTree as an []int.
// The values are in increasing order starting with the lowest int value.
// A BinarySearchTree that has the numbers [1,3,7,5] added will return the
// []int [1,3,5,7].
func (bst *BinarySearchTree) SortedData() []int {
	result := make([]int, 0)
	addInOrder(&result, bst)
	return result
}

func addInOrder(data *[]int, bst *BinarySearchTree) {
	if bst == nil {
		return
	}

	addInOrder(data, bst.left)
	*data = append(*data, bst.data)
	addInOrder(data, bst.right)
}
