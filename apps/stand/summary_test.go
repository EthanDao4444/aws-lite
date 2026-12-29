package stand

import (
	"errors"
	"testing"
)

func TestSummarize(t *testing.T) {
	tests := []struct {
		name     string
		readings []int
		want     Summary
		wantErr  error
	}{
		{
			name:     "mixed readings",
			readings: []int{80, 90, 95, 85},
			want:     Summary{Count: 4, MeanC: 87.5, MaximumC: 95, AtOrAbove: 2},
		},
		{
			name:     "single reading below threshold",
			readings: []int{89},
			want:     Summary{Count: 1, MeanC: 89, MaximumC: 89},
		},
		{
			name:     "all below -999",
			readings: []int{-1500, -1000},
			want:     Summary{Count: 2, MeanC: -1250, MaximumC: -1000},
		},
		{
			name:     "nil slice",
			readings: nil,
			wantErr:  ErrEmptyRun,
		},
		{
			name:     "empty slice",
			readings: []int{},
			wantErr:  ErrEmptyRun,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Summarize(tt.readings)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Summarize(%v) error = %v, want %v", tt.readings, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Summarize(%v) = %+v, want %+v", tt.readings, got, tt.want)
			}
		})
	}
}
