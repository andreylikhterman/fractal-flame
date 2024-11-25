package input

import (
	"bufio"
	"flame/internal/domain"
	"flame/pkg/filter"
	types "flame/pkg/type"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
)

type NumberInt interface {
	int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64
}

type ConsoleReader struct{}

func NewConsoleReader() *ConsoleReader {
	return &ConsoleReader{}
}

func (ConsoleReader) Read(config *domain.Config) {
	config.Width = ReadInt("Введите ширину изображения: ", filter.InRange[int](1, 5000))
	config.Height = ReadInt("Введите высоту изображения: ", filter.InRange[int](1, 5000))
	config.Iterations = ReadInt("Введите количество итераций: ", filter.InRange[int](1, math.MaxInt))

	DisplayTransformatorOptions()

	NumberTransformations := ReadSlice("Введите номера трансформаций через пробел: ", filter.InRange(0, len(domain.Transformations)-1))

	config.Transformations = make([]domain.Transformation, 0)
	config.AddTransformators(NumberTransformations...)
}

func ReadInt[T NumberInt](str string, filterFunc func(T) (bool, string)) T {
	var number T

	for {
		fmt.Print(str)
		_, err := fmt.Scan(&number)

		if err != nil {
			fmt.Printf("Неверный тип, требуемый %s\n", reflect.TypeOf(number).String())
			//nolint:errcheck // Очистка ввода, ошибки не возникает
			fmt.Scanln()

			continue
		}

		ok, message := filterFunc(number)
		if !ok {
			fmt.Println(message)
			continue
		}

		break
	}

	return number
}

func ReadSlice[T any](str string, filterFunc func(T) (bool, string)) []T {
	var result []T

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(str)
		scanner.Scan()
		line := scanner.Text()

		elements := strings.Fields(line)
		array, isCorrect := processElements(elements, filterFunc)

		if !isCorrect {
			continue
		}

		if len(array) == 0 {
			fmt.Println("Ошибка: ничего не введено.")
			continue
		}

		result = array

		break
	}

	return result
}

func processElements[T any](elements []string, filterFunc func(T) (bool, string)) ([]T, bool) {
	array := make([]T, 0, len(elements))

	for _, element := range elements {
		value, err := types.Convert[T](element)
		if err != nil {
			fmt.Printf("Ошибка: '%s' не является корректным значением.\n", element)
			return nil, false
		}

		ok, message := filterFunc(value)
		if !ok {
			fmt.Println(message)
			return nil, false
		}

		array = append(array, value)
	}

	return array, true
}

func DisplayTransformatorOptions() {
	fmt.Println("Выды трансформаций:")

	for ind, trans := range domain.Transformations {
		fmt.Printf("%d: %s\n", ind, trans.GetType())
	}
}
