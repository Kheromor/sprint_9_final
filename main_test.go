package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"Positive size", 100, 100},
		{"Zero size", 0, 0},
		{"Negative size", -5, 0},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expected {
				t.Errorf("generateRandomElements(%d) returned slice of length %d, want %d", 
					tt.size, len(result), tt.expected)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Two elements ascending", []int{1, 2}, 2},
		{"Two elements descending", []int{5, 3}, 5},
		{"Multiple elements", []int{10, 20, 5, 30, 15}, 30},
		{"All same elements", []int{7, 7, 7, 7}, 7},
		{"With zero", []int{0, 1, 2, 3}, 3},
		{"Large numbers", []int{1000000, 999999, 1000001}, 1000001},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, result, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Small slice less than CHUNKS", []int{5, 3, 9, 1}, 9},
		{"Multiple elements", []int{10, 20, 5, 30, 15, 25, 35, 40, 45, 50}, 50},
		{"All same elements", []int{7, 7, 7, 7, 7, 7, 7, 7, 7, 7}, 7},
		{"Maximum at beginning", []int{100, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 100},
		{"Maximum at end", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 100}, 100},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			if result != tt.expected {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, result, tt.expected)
			}
		})
	}
}

// Бенчмарк тесты для сравнения производительности
func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(10000000)
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(10000000)
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}