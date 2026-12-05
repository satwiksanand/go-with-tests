package iteration_test

import "testing"

func TestIteration(t *testing.T) {
	t.Run("test Repeat function", func(t *testing.T) {
		repeatChar := "a"
		got := Repeat(repeatChar)
		want := "aaaaaaaaaa"
		assertEqual(t, got, want)
	})
	t.Run("test RepeatStringBuilder function", func(t *testing.T) {
		repeatChar := "a"
		got := RepeatStringBuilder(repeatChar)
		want := "aaaaaaaaaa"
		assertEqual(t, got, want)
	})
}

func BenchmarkIteration(t *testing.B) {
	t.Run("test Repeat function", func(t *testing.B) {
		repeatChar := "a"
		got := Repeat(repeatChar)
		want := "aaaaaaaaaa"
		assertEqual(t, got, want)
	})
	t.Run("test RepeatStringBuilder function", func(t *testing.B) {
		repeatChar := "a"
		got := RepeatStringBuilder(repeatChar)
		want := "aaaaaaaaaa"
		assertEqual(t, got, want)
	})
}

func assertEqual(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got: %q want: %q", got, want)
	}
}
