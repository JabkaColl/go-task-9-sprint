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

    elements := make([]int, size)
    for i := 0; i < size; i++ {
        elements[i] = rand.Int()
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

  
    chunkSize := len(data) / CHUNKS
    
    
    maxValues := make([]int, CHUNKS)
    
   
    var wg sync.WaitGroup
    wg.Add(CHUNKS)
    
   
    for i := 0; i < CHUNKS; i++ {
       
        start := i * chunkSize
        end := start + chunkSize
        
       
        if i == CHUNKS-1 {
            end = len(data)
        }
        
        
        chunk := data[start:end]
        
        
        go func(chunk []int, index int) {
            defer wg.Done()
            
            
            maxValues[index] = maximum(chunk)
        }(chunk, i)
    }
    
    
    wg.Wait()
    
    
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