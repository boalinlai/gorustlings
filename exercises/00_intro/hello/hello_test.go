package hello

import "testing"

func TestGreeting(t *testing.T) {
	got := Greeting()
	want := "Hello, gorustlings!"
	if got != want {
		t.Fatalf("Greeting() = %q, want %q", got, want)
	}
}
