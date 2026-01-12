package main

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	// Тест 1: размер = 0 
	result := generateRandomElements(0)
	assert.Nil(t, result, "Для размера 0 должен возвращаться nil")
	
	// Тест 2: нормальный случай
	result = generateRandomElements(5)
	assert.Equal(t, 5, len(result), "Для размера 5 должен возвращаться слайс длины 5")
	
	// Тест 3: отрицательный размер
	result = generateRandomElements(-10)
	assert.Nil(t, result, "Для отрицательного размера должен возвращаться nil")
}

func TestMaximum(t *testing.T) {
	// Тест 1: пустой слайс
	result := maximum([]int{})
	assert.Equal(t, 0, result, "Для пустого слайса должен возвращаться 0")
	
	// Тест 2: слайс с одним элементом
	result = maximum([]int{42})
	assert.Equal(t, 42, result, "Для слайса [42] должен возвращаться 42")
	
	// Тест 3: несколько элементов
	result = maximum([]int{1, 3, 2})
	assert.Equal(t, 3, result, "Для слайса [1, 3, 2] должен возвращаться 3")
	
	// Тест 4: все одинаковые
	result = maximum([]int{5, 5, 5, 5})
	assert.Equal(t, 5, result, "Для слайса [5, 5, 5, 5] должен возвращаться 5")
	
	// Тест 5: отрицательные числа
	result = maximum([]int{-5, -1, -3})
	assert.Equal(t, -1, result, "Для слайса [-5, -1, -3] должен возвращаться -1")
}

func TestMaxChunks(t *testing.T) {
	// Тест 1: пустой слайс
	result := maxChunks([]int{})
	assert.Equal(t, 0, result, "Для пустого слайса должен возвращаться 0")
	
	// Тест 2: меньше элементов чем CHUNKS
	result = maxChunks([]int{1, 2, 3})
	assert.Equal(t, 3, result, "Для слайса [1, 2, 3] должен возвращаться 3")
	
	// Тест 3: ровно CHUNKS элементов
	result = maxChunks([]int{1, 2, 3, 4, 5, 6, 7, 8})
	assert.Equal(t, 8, result, "Для 8 элементов должен возвращаться 8")
	
	// Тест 4: больше CHUNKS элементов
	data := make([]int, 16)
	for i := 0; i < 16; i++ {
		data[i] = i
	}
	result = maxChunks(data)
	assert.Equal(t, 15, result, "Для 16 элементов [0..15] должен возвращаться 15")
}