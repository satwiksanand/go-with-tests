package main

import "testing"

func TestHello(t *testing.T) {
	t.Run("print hello \\'name\\' when name argument is provided", func(t *testing.T) {
		got := Hello("Me")
		want := "Hello Me"
		if got != want {
			t.Errorf("got: %q\nwant: %q", got, want)
		}
	})

	t.Run("print Hello World, when no argument is provided", func(t *testing.T) {
		got := Hello("")
		want := "Hello World"
		if got != want {
			t.Errorf("got: %q\nwant: %q", got, want)
		}
	})
}
