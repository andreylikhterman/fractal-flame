package domain

type Pixel struct {
	Color    Color
	Normal   float64
	HitCount uint32
}

func (pixel *Pixel) ChangeColor(color Color) {
	pixel.Color = color
}
