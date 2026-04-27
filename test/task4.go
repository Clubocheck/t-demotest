package main

/*
import "fmt"

func main() {
	var n int
	var res int = 0

	fmt.Scan(&n)
	cost := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&cost[i])
	}
	left := make([]int, n)
	right := make([]int, n)

	minPrice := cost[0]
	for i := 1; i < n; i++ {
		if cost[i] < minPrice {
			minPrice = cost[i]
		}
		profit := cost[i] - minPrice

		if profit > left[i-1] {
			left[i] = profit
		} else {
			left[i] = left[i-1]
		}
	}

	maxPrice := cost[n-1]
	for i := n - 2; i >= 0; i-- {
		if cost[i] > maxPrice {
			maxPrice = cost[i]
		}

		profit := maxPrice - cost[i]

		if profit > right[i+1] {
			right[i] = profit
		} else {
			right[i] = right[i+1]
		}
	}

	for i := 0; i < n; i++ {
		sum := left[i] + right[i]
		if sum > res {
			res = sum
		}
	}

	fmt.Println(res)

}
*/
