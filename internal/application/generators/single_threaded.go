package generator

import (
	"flame/internal/domain"
	random "flame/pkg/random"
	"math"
	"math/rand"
)

const (
	shift             = -20
	countCoefficients = 8
	iterPerSample     = 50
	seed              = 10
	minX              = -1.0
	minY              = -1.0
	maxX              = 1.0
	maxY              = 1.0
)

type SingleThreadedGenerator struct {
	world              domain.Rectangle
	affineCoefficients []domain.AffineCoefficients
	colors             []domain.Color
	rand               *rand.Rand
}

func NewSingleThreadedGenerator() *SingleThreadedGenerator {
	return &SingleThreadedGenerator{
		world:              domain.NewRectangle(minX, minY, maxX-minX, maxY-minY),
		affineCoefficients: domain.RandomCoefficients(countCoefficients),
		colors:             domain.RandomColors(countCoefficients),
		//nolint:gosec // Используем math/rand, так как высокая криптографическая стойкость не требуется
		rand: rand.New(rand.NewSource(seed)),
	}
}

func (stg *SingleThreadedGenerator) Generate(config domain.Config) domain.FractalImage {
	fractalImage := domain.NewFractalImage(config.Width, config.Height)

	for i := 0; i < config.Iterations; i++ {
		point := stg.world.RandomPoint()

		for j := shift; j < iterPerSample; j++ {
			index := random.Index(stg.rand, stg.affineCoefficients)

			coefficients := stg.affineCoefficients[index]
			point = domain.AffineTransform(point, coefficients)

			transformation := *random.Element(stg.rand, config.Transformations)
			point := transformation.Transform(point)

			if j >= 0 {
				theta := 0.0
				for s := 0; s < config.SymmetricalParts; s++ {
					rotatedPoint := domain.Rotate(point, theta)

					if stg.world.Contains(rotatedPoint.X, rotatedPoint.Y) {
						pixel := mapPoint(rotatedPoint, stg.world, fractalImage)
						stg.processPixel(pixel, stg.colors[index])
					}

					theta += (2 * math.Pi) / float64(config.SymmetricalParts)
				}
			}
		}
	}

	gammaCorrection(fractalImage)

	return *fractalImage
}

func (stg *SingleThreadedGenerator) processPixel(pixel *domain.Pixel, color domain.Color) {
	if pixel != nil {
		if pixel.HitCount == 0 {
			pixel.Color.R = color.R
			pixel.Color.G = color.G
			pixel.Color.B = color.B
		} else {
			pixel.Color.R = (pixel.Color.R + color.R) / 2
			pixel.Color.G = (pixel.Color.G + color.G) / 2
			pixel.Color.B = (pixel.Color.B + color.B) / 2
		}

		pixel.HitCount++
	}
}
