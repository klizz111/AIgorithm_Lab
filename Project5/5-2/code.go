package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadFile(filepath string) (n int, m int, d int, c [][]int, w [][]int) {
	file, _ := os.Open(filepath)
	defer file.Close()

	scanner := bufio.NewScanner(file)

	scanner.Scan()
	fmt.Sscanf(scanner.Text(), "%d %d %d", &n, &m, &d)

	c = make([][]int, n)
	w = make([][]int, n)
	for i := 0; i < n; i++ {
		c[i] = make([]int, m)
		w[i] = make([]int, m)
	}

	// 读取价格c
	for i := 0; i < n; i++ {
		scanner.Scan()
		fields := strings.Fields(scanner.Text())
		for j := 0; j < m; j++ {
			c[i][j], _ = strconv.Atoi(fields[j])
		}
	}

	// 读取重量w
	for i := 0; i < n; i++ {
		scanner.Scan()
		fields := strings.Fields(scanner.Text())
		for j := 0; j < m; j++ {
			w[i][j], _ = strconv.Atoi(fields[j])
		}
	}

	return
}

var n, m, d int
var c, w [][]int
var ans int = 1 << 30 // 记录嘴最小重量，初始为一个很大的数
var res []int         // 用于存储最小重量机器设计的部件索引
var vis []int         // 用于记录当前部件的供应商索引
func init() {
	vis = make([]int, 100)
	res = make([]int, 100)
	for i := range vis {
		vis[i] = -1
	}
}

func Solution(count int, csum int, wsum int) {
	if count == n {
		if csum <= d && ans > wsum {
			ans = wsum
			for i := 0; i < n; i++ {
				res[i] = vis[i]
			}
		}
		return
	}
	for i := 0; i < m; i++ {
		t := vis[count]
		if csum <= d {
			vis[count] = i
			Solution(count+1, csum+c[count][i], wsum+w[count][i])
			vis[count] = t // 回溯
		}
	}
}

func main() {
	n, m, d, c, w = ReadFile("input.txt")
	Solution(0, 0, 0)

	file, _ := os.OpenFile("output.txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	writer.WriteString(strconv.Itoa(ans) + "\n")
	for i := 0; i < n; i++ {
		writer.WriteString(strconv.Itoa(res[i]+1) + " ")
	}
}
