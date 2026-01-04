package main

import (
	"bufio"
	"os"
	"strconv"
)

var used_col []bool // 记录列是否被占用
var diag_l []bool   // 记录左斜线是否被占用
var diag_r []bool   // 记录右斜线是否被占用
var result []int    // 存储结果

func init() {
	used_col = make([]bool, 0)
	diag_l = make([]bool, 0)
	diag_r = make([]bool, 0)
	result = make([]int, 0)
}

func Solution(n int, row int, queens []int) bool {
	// 递归终止条件：如果已经放置了n个皇后，说明找到了一个解
	if row == n {
		result = make([]int, len(queens))
		copy(result, queens)
		return true
	}

	for col := 0; col < n; col++ { // 遍历每一列
		if !used_col[col] && !diag_l[row-col+n-1] && !diag_r[row+col] {
			// 放置皇后
			queens = append(queens, col)
			used_col[col] = true
			diag_l[row-col+n-1] = true
			diag_r[row+col] = true

			// 递归调用，进入下一行
			if Solution(n, row+1, queens) {
				return true
			}

			// 回溯，撤销当前的选择
			queens = queens[:len(queens)-1]
			used_col[col] = false
			diag_l[row-col+n-1] = false
			diag_r[row+col] = false
		}
	}
	return false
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
	used_col = make([]bool, n)
	diag_l = make([]bool, 2*n-1)
	diag_r = make([]bool, 2*n-1)

	queens := make([]int, 0)
	Solution(n, 0, queens)

	file, _ := os.OpenFile("output.txt", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for i := 0; i < len(result); i++ {
		writer.WriteString(strconv.Itoa(result[i]) + " ")
	}
}
