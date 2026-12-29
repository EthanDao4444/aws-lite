package stand

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReadTemperatures(t *testing.T) {
	validCSV := loadCSV(t, "valid.csv")

	tests := []struct {
		name    string
		input   string
		want    []int
		wantErr error
		wantRow int
	}{
		{
			name:  "valid input",
			input: validCSV,
			want:  []int{80, 90, 95, 85},
		},
		{
			name:    "empty CSV",
			input:   "",
			wantErr: ErrEmptyCSV,
		},
		{
			name:    "invalid header",
			input:   strings.Replace(validCSV, "timestamp_ms,sensor,temperature_c", "x,sensor,temperature_c", 1),
			wantErr: ErrInvalidHeader,
		},
		{
			name:    "invalid first temperature",
			input:   strings.Replace(validCSV, "0,A,80", "0,A,x", 1),
			wantErr: ErrInvalidInput,
			wantRow: 1,
		},
		{
			name:    "invalid second temperature",
			input:   strings.Replace(validCSV, "100,A,90", "100,A,x", 1),
			wantErr: ErrInvalidInput,
			wantRow: 2,
		},
		{
			name:    "invalid last temperature",
			input:   strings.Replace(validCSV, "300,A,85", "300,A,x", 1),
			wantErr: ErrInvalidInput,
			wantRow: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.NewReader(tt.input)

			got, err := ReadTemperatures(input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}

			if tt.wantRow > 0 {
				var rowErr *BadRowError

				if !errors.As(err, &rowErr) {
					t.Fatalf("got error %T (%v), want *BadRowError", err, err)
				}

				if rowErr.Row != tt.wantRow {
					t.Errorf("got error at row %d, want row %d", rowErr.Row, tt.wantRow)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func loadCSV(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", "csv", path))
	if err != nil {
		t.Fatalf("failed to load %s: %v", path, err)
	}

	return string(data)
}
