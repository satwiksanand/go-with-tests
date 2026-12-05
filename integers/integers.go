package integers_test

import "fmt"

func Add(arr []int) int {
	tot := 0
	for _, val := range arr {
		tot += val
	}
	return tot
}

func main() {
	fmt.Println(Add([]int{1, 2, 3}))
}
