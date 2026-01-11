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

	elements := make([]int, size)
	for i := 0; i < size; i++ {
		elements[i] = rand.Intn(size)
	}

	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > maxValue {
			maxValue = data[i]
		}
	}

	return maxValue
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	// Размер среза = длина / 8
	chunkSize := len(data) / CHUNKS
	
	// Создаем слайс для 8 максимальных значений
	maxValues := make([]int, CHUNKS)
	
	// WaitGroup для горутин
	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	
	// Цикл для запуска горутин
	for i := 0; i < CHUNKS; i++ {
		// Анонимная функция в горутине
		go func(chunkIndex int) {
			defer wg.Done()
			
			// Начальный индекс = i * размер_среза
			startIndex := chunkIndex * chunkSize
			// Конечный индекс = начальный + размер_среза
			endIndex := startIndex + chunkSize
			
			// Находим максимум в срезе
			chunkMax := data[startIndex]
			for j := startIndex + 1; j < endIndex; j++ {
				if data[j] > chunkMax {
					chunkMax = data[j]
				}
			}
			
			// Записываем в слайс максимумов
			maxValues[chunkIndex] = chunkMax
		}(i)
	}
	
	// Ждем завершения всех горутин
	wg.Wait()
	
	// Находим максимум в слайсе максимумов
	return maximum(maxValues)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Printf("Генерируем %d целых чисел", SIZE)
	start := time.Now()
	data := generateRandomElements(SIZE)
	elapsed := time.Since(start).Milliseconds()
	fmt.Printf(" - готово! Время генерации: %d ms\n", elapsed)

	fmt.Println("Ищем максимальное значение в один поток")
	start = time.Now()
	max := maximum(data)
	elapsed = time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}