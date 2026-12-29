package stand

import (
	"encoding/csv"
	"io"
	"slices"
	"strconv"
)

func ReadTemperatures(r io.Reader) ([]int, error) {
	reader := csv.NewReader(r)
	header, err := reader.Read()

	if err == io.EOF {
		return nil, ErrEmptyCSV
	}

	if err != nil {
		return nil, ErrInvalidHeader
	}

	// check if header is valid
	expectedHeader := []string{
		"timestamp_ms",
		"sensor",
		"temperature_c",
	}

	if !slices.Equal(header, expectedHeader) {
		return nil, ErrInvalidHeader
	}

	var temperatures []int
	rowNumber := 0

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, ErrInvalidInput
		}

		rowNumber += 1

		temperature, err := strconv.Atoi(record[2])
		if err != nil {
			return nil, &BadRowError{
				Row: rowNumber,
				Err: ErrInvalidInput,
			}
		}

		temperatures = append(temperatures, temperature)
	}

	return temperatures, nil
}
