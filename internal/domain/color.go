package domain

import "math/rand"

type Color struct {
	R, G, B uint32
}

func NewColor(r, g, b uint32) Color {
	return Color{R: r, G: g, B: b}
}

func RandomColors(count int) []Color {
	colors := make([]Color, count)
	for i := range colors {
		//nolint:gosec // Используем math/rand, так как высокая криптографическая стойкость не требуется
		colors[i] = NewColor(uint32(rand.Intn(maxRGBValue)), uint32(rand.Intn(maxRGBValue)), uint32(rand.Intn(maxRGBValue)))
	}

	return colors
}
