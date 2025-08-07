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

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	elements := make([]int, size)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := range size {
		elements[i] = rng.Intn(1_000_000) + 1 // от 1 до 1_000_000
	}

	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	m := data[0]
	for _, v := range data[1:] {
		if v > m {
			m = v
		}
	}

	return m
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	length := len(data)
	if length == 0 {
		return 0
	}

	numChunks := min(CHUNKS, length)
	chunks := make([]int, numChunks)
	chunkSize := length / numChunks

	var wg sync.WaitGroup
	wg.Add(numChunks)

	for i := 0; i < numChunks; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == numChunks-1 {
			end = length
		}

		go func(idx, s, e int) {
			defer wg.Done()
			chunks[idx] = maximum(data[s:e])
		}(i, start, end)
	}
	wg.Wait()

	return maximum(chunks)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	nums := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	numMax := maximum(nums)
	elapsed := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", numMax, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	numMax = maxChunks(nums)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", numMax, elapsed)
}
