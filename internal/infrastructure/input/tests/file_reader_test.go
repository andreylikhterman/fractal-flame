package input_test

import (
	"flame/internal/domain"
	"flame/internal/infrastructure/input"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func createTempConfigFile(content string) (name string, remove func()) {
	file, err := os.CreateTemp("", "config.yaml")
	if err != nil {
		panic(err)
	}

	_, _ = file.WriteString(content)

	_ = file.Close()

	return file.Name(), func() {
		os.Remove(file.Name())
	}
}

func TestReadConfigFile_Valid(t *testing.T) {
	configContent := `
num_threads: 4
num_symmetrical_parts: 6
`

	filepath, cleanup := createTempConfigFile(configContent)
	defer cleanup()

	config, err := input.ReadConfigFile(filepath)
	assert.NoError(t, err)
	assert.Equal(t, 4, config.Threads)
	assert.Equal(t, 6, config.SymmetricalParts)
}

func TestReadConfigFile_FileNotFound(t *testing.T) {
	_, err := input.ReadConfigFile("nonexistent.yaml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no such file or directory")
}

func TestCheckFields_Valid(t *testing.T) {
	config := domain.Config{
		Threads:          4,
		SymmetricalParts: 6,
	}

	err := input.CheckFields(&config)
	assert.NoError(t, err)
}

func TestCheckFields_InvalidThreads(t *testing.T) {
	config := domain.Config{
		Threads:          0,
		SymmetricalParts: 6,
	}

	err := input.CheckFields(&config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "неверное значение поля num_threads")
}

func TestCheckFields_InvalidSymmetricalParts(t *testing.T) {
	config := domain.Config{
		Threads:          4,
		SymmetricalParts: 0,
	}

	err := input.CheckFields(&config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "неверное значение поля num_symmetrical_parts")
}
