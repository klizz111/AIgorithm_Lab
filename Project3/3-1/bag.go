package main

import (
	"fmt"
)

func main() {
	var n int // 物品的数量
	fmt.Print("请输入物品的数量: ")
	fmt.Scan(&n)

	var W, B int // 背包承重和体积
	fmt.Print("请输入背包的承重和体积: ")
	fmt.Scan(&W, &B)

	w := make([]int, n+1) // 物品的重量
	b := make([]int, n+1) // 物品的体积
	v := make([]int, n+1) // 物品的价值
	x := make([]int, n+1) // 物品的选择, 0表示不选，1表示选
	fmt.Print("请输入物品的重量: ")
	for i := 1; i <= n; i++ {
		fmt.Scan(&w[i])
	}
	fmt.Print("请输入物品的体积: ")
	for i := 1; i <= n; i++ {
		fmt.Scan(&b[i])
	}
	fmt.Print("请输入物品的价值: ")
	for i := 1; i <= n; i++ {
		fmt.Scan(&v[i])
	}

	// 二维0-1背包问题求解
	var i, j, k int

	// 初始化dp数组
	dp := make([][][]int, n+1)
	for i = 0; i <= n; i++ {
		dp[i] = make([][]int, W+1)
		for j = 0; j <= W; j++ {
			dp[i][j] = make([]int, B+1)
			for k = 0; k <= B; k++ {
				dp[i][j][k] = 0
			}
		}
	}

	// 动态规划求解
	for i = 1; i <= n; i++ {
		for j = 0; j <= W; j++ {
			for k = 0; k <= B; k++ {
				if j >= w[i] && k >= b[i] {
					dp[i][j][k] = max(dp[i-1][j][k], dp[i-1][j-w[i]][k-b[i]]+v[i])
				} else {
					dp[i][j][k] = dp[i-1][j][k]
				}
			}
		}
	}

	// 输出结果
	j = W
	k = B

	for i = n; i > 0; i-- {
		if dp[i][j][k] != dp[i-1][j][k] {
			x[i] = 1 // 选择物品i
			j -= w[i]
			k -= b[i]
		} else {
			x[i] = 0 // 不选择物品i
		}
	}

	max_weight := 0
	max_vol := 0
	max_value := 0
	fmt.Println("物品的选择:")
	for i = 1; i <= n; i++ {
		if x[i] == 1 {
			fmt.Printf("物品%d: 重量=%d, 体积=%d, 价值=%d\n", i, w[i], b[i], v[i])
			max_weight += w[i]
			max_vol += b[i]
			max_value += v[i]
		}
	}

	fmt.Printf("最大总重量: %d\n", max_weight)
	fmt.Printf("最大总体积: %d\n", max_vol)
	fmt.Printf("最大总价值: %d\n", max_value)

	return
}
