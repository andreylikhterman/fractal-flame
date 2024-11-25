package input_test

import (
	"flame/internal/domain"
	"flame/internal/infrastructure/input"
	"flame/pkg/filter"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func mockInput(inputStr string) func() {
	oldStdin := os.Stdin
	r, w, _ := os.Pipe()

	//nolint:errcheck // Это тесты, в этом методе не возникнет ошибки
	w.WriteString(inputStr)
	w.Close()

	os.Stdin = r

	return func() {
		os.Stdin = oldStdin
	}
}

func TestReadInt(t *testing.T) {
	defer mockInput("42\n")()

	result := input.ReadInt("Введите число: ", filter.InRange[int](1, 100))
	assert.Equal(t, 42, result)
}

func TestReadSlice(t *testing.T) {
	defer mockInput("1 2 3\n")()

	result := input.ReadSlice("Введите числа: ", filter.InRange[int](1, 10))
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestConsoleReader_Read(t *testing.T) {
	inputValues := strings.Join([]string{
		"1920",
		"1080",
		"10000",
		"0 1",
	}, "\n")

	defer mockInput(inputValues)()

	reader := input.NewConsoleReader()
	config := &domain.Config{}
	reader.Read(config)

	assert.Equal(t, 1920, config.Width)
	assert.Equal(t, 1080, config.Height)
	assert.Equal(t, 10000, config.Iterations)
	assert.Len(t, config.Transformations, 2)
}
