package cricket

import (
	"slices"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestAim(t *testing.T) {
	t.Parallel()
	// marks are the first marks of a player's numbers, the others have none.
	marks := func(n int, first ...int) []int {
		return append(slices.Clone(first), make([]int, n-len(first))...)
	}
	closed := []int{3, 3, 3, 3, 3, 3, 3}
	for _, tc := range []struct {
		name          string
		settings      Settings
		bot, opponent []int
		want          throw.Dart
	}{
		{"a new leg", Settings{}, marks(7), marks(7), throw.Dart{Number: 20, Segment: dartboard.Triple}},
		{"the 20 closed", Settings{}, marks(7, 3), marks(7), throw.Dart{Number: 19, Segment: dartboard.Triple}},
		{"only the bull open", Settings{}, []int{3, 3, 3, 3, 3, 3, 1}, marks(7), throw.Dart{Number: dartboard.BullNumber, Segment: dartboard.Bullseye}},
		{"all closed, the opponent's 20 dead", Settings{}, closed, marks(7, 3, 0), throw.Dart{Number: 19, Segment: dartboard.Triple}},
		{"from ten, the 15 closed", Settings{FromTen: true}, marks(12, 3, 3, 3, 3, 3, 3), marks(12), throw.Dart{Number: 14, Segment: dartboard.Triple}},
	} {
		tc.settings.Variant = VariantStandard
		st := State{Targets: tc.settings.Targets(), Players: []PlayerState{{PlayerID: 1, Marks: tc.bot}, {PlayerID: 2, Marks: tc.opponent}}}
		got := Aim(tc.settings, st, 1)
		if got.Number != tc.want.Number || got.Segment != tc.want.Segment {
			t.Errorf("%s: aims at %v, want %v", tc.name, got, tc.want)
		}
	}
}
