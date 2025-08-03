package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("size zero returns empty slice", func(t *testing.T) {
		result := generateRandomElements(0)
		if len(result) != 0 {
			t.Errorf("expected empty slice for size 0, got length %d", len(result))
		}
	})

	t.Run("size negative returns empty slice", func(t *testing.T) {
		result := generateRandomElements(-5)
		if len(result) != 0 {
			t.Errorf("expected empty slice for negative size, got length %d", len(result))
		}
	})

	t.Run("positive size returns correct length", func(t *testing.T) {
		size := 100
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("expected length %d, got %d", size, len(result))
		}
	})

	t.Run("all values are non-negative", func(t *testing.T) {
		result := generateRandomElements(1000)
		for _, v := range result {
			if v < 0 {
				t.Errorf("found negative value: %d", v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty slice returns 0", func(t *testing.T) {
		result := maximum([]int{})
		if result != 0 {
			t.Errorf("expected 0 for empty slice, got %d", result)
		}
	})

	t.Run("single element returns that element", func(t *testing.T) {
		result := maximum([]int{42})
		if result != 42 {
			t.Errorf("expected 42, got %d", result)
		}
	})

	t.Run("multiple elements returns max", func(t *testing.T) {
		result := maximum([]int{3, 1, 4, 1, 5, 9, 2})
		if result != 9 {
			t.Errorf("expected 9, got %d", result)
		}
	})

	t.Run("all same elements returns that element", func(t *testing.T) {
		result := maximum([]int{7, 7, 7})
		if result != 7 {
			t.Errorf("expected 7, got %d", result)
		}
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty slice returns 0", func(t *testing.T) {
		result := maxChunks([]int{})
		if result != 0 {
			t.Errorf("expected 0, got %d", result)
		}
	})

	t.Run("single element", func(t *testing.T) {
		result := maxChunks([]int{42})
		if result != 42 {
			t.Errorf("expected 42, got %d", result)
		}
	})

	t.Run("small slice smaller than chunks", func(t *testing.T) {
		result := maxChunks([]int{1, 5, 3})
		if result != 5 {
			t.Errorf("expected 5, got %d", result)
		}
	})

	t.Run("normal case", func(t *testing.T) {
		data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		result := maxChunks(data)
		if result != 10 {
			t.Errorf("expected 10, got %d", result)
		}
	})
}
