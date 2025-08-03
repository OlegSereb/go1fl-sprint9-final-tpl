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

// generateRandomElements генерирует слайс случайных положительных чисел заданного размера.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	data := make([]int, size)
	for i := range data {
		data[i] = rand.Int() // положительные числа
	}
	return data
}

// maximum находит максимальное значение в слайсе за один проход.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks делит слайс на CHUNKS частей и ищет максимум в каждой в отдельной горутине.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	n := len(data)
	chunkSize := n / CHUNKS
	if chunkSize == 0 {
		// Если данных меньше, чем частей — делаем одну часть на элемент или просто используем maximum
		return maximum(data)
	}

	var wg sync.WaitGroup
	maxima := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize

		// Последний чанк — до конца слайса
		if i == CHUNKS-1 {
			end = n
		}

		go func(idx, s, e int) {
			defer wg.Done()
			maxima[idx] = maximum(data[s:e])
		}(i, start, end)
	}

	wg.Wait()

	return maximum(maxima)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	start := time.Now()
	data := generateRandomElements(SIZE)
	generationTime := time.Since(start).Microseconds()
	fmt.Printf("Генерация завершена за %d мкс\n\n", generationTime)

	fmt.Println("Ищем максимальное значение в один поток...")
	start = time.Now()
	max1 := maximum(data)
	elapsed1 := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n\n", max1, elapsed1)

	fmt.Printf("Ищем максимальное значение в %d потоков...\n", CHUNKS)
	start = time.Now()
	max2 := maxChunks(data)
	elapsed2 := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max2, elapsed2)
}
