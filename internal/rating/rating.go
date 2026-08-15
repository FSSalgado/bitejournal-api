package rating

import (
	"errors"
	"strconv"
	"unicode"
)

type Rating struct {
	value int
}

func ParseRating(s string) (Rating, error) {
	if s == "" || len(s) > 1 || !unicode.IsDigit(rune(s[0])) {
		return Rating{}, errors.New("apenas valores numericos de 1 digito")
	}
	value, err := strconv.Atoi(s)
	if err != nil || value < 1 || value > 5 {
		return Rating{}, errors.New("apenas valores numericos entre 1 e 5")
	}
	return Rating{value: value}, nil
}

func (r Rating) Valid() bool {
	return r.value >= 1 && r.value <= 5
}

type Validator interface {
	Valid() bool
}

func (r Rating) Value() int {
	return r.value
}
