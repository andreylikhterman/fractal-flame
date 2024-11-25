package domain

type FractalImage struct {
	Pixels []Pixel
	Width  int
	Height int
}

func NewFractalImage(width, height int) *FractalImage {
	data := make([]Pixel, width*height)
	return &FractalImage{Pixels: data, Width: width, Height: height}
}

func (fi *FractalImage) Contains(x, y int) bool {
	return x >= 0 && y >= 0 && x < fi.Width && y < fi.Height
}

func (fi *FractalImage) GetPixel(x, y int) *Pixel {
	if !fi.Contains(x, y) {
		return nil
	}

	return &fi.Pixels[y*fi.Width+x]
}
