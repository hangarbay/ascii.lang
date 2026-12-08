package calculator

import "errors"

type Operation struct {
	Name  string
	Left  int64
	Right int64
}

var ErrDivisionByZero = errors.New("division by zero")

func Add(left, right int64) int64      { return left + right }
func Subtract(left, right int64) int64 { return left - right }
func Multiply(left, right int64) int64 { return left * right }

func Divide(left, right int64) (int64, error) {
	if right == 0 {
		return 0, ErrDivisionByZero
	}
	return left / right, nil
}
