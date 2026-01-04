package main

import (
	"bufio"
	"container/list"
	"os"
	"strconv"
)

type Node struct {
	row      int    // 当前行
	queens   []int  // 已放置的皇后位置
	used_col []bool // 列占用状态
	diag_l   []bool // 左斜线占用状态
	diag_r   []bool // 右斜线占用状态
}

var result []int // 存储结果

func Solution(n int) bool {
	queue := list.New()

	root := &Node{
		row:      0,
		queens:   make([]int, 0),
		used_col: make([]bool, n),
		diag_l:   make([]bool, 2*n-1),
		diag_r:   make([]bool, 2*n-1),
	}

	queue.PushBack(root)

	// 分支限界法
	for queue.Len() > 0 {
		// 取出队首节点
		current := queue.Remove(queue.Front()).(*Node)

		// 检查是否找到解
		if current.row == n {
			result = make([]int, len(current.queens))
			copy(result, current.queens)
			return true
		}

		// 生成子节点（尝试在当前行的每一列放置皇后）
		for col := 0; col < n; col++ {
			// 检查约束条件
			if isValid(current, col, n) {
				// 创建新节点
				child := createChild(current, col, n)

				// 将子节点加入队列
				queue.PushBack(child)
			}
		}
	}

	return false
}

// 检查在当前节点的指定列放置皇后是否有效
// 检查列、左斜线和右斜线是否被占用
func isValid(node *Node, col int, n int) bool {
	row := node.row
	return !node.used_col[col] &&
		!node.diag_l[row-col+n-1] &&
		!node.diag_r[row+col]
}

// 创建子节点
func createChild(parent *Node, col int, n int) *Node {
	child := &Node{
		row:      parent.row + 1,
		queens:   make([]int, len(parent.queens)+1),
		used_col: make([]bool, n),
		diag_l:   make([]bool, 2*n-1),
		diag_r:   make([]bool, 2*n-1),
	}

	// 复制父节点的状态
	copy(child.queens, parent.queens)
	copy(child.used_col, parent.used_col)
	copy(child.diag_l, parent.diag_l)
	copy(child.diag_r, parent.diag_r)

	// 添加新的皇后
	child.queens[len(parent.queens)] = col
	child.used_col[col] = true
	child.diag_l[parent.row-col+n-1] = true
	child.diag_r[parent.row+col] = true

	return child
}

func ReadFile(filepath string) (n int) {
	file, _ := os.Open(filepath)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()

	n, _ = strconv.Atoi(scanner.Text())
	return n
}

func main() {
	n := ReadFile("input.txt")
	result = make([]int, 0)

	Solution(n)

	file, _ := os.OpenFile("output.txt", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for i := 0; i < len(result); i++ {
		writer.WriteString(strconv.Itoa(result[i]) + " ")
	}
}
