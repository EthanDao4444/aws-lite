package stand

import (
	"io"
	"encoding/csv"
	"slices"
)

func ReadTemperatures(r io.Reader) ([]int, error) {
	reader := csv.NewReader(r)
	header, err := reader.Read()

	if err == io.EOF {
		return nil, ErrEmptyCSV
	} else if err != nil {
		return nil, ErrInvalidHeader
	} else {
		// check if header is valid
		expectedHeader := []string{
			"timestamp_ms",
			"sensor",
			"temperature_c",
		}

		if !slices.Equal(header, expectedHeader) {
			return nil, ErrInvalidHeader
		}

		return nil, nil
	}
}
