package iteration_test

import "testing"

func TestIteration(t *testing.T) {
	repeatChar := "a"
	got := Repeat(repeatChar)
	want := "aaaaa"
	if got != want {
		t.Errorf("got: %q want: %q", got, want)
	}
}
