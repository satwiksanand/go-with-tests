package array_test

func Add(num []int) int {
	tot := 0
	for _, val := range num {
		tot += val
	}
	return tot
}
