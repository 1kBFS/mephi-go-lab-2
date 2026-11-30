package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{name: "zero size", size: 0, want: 0},
		{name: "negative size", size: -10, want: 0},
		{name: "single element", size: 1, want: 1},
		{name: "several elements", size: 100, want: 100},
		{name: "many elements", size: 10_000, want: 10_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Fatalf("len(generateRandomElements(%d)) = %d, want %d", tt.size, len(got), tt.want)
			}
			for i, value := range got {
				if value <= 0 {
					t.Fatalf("generateRandomElements(%d)[%d] = %d, want a positive value", tt.size, i, value)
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
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "maximum first", data: []int{9, 1, 5, 3}, want: 9},
		{name: "maximum in the middle", data: []int{1, 9, 5, 3}, want: 9},
		{name: "maximum last", data: []int{1, 5, 3, 9}, want: 9},
		{name: "all equal", data: []int{7, 7, 7}, want: 7},
		{name: "negative values", data: []int{-9, -3, -7}, want: -3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Fatalf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "fewer elements than chunks", data: []int{3, 9, 4}, want: 9},
		{name: "one element per chunk", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "more elements than chunks", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, want: 9},
		{name: "maximum in the last chunk", data: []int{1, 2, 3, 4, 5, 6, 7, 100}, want: 100},
		{name: "negative values", data: []int{-8, -7, -6, -5, -4, -3, -2, -1}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Fatalf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	for _, size := range []int{CHUNKS, CHUNKS + 1, CHUNKS * 2, 1_000, 12_345} {
		data := generateRandomElements(size)
		if got, want := maxChunks(data), maximum(data); got != want {
			t.Fatalf("maxChunks(data) = %d, maximum(data) = %d for size %d", got, want, size)
		}
	}
}
