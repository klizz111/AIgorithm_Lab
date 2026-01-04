package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

/* 数据输入:由文件input.txt给出输入数据。第1行有2个正整数n和k，表示汽车加满油后可行驶 n km，且旅途中有k个加油站。
接下来的1行中有k+1个整数，表示第k个加油站与第 k-1个加油站之间的距离。第0个加油站表示出发地，汽车已加满油。
第 k+1个加油站表示目的地。
*/

// endurrance: 汽车续航
// stations_num: 加油站数量
// distances: 加油站之间距离
func ReadFile(filename string) (endurrance int, stations_num int, distances []int) {
	file, _ := os.Open(filename)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Text()
	nums := strings.Fields(line)
	endurrance, _ = strconv.Atoi(nums[0])
	stations_num, _ = strconv.Atoi(nums[1])

	scanner.Scan()
	line = scanner.Text()
	nums = strings.Fields(line)

	distances = make([]int, len(nums))
	for i, s := range nums {
		num, _ := strconv.Atoi(s)
		distances[i] = num
	}

	return endurrance, stations_num, distances
}

func Solve(endurrance int, stations_num int, distances []int) (result int) {
	current_endurance := endurrance // 当前续航
	times := 0                      // 加油次数
	for i := 0; i < stations_num; i++ {
		if distances[i] > endurrance {
			return -1 // 不能到达下一个加油站
		}
		current_endurance -= distances[i]
		if current_endurance < distances[i+1] {
			times++
			current_endurance = endurrance // 修改：加油后续航恢复为满油状态
		}
	}

	return times
}

func main() {
	endurrance, stations_num, distances := ReadFile("input.txt")
	file, _ := os.OpenFile("output.txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	defer file.Close()

	result := Solve(endurrance, stations_num, distances)

	if result == -1 {
		file.WriteString("No solution\n")
	} else {
		file.WriteString(strconv.Itoa(result) + "\n")
	}
}
