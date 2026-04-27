package main

/*
import (
	"fmt"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func isTOI(ch byte) bool {
	return ch == 'T' || ch == 'O' || ch == 'I'
}

func main() {

	var n int
	var s string
	fmt.Scan(&n, &s)

	dp := make([][]int, n)
	for i := 0; i < n; i++ {
		dp[i] = make([]int, n)
	}

	for i := 0; i < n; i++ {
		if isTOI(s[i]) {
			dp[i][i] = 0
		} else {
			dp[i][i] = 1
		}
	}

	letters := []byte{'T', 'O', 'I'}

	for length := 2; length <= n; length++ {
		for l := 0; l+length-1 < n; l++ {
			r := l + length - 1

			best := 1 + dp[l+1][r]
			best = min(best, 1+dp[l][r-1])

			for _, c := range letters {
				cost := 0
				if s[l] != c {
					cost++
				}
				if s[r] != c {
					cost++
				}

				if l+1 <= r-1 {
					cost += dp[l+1][r-1]
				}

				best = min(best, cost)
			}

			dp[l][r] = best
		}
	}

	fmt.Println(dp[0][n-1])
}
*/
