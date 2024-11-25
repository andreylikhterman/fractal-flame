package domain

import (
	"math"
	"math/rand"
)

const maxRGBValue = 255

type AffineCoefficients struct {
	A, B, C, D, E, F float64
}

func RandomCoefficients(count int) []AffineCoefficients {
	defaultRange := 1.5
	coefficients := make([]AffineCoefficients, count)

	for i := range coefficients {
		coefficients[i] = RandomCoefficientsWithRange(defaultRange)
	}

	return coefficients
}

func RandomCoefficientsWithRange(rangeValue float64) AffineCoefficients {
	a := RandomValue(rangeValue)
	b := RandomValue(rangeValue)
	c := RandomValue(rangeValue)
	d := RandomValue(rangeValue)
	e := RandomValue(rangeValue)
	f := RandomValue(rangeValue)

	for !isValidCoefficients(a, b, d, e) {
		a = RandomValue(rangeValue)
		b = RandomValue(rangeValue)
		d = RandomValue(rangeValue)
		e = RandomValue(rangeValue)
	}

	return AffineCoefficients{
		A: a, B: b, C: c, D: d, E: e, F: f,
	}
}

func AffineTransform(point Point, coeff AffineCoefficients) Point {
	x := point.X*coeff.A + point.Y*coeff.B + coeff.C
	y := point.X*coeff.D + point.Y*coeff.E + coeff.F

	return Point{X: x, Y: y}
}

func isValidCoefficients(a, b, d, e float64) bool {
	if math.Pow(a, 2)+math.Pow(d, 2) >= 1 {
		return false
	}

	if math.Pow(b, 2)+math.Pow(e, 2) >= 1 {
		return false
	}

	return math.Pow(a, 2)+math.Pow(d, 2)+math.Pow(b, 2)+math.Pow(e, 2) < 1+math.Pow(a*e-b*d, 2)
}

func RandomValue(rangeValue float64) float64 {
	sign := 1.0
	//nolint:gosec // Используем math/rand, так как высокая криптографическая стойкость не требуется
	if rand.Intn(2) == 0 {
		sign = -1.0
	}

	//nolint:gosec // Используем math/rand, так как высокая криптографическая стойкость не требуется
	return rangeValue * rand.Float64() * sign
}
