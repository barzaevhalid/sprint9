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

	if size <= 0 {
		return nil
	}

	s := make([]int, size)

	for i := range s {
		s[i] = rand.Intn(size)
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {

	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for _, n := range data {
		if n > max {
			max = n
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	var w sync.WaitGroup

	if len(data) == 0 {
		return 0
	}
	results := make([]int, CHUNKS)

	for i := range CHUNKS {
		start := i * len(data) / CHUNKS
		end := (i + 1) * len(data) / CHUNKS

		part := data[start:end]
		w.Add(1)
		go func(i int, part []int) {
			defer w.Done()
			results[i] = maximum(part)
		}(i, part)
	}
	w.Wait()
	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)

	numbers := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(numbers)
	elapsed := time.Duration(time.Since(start).Microseconds())

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)

	start = time.Now()
	max = maxChunks(numbers)
	elapsed = time.Duration(time.Since(start).Microseconds())

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
