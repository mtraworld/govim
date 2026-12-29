package hints

import (
	"image"
	"slices"

	"github.com/y3owk1n/neru/v2/internal/adapter/overlay/render/badge"
)

// Covered returns the indexes of the hints whose badge a later one covers, in
// draw order. It skips a hint that overlaps one already returned, so all of
// them are readable once drawn on top.
func (s StyleMode) Covered(hints []*Hint, offset badge.HintOffset, scale float64) []int {
	badges := make([]image.Rectangle, len(hints))
	for index, hint := range hints {
		badges[index] = s.Layout(hint, hint.Position(), offset, scale).Badge
	}

	var covered []int

	for index, bounds := range badges {
		if slices.ContainsFunc(badges[index+1:], bounds.Overlaps) &&
			!slices.ContainsFunc(covered, func(i int) bool { return bounds.Overlaps(badges[i]) }) {
			covered = append(covered, index)
		}
	}

	return covered
}
