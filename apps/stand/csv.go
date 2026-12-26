package stand

import (
	"io"
	// "encoding/csv"
	// "slices"
	"errors"
)

var (
	ErrEmptyCSV 		= errors.New("empty CSV")
	ErrInvalidHeader 	= errors.New("invalid CSV header")
	ErrInvalidInput 	= errors.New("invalid input")
)


func ReadTemperatures(r io.Reader) ([]int, error) {
	return nil, ErrInvalidInput	
}