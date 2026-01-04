package main

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

func ReadFile(filename string) (customers int, service int, times []int) {
	file, _ := os.Open(filename)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Text()
	nums := strings.Fields(line)
	customers, _ = strconv.Atoi(nums[0])
	service, _ = strconv.Atoi(nums[1])

	scanner.Scan()
	line = scanner.Text()
	nums = strings.Fields(line)
	times = make([]int, len(nums))
	for i, s := range nums {
		num, _ := strconv.Atoi(s)
		times[i] = num
	}

	return customers, service, times
}

func main() {
	customers, service, times := ReadFile("input.txt")
	file, _ := os.OpenFile("output.txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	defer file.Close()

	// 对服务时间进行排序
	sort.Ints(times)

	// 每个窗口的当前时间（即下一个客户在该窗口的等待时间）
	b := make([]int, service)
	// 每个窗口的等待时间总和
	sum := make([]int, service)

	// 按顺序将客户分配到窗口
	j := 0
	for i := 0; i < customers; i++ {
		b[j] += times[i] // 窗口每接待一个客人就要增加等待时间
		sum[j] += b[j]   // 累加所有使用过该窗口的客人等待时间
		j++
		if j == service {
			j = 0
		}
	}

	// 计算总等待时间
	totalWaitTime := 0
	for i := 0; i < service; i++ {
		totalWaitTime += sum[i]
	}

	// 计算平均等待时间
	avgWaitTime := float64(totalWaitTime) / float64(customers)

	file.WriteString(strconv.Itoa(int(avgWaitTime)))
}
