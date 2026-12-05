import (
	"slices"
	"maps"
)

func topKFrequent(nums []int, k int) []int {
	counts := make(map[int]int)


	for _, v := range nums {
		counts[v]++
	}

	sortedKeys := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return counts[b] - counts[a]
	})

	return sortedKeys[:k]

}
