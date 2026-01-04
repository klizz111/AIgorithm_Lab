package main

import (
	"bufio"
	"os"
	"strconv"
)

func readfile(path string) int {
	file, _ := os.Open(path)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var number int
	scanner.Scan()
	number, _ = strconv.Atoi(scanner.Text())
	return number
}

var list []int // 存储对应数的半数集个数

/*
计算半数集个数
@param n: 需要计算的半数集
@return: 半数集个数
@时间复杂度: O(n log n)
*/
func comp(n int) int {
	ans := 1 // 半数集计数初始为1，既本身

	if list[n] != 0 { // 如果已经计算过，直接返回
		return list[n]
	}

	// 计算半数集基数
	for i := 1; i <= n/2; i++ { // 从1到n/2
		ans += comp(i) // 递归计算
	}

	list[n] = ans // 存储计算结果
	return ans
}

func main() {
	n := readfile("input.txt")
	list = make([]int, n+1)
	ans := comp(n)
	f, _ := os.Create("output.txt")
	f.WriteString(strconv.Itoa(ans))
	f.Close()
}
