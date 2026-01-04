package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func ReadFile(filename string) (actitivities [][]int, nums int) {
	file, _ := os.Open(filename)
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	nums, _ = strconv.Atoi(scanner.Text())

	for i := 0; i < nums; i++ {
		scanner.Scan()
		line := scanner.Text()
		numStrs := strings.Fields(line)
		actitivities = append(actitivities, make([]int, len(numStrs)))
		for j, s := range numStrs {
			num, _ := strconv.Atoi(s)
			actitivities[i][j] = num
		}
	}
	return actitivities, nums
}

func main() {
	actitivities, _ := ReadFile("input.txt")

	// 排序活动列表
	for i := 0; i < len(actitivities); i++ {
		for j := i + 1; j < len(actitivities); j++ {
			if actitivities[i][0] > actitivities[j][0] {
				actitivities[i], actitivities[j] = actitivities[j], actitivities[i]
			}
		}
	}

	var rooms []int // 会场列表，存储每个会场的结束时间

	// 贪心算法遍历活动列表
	for i := 0; i < len(actitivities); i++ {
		// 检查活动是否可以安排在现有的会场中
		canArrange := false
		for j := 0; j < len(rooms); j++ { // 查询会场列表
			if actitivities[i][0] >= rooms[j] { // 如果开始时间大于等于会场的结束时间，则可以安排
				rooms[j] = actitivities[i][1] // 更新会场的结束时间
				canArrange = true
				break
			}
		}
		if !canArrange { // 如果不能安排，则创建一个新的会场
			rooms = append(rooms, actitivities[i][1]) // 将结束时间添加到会场列表
		}
	}

	// 输出最少会场数
	println("最少会场数:", len(rooms))
	file, _ := os.OpenFile("output.txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	defer file.Close()
	file.WriteString(strconv.Itoa(len(rooms))) // 将结果写入文件

	return
}
