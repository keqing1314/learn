package gotest

import "testing"

func Factorial(n int) int {
	if n <= 0 {
		return 1
	}
	return n * Factorial(n-1)
}

func TestFactorial(t *testing.T) {
	var (
		input    = 5
		expected = 120
	)
	actual := Factorial(input)
	if actual != expected {
		t.Errorf("Factorial(%d) = %d; expected %d", input, actual, expected)
	}
}
