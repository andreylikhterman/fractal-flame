package domain

import "math"

var Transformations = []Transformation{
	LinearTransformation{},
	SinTransformation{},
	SphericalTransformation{},
	SwirlTransformation{},
	HorseshoeTransformation{},
	HandkerchiefTransformation{},
	HeartTransformation{},
	SpiralTransformation{},
	DiscTransformation{},
}

type Transformation interface {
	Transform(point Point) Point
	GetType() string
}

type LinearTransformation struct{}
type SinTransformation struct{}
type SphericalTransformation struct{}
type SwirlTransformation struct{}
type HorseshoeTransformation struct{}
type HandkerchiefTransformation struct{}
type HeartTransformation struct{}
type SpiralTransformation struct{}
type DiscTransformation struct{}

func (LinearTransformation) Transform(point Point) Point {
	return point
}

func (SinTransformation) Transform(point Point) Point {
	newX, newY := math.Sin(point.X), math.Sin(point.Y)

	return NewPoint(newX, newY)
}

func (SphericalTransformation) Transform(point Point) Point {
	r := point.X*point.X + point.Y*point.Y
	newX := point.X / r
	newY := point.Y / r

	return NewPoint(newX, newY)
}

func (SwirlTransformation) Transform(point Point) Point {
	r2 := point.X*point.X + point.Y*point.Y
	newX := point.X*math.Sin(r2) - point.Y*math.Cos(r2)
	newY := point.X*math.Cos(r2) + point.Y*math.Sin(r2)

	return NewPoint(newX, newY)
}

func (HorseshoeTransformation) Transform(point Point) Point {
	r := math.Sqrt(point.X*point.X + point.Y*point.Y)
	newX := (point.X - point.Y) * (point.X + point.Y) / r
	newY := 2 * point.X * point.Y / r

	return NewPoint(newX, newY)
}

func (HandkerchiefTransformation) Transform(point Point) Point {
	r := math.Sqrt(point.X*point.X + point.Y*point.Y)
	alpha := math.Atan2(point.X, point.Y)
	newX := r * math.Sin(alpha+r)
	newY := r * math.Cos(alpha-r)

	return NewPoint(newX, newY)
}

func (HeartTransformation) Transform(point Point) Point {
	r := math.Sqrt(point.X*point.X + point.Y*point.Y)
	alpha := math.Atan2(point.X, point.Y)
	newX := r * math.Sin(alpha*r)
	newY := -r * math.Cos(alpha*r)

	return NewPoint(newX, newY)
}

func (SpiralTransformation) Transform(point Point) Point {
	r := math.Sqrt(point.X*point.X + point.Y*point.Y)
	alpha := math.Atan2(point.X, point.Y)
	newX := 1 / r * (math.Cos(alpha) + math.Sin(r))
	newY := 1 / r * (math.Sin(alpha) - math.Cos(r))

	return NewPoint(newX, newY)
}

func (DiscTransformation) Transform(point Point) Point {
	r := math.Sqrt(point.X*point.X + point.Y*point.Y)
	alpha := math.Atan2(point.X, point.Y)
	newX := (alpha / math.Pi) * math.Sin(math.Pi*r)
	newY := (alpha / math.Pi) * math.Cos(math.Pi*r)

	return NewPoint(newX, newY)
}

func (LinearTransformation) GetType() string {
	return "linear"
}

func (SinTransformation) GetType() string {
	return "sin"
}

func (SphericalTransformation) GetType() string {
	return "spherical"
}

func (SwirlTransformation) GetType() string {
	return "swirl"
}

func (HorseshoeTransformation) GetType() string {
	return "horseshoe"
}

func (HandkerchiefTransformation) GetType() string {
	return "handkerchief"
}

func (HeartTransformation) GetType() string {
	return "heart"
}

func (SpiralTransformation) GetType() string {
	return "spiral"
}

func (DiscTransformation) GetType() string {
	return "disc"
}
