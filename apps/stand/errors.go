package stand

import (
	"errors"
	"fmt"
)

// sentinel errors
var (
	ErrEmptyCSV      = errors.New("empty CSV") // ErrEmptyCSV: input contains no CSV records.
	ErrInvalidHeader = errors.New("invalid CSV header")
	ErrInvalidInput  = errors.New("invalid input")
	ErrEmptyRun      = errors.New("empty run")
)

// BadRowError identifies an invalid CSV data record.
// Row is one-based and excludes the header.
type BadRowError struct {
	Row int
	Err error
}

func (e *BadRowError) Is(target error) bool {
    return target == ErrInvalidInput
}

func (e *BadRowError) Error() string {
	return fmt.Sprintf("bad row %d: %v", e.Row, e.Err)
}

func (e *BadRowError) Unwrap() error { return e.Err }
