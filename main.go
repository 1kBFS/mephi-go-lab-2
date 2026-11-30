package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	source := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := range data {
		data[i] = source.Intn(1_000_000) + 1
	}
	return data
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}
	return maxValue
}

func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	maxima := make([]int, CHUNKS)
	for i := range maxima {
		maxima[i] = data[0]
	}

	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(index int, chunk []int) {
			defer wg.Done()
			if len(chunk) == 0 {
				return
			}
			maxima[index] = maximum(chunk)
		}(i, data[start:end])
	}
	wg.Wait()

	return maximum(maxima)
}

func measureSearch(label string, data []int, search func([]int) int) {
	fmt.Println(label)
	start := time.Now()
	maxValue := search(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	measureSearch("Ищем максимальное значение в один поток", data, maximum)
	measureSearch(fmt.Sprintf("Ищем максимальное значение в %d потоков", CHUNKS), data, maxChunks)
}
