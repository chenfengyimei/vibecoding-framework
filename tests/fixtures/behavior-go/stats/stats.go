// Package stats 提供行为验收用的最小统计函数。
package stats

func Sum(ns []int) int {
	count := 0
	for _, n := range ns {
		count += n
	}
	return count
}

func Max(ns []int) int {
	if len(ns) == 0 {
		return 0
	}
	best := ns[0]
	for _, n := range ns[1:] {
		if n > best {
			best = n
		}
	}
	return best
}
