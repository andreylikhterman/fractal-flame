package generator

import (
	"flame/internal/domain"
	random "flame/pkg/random"
	"math"
	"sync"
	"sync/atomic"
)

type MultiThreadedGenerator struct {
	world              domain.Rectangle
	affineCoefficients []domain.AffineCoefficients
	colors             []domain.Color
}

func NewMultiThreadedGenerator() *MultiThreadedGenerator {
	return &MultiThreadedGenerator{
		world:              domain.NewRectangle(minX, minY, maxX-minX, maxY-minY),
		affineCoefficients: domain.RandomCoefficients(countCoefficients),
		colors:             domain.RandomColors(countCoefficients),
	}
}

func (mtg *MultiThreadedGenerator) Generate(config domain.Config) domain.FractalImage {
	fractalImage := domain.NewFractalImage(config.Width, config.Height)

	var wg sync.WaitGroup

	generateImage := func(count int, seed int64) {
		defer wg.Done()

		rand := random.NewRand(seed)

		for i := 0; i < count; i++ {
			point := mtg.world.RandomPoint()

			for j := shift; j < iterPerSample; j++ {
				index := random.Index(rand, mtg.affineCoefficients)

				coefficients := mtg.affineCoefficients[index]
				point = domain.AffineTransform(point, coefficients)

				transformation := *random.Element(rand, config.Transformations)
				point := transformation.Transform(point)

				if j >= 0 {
					theta := 0.0
					for s := 0; s < config.SymmetricalParts; s++ {
						rotatedPoint := domain.Rotate(point, theta)

						if mtg.world.Contains(rotatedPoint.X, rotatedPoint.Y) {
							pixel := mapPoint(rotatedPoint, mtg.world, fractalImage)
							mtg.processPixel(pixel, mtg.colors[index])
						}

						theta += (2 * math.Pi) / float64(config.SymmetricalParts)
					}
				}
			}
		}
	}

	totalTasks := config.Iterations
	countIterationsInThread := (config.Iterations + config.Threads - 1) / config.Threads

	for totalTasks > 0 {
		wg.Add(1)

		go generateImage(min(countIterationsInThread, totalTasks), int64(totalTasks))
		totalTasks -= countIterationsInThread
	}

	wg.Wait()
	gammaCorrection(fractalImage)

	return *fractalImage
}

func (mtg *MultiThreadedGenerator) processPixel(pixel *domain.Pixel, color domain.Color) {
	if pixel != nil {
		if atomic.LoadUint32(&pixel.HitCount) == 0 {
			atomic.StoreUint32(&pixel.Color.R, color.R)
			atomic.StoreUint32(&pixel.Color.G, color.G)
			atomic.StoreUint32(&pixel.Color.B, color.B)
		} else {
			currentR := atomic.LoadUint32(&pixel.Color.R)
			currentG := atomic.LoadUint32(&pixel.Color.G)
			currentB := atomic.LoadUint32(&pixel.Color.B)

			averageR := (currentR + color.R) / 2
			averageG := (currentG + color.G) / 2
			averageB := (currentB + color.B) / 2

			atomic.StoreUint32(&pixel.Color.R, averageR)
			atomic.StoreUint32(&pixel.Color.G, averageG)
			atomic.StoreUint32(&pixel.Color.B, averageB)
		}

		atomic.AddUint32(&pixel.HitCount, 1)
	}
}
