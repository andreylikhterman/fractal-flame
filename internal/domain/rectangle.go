package domain

import "math/rand"

type Rectangle struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

func NewRectangle(x, y, width, height float64) Rectangle {
	return Rectangle{X: x, Y: y, Width: width, Height: height}
}

func (rect Rectangle) RandomPoint() Point {
	//nolint:gosec // Используем math/rand, так как высокая криптографическая стойкость не требуется
	x := rand.Float64()*rect.Width + rect.X
	//nolint:gosec // Используем math/rand, так как высокая криптографическая стойкость не требуется
	y := rand.Float64()*rect.Height + rect.Y

	return Point{X: x, Y: y}
}

func (rect Rectangle) Contains(x, y float64) bool {
	return x >= rect.X && x <= rect.X+rect.Width && y >= rect.Y && y <= rect.Y+rect.Height
}
