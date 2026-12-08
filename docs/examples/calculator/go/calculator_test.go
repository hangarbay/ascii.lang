package calculator

import (
	"errors"
	"testing"
)

func TestArithmetic(t *testing.T) {
	if Add(2, 3) != 5 || Subtract(2, 3) != -1 || Multiply(-2, 3) != -6 {
		t.Fatal("basic arithmetic mismatch")
	}
	got, err := Divide(-7, 3)
	if err != nil || got != -2 {
		t.Fatalf("Divide(-7, 3) = %d, %v", got, err)
	}
	got, err = Divide(7, -3)
	if err != nil || got != -2 {
		t.Fatalf("Divide(7, -3) = %d, %v", got, err)
	}
}

func TestDivideByZero(t *testing.T) {
	if _, err := Divide(4, 0); !errors.Is(err, ErrDivisionByZero) {
		t.Fatalf("Divide error = %v", err)
	}
}
