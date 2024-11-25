package types

import "fmt"

func Convert[T any](element string) (T, error) {
	var value T
	_, err := fmt.Sscan(element, &value)

	return value, err
}
