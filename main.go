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
	// ваш код здесь

	if size <= 0 {
		return nil
	}

	massNumb := make([]int, size)

	for i := 0; i < size; i++ {
		massNumb[i] = rand.Int()
	}

	return massNumb
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь

	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for i := 0; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	var wg sync.WaitGroup

	maxNumb := make([]int, CHUNKS)

	if len(data) < CHUNKS {

		return maximum(data)
	}

	for i := 0; i < CHUNKS; i++ {

		chunksData := data[(i * (len(data) / CHUNKS)):(i*(len(data)/CHUNKS) + (len(data) / CHUNKS))]
		wg.Add(1)

		go func(chunksData []int) {
			defer wg.Done()

			maxNumb[i] = maximum(chunksData)

		}(chunksData)

	}
	wg.Wait()

	return maximum(maxNumb)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	begin := time.Now()
	max := maximum(data)
	elapsed := time.Since(begin)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	begin = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(begin)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
