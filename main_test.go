package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
    for _, size := range []int{-1, 0, 1, 100} {
        data := generateRandomElements(size)
        wantLength := size
        if size < 0 { wantLength = 0 }
        if len(data) != wantLength { t.Fatalf("size %d: got %d elements, want %d", size, len(data), wantLength) }
        for _, value := range data {
            if value <= 0 { t.Fatalf("size %d: generated non-positive value %d", size, value) }
        }
    }
}

func TestMaximum(t *testing.T) {
    tests := []struct{name string; data []int; want int}{
        {"nil", nil, 0},
        {"empty", []int{}, 0},
        {"single", []int{7}, 7},
        {"maximum first", []int{9, 2, 3}, 9},
        {"maximum last", []int{1, 2, 9}, 9},
        {"equal values", []int{4, 4, 4}, 4},
        {"negative values", []int{-7, -2, -9}, -2},
    }
    for _, test := range tests {
        t.Run(test.name, func(t *testing.T) {
            if got := maximum(test.data); got != test.want { t.Fatalf("got %d, want %d", got, test.want) }
        })
    }
}

func TestMaxChunks(t *testing.T) {
    for _, data := range [][]int{
        nil, {}, {7}, {1, 9, 3}, {-5, -1, -3},
        {1, 2, 3, 4, 5, 6, 7, 8},
        {1, 2, 3, 4, 5, 6, 7, 8, 99},
        {99, 2, 3, 4, 5, 6, 7, 8, 9},
        {-9, -3, -7, -2, -8, -4, -1, -5, -6},
    } {
        want := maximum(data)
        if got := maxChunks(data); got != want { t.Errorf("data %v: got %d, want %d", data, got, want) }
    }
}
