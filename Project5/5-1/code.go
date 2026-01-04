package main

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
)

func ReadFile(filename string) (nums int, fees [][]int) {
	file, _ := os.Open(filename)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Text()
	nums, _ = strconv.Atoi(line)

	for i := 0; i < nums; i++ {
		scanner.Scan()
		line = scanner.Text()
		nums := strings.Fields(line)
		fee := make([]int, len(nums))
		for i, s := range nums {
			num, _ := strconv.Atoi(s)
			fee[i] = num
		}
		fees = append(fees, fee)
	}

	return nums, fees
}

var jobAssigned []bool      // 记录工作是否已被分配
var bestAssignment []int    // 记录最优解的分配方案
var currentAssignment []int // 记录当前分配方案
var minCost int = math.MaxInt32
var nums int
var fees [][]int

func WriteFile(filename string, result int) {
	file, _ := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	writer.WriteString(strconv.Itoa(result) + "\n")
	writer.Flush()
}

// person： 当前人员的索引
// costSoFar： 当前已分配工作的总费用
func Solution(person int, costSoFar int) {
	// 剪枝：如果当前成本已经超过最小成本，直接返回
	if costSoFar > minCost {
		return
	}

	// 所有人都分配了工作
	if person == nums {
		if costSoFar < minCost {
			minCost = costSoFar
			// 保存当前的最优分配方案
			copy(bestAssignment, currentAssignment)
		}
		return
	}

	// 尝试将每个未分配的工作分配给当前人员
	for job := 0; job < nums; job++ {
		if !jobAssigned[job] {
			jobAssigned[job] = true         // 标记工作已分配
			currentAssignment[person] = job // 记录当前分配

			// 递归为下一个人分配工作
			Solution(person+1, costSoFar+fees[person][job])

			// 回溯
			jobAssigned[job] = false
		}
	}
}

func main() {
	nums, fees = ReadFile("input.txt")

	jobAssigned = make([]bool, nums)
	bestAssignment = make([]int, nums)
	currentAssignment = make([]int, nums)
	minCost = math.MaxInt32

	Solution(0, 0)

	/* 	fmt.Println("最小总费用:", minCost)
	   	fmt.Println("最优工作分配方案:")
	   	for person := 0; person < nums; person++ {
	   		job := bestAssignment[person]
	   		fmt.Printf("人员 %d 分配到工作 %d，费用为 %d\n", person+1, job+1, fees[person][job])
	   	} */

	WriteFile("output.txt", minCost)
}
