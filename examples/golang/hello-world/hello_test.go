package helloworld

import "testing"

func TestHelloWorld(t *testing.T) {
	if got := HelloWorld(); got != "Hello, world!" {
		t.Fatalf("HelloWorld() = %q, want %q", got, "Hello, world!")
	}
}
