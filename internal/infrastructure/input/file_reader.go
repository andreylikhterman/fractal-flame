package input

import (
	"flame/internal/domain"
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

const (
	configFilePath = "cmd/flame/config.yaml"
)

type FileReader struct{}

func NewFileReader() *FileReader {
	return &FileReader{}
}

func (fr *FileReader) Read(config *domain.Config) {
	var err error

	if *config, err = ReadConfigFile(configFilePath); err != nil {
		log.Fatalf("Ошибка: %s\n", err)
	}

	if err := CheckFields(config); err != nil {
		log.Fatalf("Ошибка: %s\n", err)
	}
}

func ReadConfigFile(filepath string) (domain.Config, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return domain.Config{}, err
	}
	defer file.Close()

	var config domain.Config

	decoder := yaml.NewDecoder(file)
	err = decoder.Decode(&config)

	if err != nil {
		return domain.Config{}, err
	}

	return config, nil
}

func CheckFields(config *domain.Config) error {
	if config.Threads <= 0 {
		return fmt.Errorf("неверное значение поля num_threads")
	}

	if config.SymmetricalParts <= 0 {
		return fmt.Errorf("неверное значение поля num_symmetrical_parts")
	}

	return nil
}
