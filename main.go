package main

import (
    "fmt"
    "math/rand"
    "sync"
    "time"
)

const (
    SIZE = 100_000_000
    CHUNKS = 8
)

func generateRandomElements(size int) []int {
    if size <= 0 { return []int{} }
    data := make([]int, size)
    for index := range data { data[index] = rand.Intn(1_000_000_000) + 1 }
    return data
}

func maximum(data []int) int {
    if len(data) == 0 { return 0 }
    maximumValue := data[0]
    for _, value := range data[1:] {
        if value > maximumValue { maximumValue = value }
    }
    return maximumValue
}

func maxChunks(data []int) int {
    if len(data) == 0 { return 0 }
    chunkMaximums := make([]int, CHUNKS)
    for index := range chunkMaximums { chunkMaximums[index] = data[0] }
    var workers sync.WaitGroup
    workers.Add(CHUNKS)
    for chunkIndex := 0; chunkIndex < CHUNKS; chunkIndex++ {
        start := chunkIndex * len(data) / CHUNKS
        end := (chunkIndex + 1) * len(data) / CHUNKS
        go func(index int, chunk []int) {
            defer workers.Done()
            if len(chunk) > 0 { chunkMaximums[index] = maximum(chunk) }
        }(chunkIndex, data[start:end])
    }
    workers.Wait()
    return maximum(chunkMaximums)
}

func main() {
    fmt.Printf("Генерируем %d целых чисел\n", SIZE)
    data := generateRandomElements(SIZE)
    fmt.Println("Ищем максимальное значение в один поток")
    start := time.Now()
    maximumValue := maximum(data)
    elapsed := time.Since(start).Microseconds()
    fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maximumValue, elapsed)
    fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
    start = time.Now()
    maximumValue = maxChunks(data)
    elapsed = time.Since(start).Microseconds()
    fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maximumValue, elapsed)
}
