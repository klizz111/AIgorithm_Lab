package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/* 6-2最小重量机器设计问题。
问题描述:设某一机器由n个部件组成，每种部件都可以从m个不同的供应商处购得设wij是从供应商j处购得的部件i的重量，cij是相应的价格。设计一个优先队列式分支限界法，给出总价格不超过d的最小重量机器设计。
算法设计:对于给定的机器部件重量和机器部件价格,设计一个优先队列式分支限界法，计算总价格不超过d的最小重量机器设计。
数据输入:由文件input.txt给出输入数据。第1行有3个正整数n、m和d。接下来的2n行，每行n个数。前n行是c，后n行是w。
*/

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
var ans int = 1 << 30 // 记录最小重量
var res []int         // 用于存储最小重量机器设计的部件索引
var vis []int         // 用于记录当前部件的供应商索引
type Node struct {
	cw     int   // 当前重量
	cc     int   // 当前花费
	i      int   // 当前零件序号(当前层数)
	j      int   // 厂商序号
	parent *Node // 父节点
}

// 优先队列实现
type PriorityQueue []*Node

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].cw != pq[j].cw {
		return pq[i].cw < pq[j].cw // 重量小的优先级高
	}
	if pq[i].i != pq[j].i {
		return pq[i].i > pq[j].i // 层数深的优先级高
	}
	return pq[i].j < pq[j].j // 厂商序号小的优先级高
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*Node))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

// 计算下界数组
func calculateLB() []int {
	lb := make([]int, n)

	// 计算每个部件的最小重量
	for i := 0; i < n; i++ {
		minw := 1 << 30
		for j := 0; j < m; j++ {
			if w[i][j] < minw {
				minw = w[i][j]
			}
		}
		lb[i] = minw
	}

	// 计算累积下界
	for i := n - 2; i >= 0; i-- {
		lb[i] = lb[i+1] + lb[i]
	}

	return lb
}

// 计算节点的重量下界
func getLowerBound(node *Node, lb []int) int {
	if node.i == n-1 {
		return node.cw
	}
	return node.cw + lb[node.i+1]
}

func Solution() {
	lb := calculateLB()
	bestWeight := 1 << 30
	bestSolution := make([]int, n)

	// 初始化优先队列
	pq := &PriorityQueue{}
	heap.Init(pq)

	// 根节点
	root := &Node{cw: 0, cc: 0, i: -1, j: 0, parent: nil}
	heap.Push(pq, root)

	// 解空间树搜索
	for pq.Len() > 0 {
		curNode := heap.Pop(pq).(*Node)

		// 到达叶子节点
		if curNode.i == n-1 {
			if curNode.cw < bestWeight && curNode.cc <= d {
				bestWeight = curNode.cw
				// 回溯路径获取解
				temp := curNode
				for temp.i != -1 {
					bestSolution[temp.i] = temp.j + 1 // +1因为从0开始计数
					temp = temp.parent
				}
			}
		} else {
			// 扩展子节点
			for j := 0; j < m; j++ {
				nextI := curNode.i + 1
				newWeight := curNode.cw + w[nextI][j]
				newCost := curNode.cc + c[nextI][j]

				child := &Node{
					cw:     newWeight,
					cc:     newCost,
					i:      nextI,
					j:      j,
					parent: curNode,
				}

				// 剪枝条件： 如果当前重量超过最小重量，或者当前花费超过预算d，则不继续扩展
				if newCost <= d && getLowerBound(child, lb) < bestWeight {
					heap.Push(pq, child)
				}
			}
		}
	}

	// 输出结果到文件
	writeOutput(bestWeight, bestSolution)
}

func writeOutput(bestWeight int, bestSolution []int) {
	file, _ := os.OpenFile("output.txt", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	writer.WriteString(strconv.Itoa(bestWeight) + "\n")
	for i := 0; i < n; i++ {
		writer.WriteString(strconv.Itoa(bestSolution[i]) + " ")
	}
}

func main() {
	n, m, d, c, w = ReadFile("input5.txt")
	Solution()
}
