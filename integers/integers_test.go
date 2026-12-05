package integers_test

import "testing"

func TestAdder(t *testing.T) {
	t.Run("should return 0 when an empty list is passed", func(t *testing.T) {
		got := Add([]int{})
		want := 0
		assertEqual(t, got, want)
	})
}

func assertEqual(t testing.TB, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got: %d want: %d", got, want)
	}
}
