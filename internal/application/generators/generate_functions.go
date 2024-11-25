package generator

import (
	"flame/internal/domain"
	"math"
)

func mapPoint(point domain.Point, world domain.Rectangle, fractalImage *domain.FractalImage) *domain.Pixel {
	x := fractalImage.Width - int((world.X+world.Width-point.X)/(world.Width)*float64(fractalImage.Width))
	y := fractalImage.Height - int((world.Y+world.Height-point.Y)/(world.Height)*float64(fractalImage.Height))

	if x < fractalImage.Width && y < fractalImage.Height {
		return fractalImage.GetPixel(x, y)
	}

	return nil
}

func gammaCorrection(fractalImage *domain.FractalImage) {
	maxNormal := 0.0
	gamma := 2.2

	for row := 0; row < fractalImage.Width; row++ {
		for col := 0; col < fractalImage.Height; col++ {
			pixel := fractalImage.GetPixel(row, col)
			if pixel.HitCount != 0 {
				pixel.Normal = math.Log10(float64(pixel.HitCount))
				if pixel.Normal > maxNormal {
					maxNormal = pixel.Normal
				}
			}
		}
	}

	for row := 0; row < fractalImage.Width; row++ {
		for col := 0; col < fractalImage.Height; col++ {
			pixel := fractalImage.GetPixel(row, col)
			if pixel.HitCount != 0 {
				pixel.Normal /= maxNormal
				scale := math.Pow(pixel.Normal, 1.0/gamma)
				pixel.Color.R = uint32(float64(pixel.Color.R) * scale)
				pixel.Color.G = uint32(float64(pixel.Color.G) * scale)
				pixel.Color.B = uint32(float64(pixel.Color.B) * scale)
			}
		}
	}
}
