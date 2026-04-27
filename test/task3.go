package main

/*
import (
	"fmt"
)

const MOD int64 = 1000000007

func modPow(a, p int64) int64 {
	res := int64(1)
	a %= MOD

	for p > 0 {
		if p%2 == 1 {
			res = res * a % MOD
		}
		a = a * a % MOD
		p /= 2
	}

	return res
}

func main() {
	var n int64
	var m int64
	fmt.Scan(&n, &m)

	if m == 1 {
		if n == 0 {
			fmt.Println(1)
		} else {
			fmt.Println(0)
		}
		return
	}

	mMod := m % MOD

	a1 := mMod * ((m - 1) % MOD) % MOD

	perem := ((mMod*mMod)%MOD - (3*mMod)%MOD + 3 + MOD) % MOD

	sum := a1 * modPow(perem, n-1) % MOD

	fmt.Println(sum)
}
*/
