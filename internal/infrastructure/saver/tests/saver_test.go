package saver_test

import (
	"flame/internal/domain"
	"flame/internal/infrastructure/saver"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSimpleSaver_Save(t *testing.T) {
	fractalImage := domain.FractalImage{
		Width:  10,
		Height: 10,
		Pixels: make([]domain.Pixel, 100),
	}

	for i := range fractalImage.Pixels {
		fractalImage.Pixels[i] = domain.Pixel{
			Color: domain.Color{
				R: 255,
				G: 0,
				B: 0,
			},
		}
	}

	saverImage := saver.New()

	formats := []saver.ImageFormat{saver.PNG, saver.JPEG, saver.BMP}

	for _, format := range formats {
		t.Run(string(format), func(t *testing.T) {
			err := saverImage.Save(fractalImage, format)

			assert.NoError(t, err)

			filePath := "fractal_flame." + string(format)
			_, err = os.Stat(filePath)
			assert.NoError(t, err)

			err = os.Remove(filePath)
			assert.NoError(t, err)
		})
	}
}

func TestSimpleSaver_Save_InvalidFormat(t *testing.T) {
	fractalImage := domain.FractalImage{
		Width:  10,
		Height: 10,
		Pixels: make([]domain.Pixel, 100),
	}

	for i := range fractalImage.Pixels {
		fractalImage.Pixels[i] = domain.Pixel{
			Color: domain.Color{
				R: 255,
				G: 255,
				B: 255,
			},
		}
	}

	saverImage := saver.New()

	invalidFormat := saver.ImageFormat("invalid")

	err := saverImage.Save(fractalImage, invalidFormat)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "неверный формат")
}
