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
		return []int{}
	}
	
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Int()
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	
	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	
	chunkSize := len(data) / CHUNKS
	// Если размер данных меньше количества чанков, обрабатываем весь слайс
	if chunkSize == 0 {
		return maximum(data)
	}
	
	// Слайс для хранения максимумов каждого чанка
	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup
	
	// Запускаем горутины для каждого чанка
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		
		// Для последнего чанка включаем все оставшиеся элементы
		if i == CHUNKS-1 {
			end = len(data)
		}
		
		wg.Add(1)
		go func(chunk []int, idx int) {
			defer wg.Done()
			maxValues[idx] = maximum(chunk)
		}(data[start:end], i)
	}
	
	wg.Wait()
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	
	// Генерируем данные
	data := generateRandomElements(SIZE)
	
	// Однопоточный поиск
	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max1 := maximum(data)
	elapsed1 := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n\n", max1, elapsed1)
	
	// Многопоточный поиск
	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max2 := maxChunks(data)
	elapsed2 := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max2, elapsed2)
}