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
	var massNumb []int
	if size <= 0 {
		return nil
	}
	for range int(size) {
		massNumb = append(massNumb, rand.Int())
	}

	return massNumb
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if data == nil {
		return 0
	}
	max := 0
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

	var maxNumb [CHUNKS]int

	if len(data) < CHUNKS {
		return 0
	}

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			for j := i * (len(data) / CHUNKS); j < (i*(len(data)/CHUNKS) + (len(data) / CHUNKS)); j++ {
				if maxNumb[i] < data[j] {
					maxNumb[i] = data[j]
				}
			}

		}(i)

	}
	wg.Wait()
	max := 0
	for i := 0; i < CHUNKS; i++ {
		if maxNumb[i] > max {
			max = maxNumb[i]
		}
	}

	return max
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	begin := time.Now()
	max := maximum(data)
	end := time.Now()
	elapsed := end.Sub(begin)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	begin = time.Now()
	max = maxChunks(data)
	end = time.Now()
	elapsed = end.Sub(begin)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
