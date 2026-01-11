package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {

	
	// Тест 1: размер = 0 
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("Для размера 0: ожидалась длина 0, получено %d", len(result))
	}
	
	// Тест 2: нормальный случай 
	result = generateRandomElements(10)
	if len(result) != 10 {
		t.Errorf("Для размера 10: ожидалась длина 10, получено %d", len(result))
	}
}

func TestMaximum(t *testing.T) {

	
	// Тест 1: пустой слайс 
	result := maximum([]int{})
	if result != 0 {
		t.Errorf("Для пустого слайса: ожидалось 0, получено %d", result)
	}
	
	// Тест 2: слайс с одним элементом 
	result = maximum([]int{42})
	if result != 42 {
		t.Errorf("Для слайса [42]: ожидалось 42, получено %d", result)
	}
	
	// Тест 3: несколько элементов 
	result = maximum([]int{1, 3, 2})
	if result != 3 {
		t.Errorf("Для слайса [1, 3, 2]: ожидалось 3, получено %d", result)
	}
	
	// Тест 4: все одинаковые 
	result = maximum([]int{5, 5, 5, 5})
	if result != 5 {
		t.Errorf("Для слайса [5, 5, 5, 5]: ожидалось 5, получено %d", result)
	}
	
	// Тест 5: отрицательные числа 
	result = maximum([]int{-5, -1, -3})
	if result != -1 {
		t.Errorf("Для слайса [-5, -1, -3]: ожидалось -1, получено %d", result)
	}
}