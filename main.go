package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}
	data := make([]int, size)
	for i := range data {
		data[i] = rand.IntN(1000)
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if data == nil {
		return 0
	}
	if len(data) == 0 {
		return 0 // Возвращаем 0 для пустого слайса
	}
	maxChunk := data[0]
	for _, v := range data {
		if v > maxChunk {
			maxChunk = v
		}
	}
	return maxChunk
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	results := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 { // Последний чанк может быть больше, если размер не делится нацело
			end = len(data)
		}
		wg.Add(1)
		go func(data []int) {
			defer wg.Done()
			results[i] = maximum(data)
		}(data[start:end])
	}
	wg.Wait()
	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	maxOneFlow := maximum(data)
	fmt.Printf("Максимальное значение: %d\n", maxOneFlow)
	elapsed := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxOneFlow, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	maxParallel := maxChunks(data)
	elapsed = time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxParallel, elapsed)
}
