package hints

import (
	"image"
	"slices"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/adapter/overlay/render/badge"
	"github.com/y3owk1n/neru/v2/internal/config"
)

// The label of a default style is 16 pt high.
func TestStyleMode_Covered(t *testing.T) {
	tests := []struct {
		name  string
		rows  []int
		scale float64
		want  []int
	}{
		{"none", nil, 1, nil},
		{"apart", []int{100, 140, 180}, 1, nil},
		{"apart at 100% and not at 300%", []int{100, 140, 180}, 3, []int{0}},
		{"a column", []int{100, 110, 120, 130, 140}, 1, []int{0, 2}},
		{"two stacks", []int{100, 110, 300, 310}, 1, []int{0, 2}},
	}

	style := BuildStyle(config.DefaultConfig().Hints, &mockThemeProvider{})

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			drawn := make([]*Hint, len(test.rows))
			for index, y := range test.rows {
				drawn[index] = NewHint("AS", image.Pt(200, y), image.Pt(80, 20), "")
			}

			if got := style.Covered(
				drawn,
				badge.HintBelow,
				test.scale,
			); !slices.Equal(
				got,
				test.want,
			) {
				t.Errorf("Covered() = %v, want %v", got, test.want)
			}
		})
	}
}
