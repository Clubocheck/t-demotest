package main

import (
	"fmt"
)

func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func main() {
	var n int
	var x int64

	fmt.Scan(&n, &x)

	a := make([]int64, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}

	const INF int64 = 1 << 60

	costBez := int64(0)
	costWith := INF

	for i := 0; i < n-1; i++ {
		base := a[i+1] / a[i]
		digit := (x / a[i]) % base

		nextCostBez := INF
		nextCostWith := INF

		nextCostBez = min(nextCostBez, costBez+digit)
		nextCostBez = min(nextCostBez, costWith+digit+1)

		nextCostWith = min(nextCostWith, costBez+(base-digit))
		nextCostWith = min(nextCostWith, costWith+(base-digit-1))

		costBez = nextCostBez
		costWith = nextCostWith
	}

	lastDigit := x / a[n-1]

	res := min(costBez+lastDigit, costWith+lastDigit+1)

	fmt.Println(res)
}
