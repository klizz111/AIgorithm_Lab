package main

import (
	"bufio"
	"os"
	"strconv"
)

// 因数分解
func defactor(n int) int {
	var i int
	count := 0
	if n == 1 {
		return 1
	} else {
		for i = 2; i <= n; i++ {
			if n%i == 0 {
				count += defactor(n / i)
			}
		}
	}
	return count
}

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	ans := defactor(n)
	file, _ = os.Create("output.txt")
	file.WriteString(strconv.Itoa(ans))
	file.Close()
}
