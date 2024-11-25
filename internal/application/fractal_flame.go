package application

import (
	gen "flame/internal/application/generators"
	"flame/internal/domain"
	"flame/internal/infrastructure/saver"
	"log"
)

type Generator interface {
	Generate(domain.Config) domain.FractalImage
}

type Saver interface {
	Save(image domain.FractalImage, format string) error
}

type FractalFlame struct{}

func New() *FractalFlame {
	return &FractalFlame{}
}

func (ff *FractalFlame) Run(config domain.Config) {
	generator := ChooseGenerator(config)
	image := generator.Generate(config)

	saverImage := saver.New()
	err := saverImage.Save(image, "jpeg")

	if err != nil {
		log.Fatalf("Ошибка: %s", err)
	}
}

func ChooseGenerator(config domain.Config) Generator {
	if config.Threads == 1 {
		return gen.NewSingleThreadedGenerator()
	}

	return gen.NewMultiThreadedGenerator()
}
