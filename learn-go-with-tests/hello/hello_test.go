package main

import "testing"

func TestHello(t *testing.T) {
	t.Run("saying hello to people", func(t *testing.T) {
		got := Hello("Bryan", "")
		want := "Hello, Bryan"

		assertCorrectMessage(t, got, want)
	})

	t.Run("say 'Hello, World' when empty string is supplied", func(t *testing.T) {
		got := Hello("", "")
		want := "Hello, World"

		assertCorrectMessage(t, got, want)
	})

	t.Run("in Spanish", func(t *testing.T) {
		got := Hello("Bryan", "Spanish")
		want := "Hola, Bryan"

		assertCorrectMessage(t, got, want)
	})

	t.Run("in French", func(t *testing.T) {
		got := Hello("Bryan", "French")
		want := "Bonjour, Bryan"

		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string) {
	// t.Helper helps to tell the test suite that this method is a helper.
	// When failed, line number reported will be in founction call rather than inside test helper
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
