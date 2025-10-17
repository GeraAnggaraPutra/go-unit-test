package conversion

import (
	"errors"
	"strconv"
)

func ConvertStringToInteger(s string) (number int, err error) {
	number, err = strconv.Atoi(s)
	if err != nil {
		return
	}

	if number <= 0 {
		return number, errors.New("number must be greater than zero")
	}

	return
}
