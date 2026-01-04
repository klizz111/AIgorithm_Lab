// main.go
package main

import (
	"bufio"
	"os"
	"strconv"
)

/* 问题描述:给定含有n个元素的多重集合S，每个元素在S中出现的次数称为该元素的重数。多重集S中重数最大的元素称为众数。例如，S={1,2,2,2,3,5}。多重集S的众数是2，其重数为3。
算法设计:对于给定的由n个自然数组成的多重集S，计算S的众数及其重数。
数据输入:输入数据由文件名为input.txt的文本文件提供。文件的第1行为多重集S中元素个数n;在接下来的n行中，每行有一个自然数。
结果输出:将计算结果输出到文件output.txt。输出文件有2行，第1行是众数，第2行是重数 */

// @filename: 文件名
func ReadNumbers[T any](filename string, converter func(string) (T, error)) ([]T, error) {
	// 打开文件
	file, _ := os.Open(filename)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var numbers []T

	for scanner.Scan() {
		line := scanner.Text()
		num, _ := converter(line)
		numbers = append(numbers, num)
	}

	return numbers, nil
}

func main() {
	// 读取输入文件
	numlist, err := ReadNumbers("input.txt", strconv.Atoi)
	if err != nil {
		panic(err)
	}

	index := numlist[0] // 第一个数是元素个数
	if len(numlist)-1 != index {
		panic("输入数据与元素个数不匹配")
	}

	// 统计每个数字的出现次数
	nummap := make(map[int]int)
	for i := 1; i <= index; i++ {
		nummap[numlist[i]]++
	}

	// 找到众数和重数
	max := 0    // 重数
	maxnum := 0 // 众数
	for k, v := range nummap {
		if v > max || (v == max && k < maxnum) { // 如果重数相同，选择较小的数作为众数
			max = v
			maxnum = k
		}
	}

	// 写入输出文件
	file, err := os.OpenFile("output.txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	file.WriteString(strconv.Itoa(maxnum) + "\n") // 众数
	file.WriteString(strconv.Itoa(max) + "\n")    // 重数
}
