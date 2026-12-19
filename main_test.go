package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"нулевой размер", 0, 0},
		{"отрицательный размер", -1, 0},
		{"один элемент", 1, 1},
		{"сто элементов", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("generateRandomElements(%d): длина = %d, ожидается %d", tt.size, len(got), tt.want)
			}
			for _, v := range got {
				if v <= 0 {
					t.Errorf("generateRandomElements(%d): содержит не положительное число: %d", tt.size, v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"максимум в начале", []int{9, 3, 1, 5}, 9},
		{"максимум в конце", []int{1, 3, 5, 9}, 9},
		{"максимум в середине", []int{1, 9, 3, 5}, 9},
		{"все одинаковые", []int{5, 5, 5}, 5},
		{"два элемента", []int{3, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидается %d", tt.data, got, tt.want)
			}
		})
	}
}
