package main

import (
	"bufio"
	"fmt"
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

func writefile(path string, result int) {
	file, _ := os.Create(path)
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	writer.WriteString(strconv.Itoa(result))
}

// 给定正整数n，计算出n个元素的集合{1,2,…,n}可以划分为多少个不同的非空子集。

// 计算基数为n的集合划分为基数为m的子集的划分方式有多少种
// @param0 n 集合的基数
// @param1 m 要划分的子集的基数
// @return res 划分方式的数量
func collection_devision(n int, m int) (res int) {
	if m == 1 || n == m { // 如果m=1或者n=m,只有一种划分方式
		return 1
	} else if m == 0 || n == 0 || m > n { // 如果m=0或者n=0或者m>n,没有划分方式
		panic("error")
	} else {
		return collection_devision(n-1, m-1) + m*collection_devision(n-1, m)
	}
}

// 计算基数为n的集合有多少种划分
// @param n 集合的基数
// @return res 划分方式的数量
func devision(n int) (res int) {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += collection_devision(n, i)
	}
	return sum
}

func main() {
	index := readfile("input.txt")
	result := devision(index)
	fmt.Print(result, "\n")
	writefile("output.txt", result)
}
