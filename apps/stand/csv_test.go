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
		name	string
		input	string
		want 	[]int
		wantErr	error
	} {
		{
			name: 		"valid input",
			input:		validCSV,
			want:		[]int{80, 90, 95, 85},
		},
		{
			name:		"empty CSV",
			input:		"",
			wantErr:	ErrEmptyCSV,
		},
		{
			name: 		"invalid input",
			input:		strings.Replace(validCSV, "100,A,90", "100,A,X", 1),
			wantErr:	ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func (t *testing.T) {
			input := strings.NewReader(tt.input)

			got, err := ReadTemperatures(input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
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
