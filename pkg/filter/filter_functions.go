package filter

import "fmt"

type Number interface {
	int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64 | float32 | float64
}

func InRange[T Number](minValue, maxValue T) func(T) (bool, string) {
	return func(number T) (bool, string) {
		if number < minValue || number > maxValue {
			return false, fmt.Sprintf("%v не входит в диапазон [%v, %v].", number, minValue, maxValue)
		}

		return true, ""
	}
}
