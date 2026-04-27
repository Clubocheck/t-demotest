package main

/*
import (
	"container/heap"
	"fmt"
	"sort"
)

type Candidate struct {
	x int64
	y int64
}

type MinHeap []int64

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(v any) {
	*h = append(*h, v.(int64))
}

func (h *MinHeap) Pop() any {
	old := *h
	v := old[len(old)-1]
	*h = old[:len(old)-1]
	return v
}

func main() {
	var a, b, n int
	fmt.Scan(&a, &b, &n)

	candidates := make([]Candidate, n)

	for i := 0; i < n; i++ {
		fmt.Scan(&candidates[i].x, &candidates[i].y)
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].x-candidates[i].y > candidates[j].x-candidates[j].y
	})

	const NEG int64 = -1 << 60

	prefix := make([]int64, n+1)
	suffix := make([]int64, n+1)

	for i := 0; i <= n; i++ {
		prefix[i] = NEG
		suffix[i] = NEG
	}

	h := &MinHeap{}
	heap.Init(h)

	var sum int64 = 0

	if a == 0 {
		for i := 0; i <= n; i++ {
			prefix[i] = 0
		}
	} else {
		for i := 0; i < n; i++ {
			heap.Push(h, candidates[i].x)
			sum += candidates[i].x

			if h.Len() > a {
				sum -= heap.Pop(h).(int64)
			}

			if h.Len() == a {
				prefix[i+1] = sum
			}
		}
	}

	h = &MinHeap{}
	heap.Init(h)
	sum = 0

	if b == 0 {
		for i := 0; i <= n; i++ {
			suffix[i] = 0
		}
	} else {
		for i := n - 1; i >= 0; i-- {
			heap.Push(h, candidates[i].y)
			sum += candidates[i].y

			if h.Len() > b {
				sum -= heap.Pop(h).(int64)
			}

			if h.Len() == b {
				suffix[i] = sum
			}
		}
	}

	ans := NEG

	for k := 0; k <= n; k++ {
		if prefix[k] == NEG || suffix[k] == NEG {
			continue
		}

		cur := prefix[k] + suffix[k]
		if cur > ans {
			ans = cur
		}
	}

	fmt.Println(ans)
}
*/
