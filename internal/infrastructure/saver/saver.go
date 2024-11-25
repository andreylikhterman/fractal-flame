package saver

import (
	"flame/internal/domain"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"

	"golang.org/x/image/bmp"
)

type ImageFormat string

const (
	JPEG ImageFormat = "jpeg"
	BMP  ImageFormat = "bmp"
	PNG  ImageFormat = "png"
)

type SimpleSaver struct{}

func New() *SimpleSaver {
	return &SimpleSaver{}
}

func (saver *SimpleSaver) Save(fractalImage domain.FractalImage, format ImageFormat) error {
	img := saver.CreateImage(fractalImage)

	path := fmt.Sprintf("%s.%s", "fractal_flame", format)

	switch format {
	case JPEG, BMP, PNG:
		break
	default:
		return fmt.Errorf("неверный формат: %s", format)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("не удалось создать файл: %s", err)
	}
	defer file.Close()

	switch format {
	case PNG:
		if err := png.Encode(file, img); err != nil {
			return fmt.Errorf("не удалось сохранить PNG: %s", err)
		}
	case JPEG:
		if err := jpeg.Encode(file, img, nil); err != nil {
			return fmt.Errorf("не удалось сохранить JPEG: %s", err)
		}
	case BMP:
		if err := bmp.Encode(file, img); err != nil {
			return fmt.Errorf("не удалось сохранить BMP: %s", err)
		}
	default:
		return fmt.Errorf("неизвестный формат: %s", format)
	}

	return nil
}

func (saver *SimpleSaver) CreateImage(fractalImage domain.FractalImage) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fractalImage.Width, fractalImage.Height))

	for y := 0; y < fractalImage.Height; y++ {
		for x := 0; x < fractalImage.Width; x++ {
			pixel := fractalImage.GetPixel(x, y)
			colorPixel := color.RGBA{
				//nolint:gosec // Цвета выбираются случайно из промежутка [0, 255], гарантируется, что переполнения uint8 не будет
				R: uint8(pixel.Color.R),
				//nolint:gosec // Аналогично
				G: uint8(pixel.Color.G),
				//nolint:gosec // Аналогично
				B: uint8(pixel.Color.B),
			}
			img.Set(x, y, colorPixel)
		}
	}

	return img
}
