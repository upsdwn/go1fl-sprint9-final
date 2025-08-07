package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	size := 10
	result := generateRandomElements(size)

	// проверка длины
	if len(result) != size {
		t.Errorf("size %d, but result %d", size, len(result))
	}

	// проверка диапазона значений
	for _, val := range result {
		if val < 1 || val > 1_000_000 {
			t.Errorf("value < 1 or value > 1_000_000 (%d)", val)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"positive", []int{1, 3, 2, 10, 5}, 10},
		{"negative", []int{-10, -20, -3, -100}, -3},
		{"zero", []int{0, 4, 2}, 4},
		{"all same", []int{7, 7, 7}, 7},
		{"one element", []int{42}, 42},
		{"positive and negative", []int{-1, 0, 1}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum() = %d, want %d", got, tt.want)
			}
		})
	}
}
