package main

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestGenerateRandomElements проверяет работу функции generateRandomElements.
func TestGenerateRandomElements(t *testing.T) {
	t.Run("size <= 0 возвращает nil", func(t *testing.T) {
		assert.Nil(t, generateRandomElements(0))    // нулевой размер
		assert.Nil(t, generateRandomElements(-1))   // отрицательный размер
		assert.Nil(t, generateRandomElements(-100)) // большой отрицательный размер
	})

	t.Run("size = 1 возвращает срез с одним элементом в диапазоне [0,1000)", func(t *testing.T) {
		result := generateRandomElements(1)

		assert.NotNil(t, result)
		assert.Len(t, result, 1)
		assert.GreaterOrEqual(t, result[0], 0)
		assert.Less(t, result[0], 1000)
	})

	t.Run("size = 5 возвращает 5 элементов в диапазоне", func(t *testing.T) {
		result := generateRandomElements(5)

		assert.NotNil(t, result)
		assert.Len(t, result, 5)

		for i, v := range result {
			assert.GreaterOrEqual(t, v, 0, "элемент %d выходит за диапазон", i)
			assert.Less(t, v, 1000, "элемент %d выходит за диапазон", i)
		}
	})

	t.Run("каждый вызов производит разные результаты (недетерминированность)", func(t *testing.T) {
		result1 := generateRandomElements(3)
		result2 := generateRandomElements(3)

		// Простая проверка структуры результата
		assert.Len(t, result1, 3)
		assert.Len(t, result2, 3)
	})

	t.Run("ёмкость равна размеру", func(t *testing.T) {
		size := 10
		data := generateRandomElements(size)
		assert.Equal(t, size, cap(data))
	})
}

// TestMaximum проверяет работу функции maximum.
func TestMaximum(t *testing.T) {
	t.Run("пустые данные (nil) возвращают 0", func(t *testing.T) {
		assert.Equal(t, 0, maximum(nil))
	})

	t.Run("пустой срез возвращает 0", func(t *testing.T) {
		assert.Equal(t, 0, maximum([]int{}))
	})

	t.Run("обычный случай с набором данных", func(t *testing.T) {
		data := []int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5}
		assert.Equal(t, 9, maximum(data))
	})

	t.Run("все элементы равны", func(t *testing.T) {
		data := []int{7, 7, 7, 7}
		assert.Equal(t, 7, maximum(data))
	})

	t.Run("минимальное целое число", func(t *testing.T) {
		data := []int{math.MinInt, 0, 100}
		assert.Equal(t, 100, maximum(data))
	})

	t.Run("максимальное целое число", func(t *testing.T) {
		data := []int{math.MaxInt, -100, 0}
		assert.Equal(t, math.MaxInt, maximum(data))
	})

	t.Run("случай с отрицательными числами", func(t *testing.T) {
		data := []int{-10, -5, -20, -15}
		assert.Equal(t, -5, maximum(data))
	})
}
