package stand

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
)

func ReadTemperatures(r io.Reader) ([]int, error) {
	reader := csv.NewReader(r)
	header, err := reader.Read()

	if err == io.EOF {
		return nil, fmt.Errorf("no header: %w", ErrEmptyCSV)
	}

	if err != nil {
		return nil, fmt.Errorf("parsing header: %w", err)
	}

	// check if header is valid
	expectedHeader := []string{
		"timestamp_ms",
		"sensor",
		"temperature_c",
	}

	if !slices.Equal(header, expectedHeader) {
		return nil, fmt.Errorf("header is not the same as expected header: %w", ErrInvalidHeader)
	}

	var temperatures []int
	rowNumber := 0

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		rowNumber++

		if err != nil {
			var parseErr *csv.ParseError

			if errors.As(err, &parseErr) {
				return nil, &BadRowError{
					Row: rowNumber,
					Err: err,
				}
			}
			return nil, fmt.Errorf("error when reading input: %w", err)
		}

		temperature, err := strconv.Atoi(record[2])
		if err != nil {
			return nil, &BadRowError{
				Row: rowNumber,
				Err: err,
			}
		}

		temperatures = append(temperatures, temperature)
	}

	return temperatures, nil
}
