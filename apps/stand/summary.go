package stand

import "errors"

// ErrEmptyRun is returned when there are no readings to summarize.
var ErrEmptyRun = errors.New("empty run")

// hotThresholdC is the temperature at or above which a reading is counted.
const hotThresholdC = 90

// Summary describes a run of temperature readings in degrees Celsius.
type Summary struct {
	Count     int
	MeanC     float64
	MaximumC  int
	AtOrAbove int
}

// Summarize computes statistics for readings.
// It returns ErrEmptyRun if readings is empty.
func Summarize(readings []int) (Summary, error) {
	if len(readings) == 0 {
		return Summary{}, ErrEmptyRun
	}

	s := Summary{
		Count:    len(readings),
		MaximumC: readings[0],
	}

	sum := 0
	for _, c := range readings {
		sum += c
		s.MaximumC = max(s.MaximumC, c) // built in since Go 1.21
		if c >= hotThresholdC {
			s.AtOrAbove++
		}
	}
	s.MeanC = float64(sum) / float64(s.Count)

	return s, nil
}