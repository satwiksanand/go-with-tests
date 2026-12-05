package array_test

import "testing"

func TestSum(t *testing.T) {
	num := []int{1, 2, 3, 4, 5}
	got := Add(num)
	want := 15
	if got != want {
		t.Errorf("got: %d want: %d", got, want)
	}
}
