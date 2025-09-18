package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	// test case 1
	size := 5
	result := generateRandomElements(size)
	if len(result) != size {
		t.Errorf("expected len %d, got %d", size, len(result))
	}

	// test case 2
	size = 0
	result = generateRandomElements(size)
	if len(result) != size {
		t.Errorf("expected len %d, got %d", size, len(result))
	}
}

func TestMaximum(t *testing.T) {
	// test case 1
	slice := []int{1, 2, 3, 4, 5}
	result := maximum(slice)
	if result != 5 {
		t.Errorf("expected %d, got %d", 5, result)
	}

	// test case 2
	slice = []int{5, 4, 3, 2, 1}
	result = maximum(slice)
	if result != 5 {
		t.Errorf("expected %d, got %d", 5, result)
	}

	// test case 3
	slice = []int{}
	result = maximum(slice)
	if result != 0 {
		t.Errorf("expected %d, got %d", 0, result)
	}
}

// Пишите тесты в этом файле
