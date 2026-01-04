package main

import (
	"bufio"
	"fmt"
	"os"
)

func ReadFile(filename string) (n, c int, S []int) {
	file, _ := os.Open(filename)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	fmt.Sscanf(scanner.Text(), "%d %d", &n, &c)

	scanner.Scan()
	line := scanner.Text()
	S = make([]int, n)

	values := make([]interface{}, n)
	format := ""
	for i := 0; i < n; i++ {
		values[i] = &S[i]
		format += "%d "
	}
	fmt.Sscanf(line, format, values...)

	return n, c, S
}

var n int
var c int
var final int = 0
var sum int       // 当前子集和
var S []int       // 输入的集合
var choose []bool // 判断当前元素是否选择

func init() {
	choose = make([]bool, 100)
	for i := range choose {
		choose[i] = false
	}
}

// 回溯法求解子集和问题
// t: 当前处理的元素索引
func Solution(t int) bool {
	if sum == c {
		return true // 找到一个满足条件的子集和
	}
	if t >= len(S) {
		return false // 已经处理完所有元素
	}

	final -= S[t]

	// 选择当前元素
	if sum+S[t] <= c {
		choose[t] = true
		sum += S[t]
		if Solution(t + 1) {
			return true
		}

		sum -= S[t]
	}

	if sum+final >= c {
		choose[t] = false

		// 不选择当前元素
		if Solution(t + 1) {
			return true
		}
	}

	final += S[t]
	return false
}

func main() {
	n, c, S = ReadFile("input.txt")

	outputFile, _ := os.OpenFile("output.txt", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	defer outputFile.Close()
	writer := bufio.NewWriter(outputFile)
	defer writer.Flush()

	if Solution(0) {
		for i := 0; i < n; i++ {
			if choose[i] {
				fmt.Fprintf(writer, "%d ", S[i])
			}
		}
		fmt.Fprintln(writer)
	} else {
		fmt.Fprintln(writer, "No Solution!")
	}
}
