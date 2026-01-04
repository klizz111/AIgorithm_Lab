package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadFile() ([][]int, int) {
	file, _ := os.Open("input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var n int
	scanner.Scan()
	n, _ = strconv.Atoi(scanner.Text())

	triangle := make([][]int, n)
	for i := 0; i < n; i++ {
		scanner.Scan()
		line := scanner.Text()
		numStrs := strings.Fields(line)
		triangle[i] = make([]int, len(numStrs))
		for j, s := range numStrs {
			num, _ := strconv.Atoi(s)
			triangle[i][j] = num
		}
	}
	return triangle, n
}

func main() {
	triangle, n := ReadFile()

	for i := n - 2; i >= 0; i-- {
		for j := 0; j < len(triangle[i]); j++ {
			triangle[i][j] += max(triangle[i+1][j], triangle[i+1][j+1])
		}
	}

	fmt.Println(triangle[0][0])

	file, _ := os.OpenFile("output.txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	defer file.Close()
	file.WriteString(strconv.Itoa(triangle[0][0]))
}
