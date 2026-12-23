package main

import "testing"

func TestHello(t *testing.T) {
	t.Run("saying hello to people", func(t *testing.T) {
		got := Hello("Chris", "English")
		want := "Hello, Chris"
		assertCorrectMessage(t, got, want)
	})

	t.Run("say 'Hello, World' when an empty string is supplied", func(t *testing.T) {
		got := Hello("", "English")
		want := "Hello, World"
		assertCorrectMessage(t, got, want)
	})

	t.Run("in Spanish", func(t *testing.T) {
		got := Hello("Elodie", "Spanish")
		want := "Hola, Elodie"
		assertCorrectMessage(t, got, want)
	})

	t.Run("in French", func(t *testing.T) {
		got := Hello("Elodie", "French")
		want := "Bonjour, Elodie"
		assertCorrectMessage(t, got, want)
	})
	t.Run("in Russian", func(t *testing.T) {
		got := Hello("Иван", "Russian")
		want := "Привет, Иван"
		assertCorrectMessage(t, got, want)
	})
	t.Run("in Russian World", func(t *testing.T) {
		got := Hello("", "Russian")
		want := "Привет, Мир"
		assertCorrectMessage(t, got, want)
	})
	t.Run("in Spanish World", func(t *testing.T) {
		got := Hello("", "Spanish")
		want := "Hola, Mundo"
		assertCorrectMessage(t, got, want)
	})
	t.Run("in French World", func(t *testing.T) {
		got := Hello("", "French")
		want := "Bonjour, Monde"
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string) {
	// a testing.TB which is an interface that *testing.T and *testing.B both satisfy,
	// so you can call helper functions from a test, or a benchmark
	t.Helper() // is needed to tell the test suite that this method is a helper
	// By doing this, when it fails, the line number reported will be in our
	// function call rather than inside our test helper
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
