package main

import "fmt"

// Node là 1 node trong cây
type Node struct {
	Value int
	Left  *Node
	Right *Node
}

// Thêm node vào cây
func insert(root *Node, value int) *Node {
	// Nếu cây rỗng, tạo node mới
	if root == nil {
		return &Node{Value: value}
	}

	// Nếu giá trị nhỏ hơn, thêm vào bên trái
	if value < root.Value {
		root.Left = insert(root.Left, value)
	} else {
		// Nếu lớn hơn hoặc bằng, thêm vào bên phải
		root.Right = insert(root.Right, value)
	}

	return root
}

// Duyệt cây theo thứ tự Right-Root-Left (giảm dần)
func inOrderDesc(root *Node) {
	if root == nil {
		return
	}

	// Duyệt bên phải trước
	inOrderDesc(root.Right)
	// In giá trị root
	fmt.Print(root.Value, " ")
	// Duyệt bên trái sau
	inOrderDesc(root.Left)
}

// Đếm số node trong cây
func countNodes(root *Node) int {
	if root == nil {
		return 0
	}
	return 1 + countNodes(root.Left) + countNodes(root.Right)
}

// Tính chiều cao cây
func height(root *Node) int {
	if root == nil {
		return 0
	}

	leftHeight := height(root.Left)
	rightHeight := height(root.Right)

	if leftHeight > rightHeight {
		return leftHeight + 1
	}
	return rightHeight + 1
}

// Tính tổng các giá trị trong cây
func sum(root *Node) int {
	if root == nil {
		return 0
	}
	return root.Value + sum(root.Left) + sum(root.Right)
}

func main() {
	fmt.Println("=== CHƯƠNG TRÌNH 4 BINARY TREES ===\n")

	var tree1 *Node
	var tree2 *Node
	var tree3 *Node
	var tree4 *Node

	fmt.Println("Tạo Tree 1: 50, 30, 70, 20, 40, 60, 80")
	numbers1 := []int{50, 30, 70, 20, 40, 60, 80}
	for _, num := range numbers1 {
		tree1 = insert(tree1, num)
	}

	fmt.Println("Tạo Tree 2: 10, 20, 30, 40, 50")
	numbers2 := []int{10, 20, 30, 40, 50}
	for _, num := range numbers2 {
		tree2 = insert(tree2, num)
	}

	fmt.Println("Tạo Tree 3: 50, 40, 30, 20, 10")
	numbers3 := []int{50, 40, 30, 20, 10}
	for _, num := range numbers3 {
		tree3 = insert(tree3, num)
	}

	fmt.Println("Tạo Tree 4: 45, 25, 65, 15, 35, 55, 75")
	numbers4 := []int{45, 25, 65, 15, 35, 55, 75}
	for _, num := range numbers4 {
		tree4 = insert(tree4, num)
	}

	fmt.Println("\n--- IN-ORDER GIẢM DẦN (Right-Root-Left) ---")

	fmt.Print("Tree 1: ")
	inOrderDesc(tree1)
	fmt.Println()

	fmt.Print("Tree 2: ")
	inOrderDesc(tree2)
	fmt.Println()

	fmt.Print("Tree 3: ")
	inOrderDesc(tree3)
	fmt.Println()

	fmt.Print("Tree 4: ")
	inOrderDesc(tree4)
	fmt.Println()

	fmt.Println("\n--- SO SÁNH 4 CÂY ---")

	h1 := height(tree1)
	h2 := height(tree2)
	h3 := height(tree3)
	h4 := height(tree4)

	n1 := countNodes(tree1)
	n2 := countNodes(tree2)
	n3 := countNodes(tree3)
	n4 := countNodes(tree4)

	s1 := sum(tree1)
	s2 := sum(tree2)
	s3 := sum(tree3)
	s4 := sum(tree4)

	fmt.Printf("Tree 1: Chiều cao = %d, Số node = %d, Tổng = %d\n", h1, n1, s1)
	fmt.Printf("Tree 2: Chiều cao = %d, Số node = %d, Tổng = %d\n", h2, n2, s2)
	fmt.Printf("Tree 3: Chiều cao = %d, Số node = %d, Tổng = %d\n", h3, n3, s3)
	fmt.Printf("Tree 4: Chiều cao = %d, Số node = %d, Tổng = %d\n", h4, n4, s4)

	fmt.Println("\n--- KẾT LUẬN ---")
	maxHeight := h1
	treeName := "Tree 1"

	if h2 > maxHeight {
		maxHeight = h2
		treeName = "Tree 2"
	}
	if h3 > maxHeight {
		maxHeight = h3
		treeName = "Tree 3"
	}
	if h4 > maxHeight {
		maxHeight = h4
		treeName = "Tree 4"
	}

	fmt.Printf("Cây cao nhất: %s (chiều cao = %d)\n", treeName, maxHeight)
}
