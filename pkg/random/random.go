package random

import (
	"log"
	"math/rand"
)

func Element[T any](rnd *rand.Rand, array []T) *T {
	if len(array) == 0 {
		log.Fatal("Массив пустой")
	}

	return &array[rnd.Intn(len(array))]
}

func Index[T any](rnd *rand.Rand, array []T) int {
	return rnd.Intn(len(array))
}

func NewRand(seed int64) *rand.Rand {
	//nolint:gosec // Используем math/rand, так как высокая криптографическая стойкость не требуется
	return rand.New(rand.NewSource(seed))
}
