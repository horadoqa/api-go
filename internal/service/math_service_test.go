package service

import "testing"

func TestSum(t *testing.T) {

	result := Sum(2, 3)

	expected := 5

	if result != expected {
		t.Errorf("expected %d but got %d", expected, result)
	}
}