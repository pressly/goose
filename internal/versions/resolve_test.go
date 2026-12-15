package versions

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolveUp(t *testing.T) {
	t.Parallel()
	t.Run("not_allow_missing", func(t *testing.T) {
		// Nothing to apply nil
		got, err := ResolveUp(nil, nil, math.MaxInt64, false)
		require.NoError(t, err)
		require.Empty(t, got)
		// Nothing to apply empty
		got, err = ResolveUp([]int64{}, []int64{}, math.MaxInt64, false)
		require.NoError(t, err)
		require.Empty(t, got)

		// Nothing new
		got, err = ResolveUp([]int64{1, 2, 3}, []int64{1, 2, 3}, math.MaxInt64, false)
		require.NoError(t, err)
		require.Empty(t, got)

		// All new
		got, err = ResolveUp([]int64{1, 2, 3}, []int64{}, math.MaxInt64, false)
		require.NoError(t, err)
		require.Len(t, got, 3)
		require.Equal(t, int64(1), got[0])
		require.Equal(t, int64(2), got[1])
		require.Equal(t, int64(3), got[2])

		// Squashed, no new
		got, err = ResolveUp([]int64{3}, []int64{3}, math.MaxInt64, false)
		require.NoError(t, err)
		require.Empty(t, got)
		// Squashed, 1 new
		got, err = ResolveUp([]int64{3, 4}, []int64{3}, math.MaxInt64, false)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, int64(4), got[0])

		// Some new with target
		got, err = ResolveUp([]int64{1, 2, 3, 4, 5}, []int64{1, 2}, 4, false)
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Equal(t, int64(3), got[0])
		require.Equal(t, int64(4), got[1]) // up to and including target
		// Some new with zero target
		got, err = ResolveUp([]int64{1, 2, 3, 4, 5}, []int64{1, 2}, 0, false)
		require.NoError(t, err)
		require.Empty(t, got)

		// Error: one missing migrations with max target
		_, err = ResolveUp([]int64{1, 2, 3, 4}, []int64{1 /* 2*/, 3}, math.MaxInt64, false)
		require.Error(t, err)
		require.Equal(t,
			"detected 1 missing (out-of-order) migration lower than database version (3): version 2",
			err.Error(),
		)

		// Error: multiple missing migrations with max target
		_, err = ResolveUp([]int64{1, 2, 3, 4, 5}, []int64{ /* 1 */ 2 /* 3 */, 4, 5}, math.MaxInt64, false)
		require.Error(t, err)
		require.Equal(t,
			"detected 2 missing (out-of-order) migrations lower than database version (5): versions 1,3",
			err.Error(),
		)

		t.Run("target_lower_than_max", func(t *testing.T) {

			// These tests are a bit of an edge case but an important one worth documenting. There
			// can be missing migrations above and/or below the target version which itself can be
			// lower than the max db version. For example, migrations 1,2,3,4 in the filesystem, and
			// migrations 1,2,4 applied to the database and the user requested target 2. Technically
			// there are no missing migrations based on the target version since 1,2 have been
			// applied, but there is 1 missing migration (3) based on the max db version. Should
			// this return an error, or report no pending migrations?
			//
			// We've taken the stance that this SHOULD respect the target version and surface an
			// error if there are missing migrations below the target version. This is because the
			// user has explicitly requested a target version and we should respect that.

			got, err = ResolveUp([]int64{1, 2, 3}, []int64{1 /* 2 */, 3}, 1, false)
			require.NoError(t, err)
			require.Empty(t, got)
			got, err = ResolveUp([]int64{1, 2, 3}, []int64{1 /* 2 */, 3}, 2, false)
			require.Error(t, err)
			require.Equal(t,
				"detected 1 missing (out-of-order) migration lower than database version (3), with target version (2): version 2",
				err.Error(),
			)
			got, err = ResolveUp([]int64{1, 2, 3}, []int64{1 /* 2 */, 3}, 3, false)
			require.Error(t, err)
			require.Equal(t,
				"detected 1 missing (out-of-order) migration lower than database version (3), with target version (3): version 2",
				err.Error(),
			)

			_, err = ResolveUp([]int64{1, 2, 3, 4, 5, 6}, []int64{1 /* 2 */, 3, 4 /* 5*/, 6}, 4, false)
			require.Error(t, err)
			require.Equal(t,
				"detected 1 missing (out-of-order) migration lower than database version (6), with target version (4): version 2",
				err.Error(),
			)
			_, err = ResolveUp([]int64{1, 2, 3, 4, 5, 6}, []int64{1 /* 2 */, 3, 4 /* 5*/, 6}, 6, false)
			require.Error(t, err)
			require.Equal(t,
				"detected 2 missing (out-of-order) migrations lower than database version (6), with target version (6): versions 2,5",
				err.Error(),
			)
		})
	})

	t.Run("allow_missing", func(t *testing.T) {
		// Nothing to apply nil
		got, err := ResolveUp(nil, nil, math.MaxInt64, true)
		require.NoError(t, err)
		require.Empty(t, got)
		// Nothing to apply empty
		got, err = ResolveUp([]int64{}, []int64{}, math.MaxInt64, true)
		require.NoError(t, err)
		require.Empty(t, got)

		// Nothing new
		got, err = ResolveUp([]int64{1, 2, 3}, []int64{1, 2, 3}, math.MaxInt64, true)
		require.NoError(t, err)
		require.Empty(t, got)

		// All new
		got, err = ResolveUp([]int64{1, 2, 3}, []int64{}, math.MaxInt64, true)
		require.NoError(t, err)
		require.Len(t, got, 3)
		require.Equal(t, int64(1), got[0])
		require.Equal(t, int64(2), got[1])
		require.Equal(t, int64(3), got[2])

		// Squashed, no new
		got, err = ResolveUp([]int64{3}, []int64{3}, math.MaxInt64, true)
		require.NoError(t, err)
		require.Empty(t, got)
		// Squashed, 1 new
		got, err = ResolveUp([]int64{3, 4}, []int64{3}, math.MaxInt64, true)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, int64(4), got[0])

		// Some new with target
		got, err = ResolveUp([]int64{1, 2, 3, 4, 5}, []int64{1, 2}, 4, true)
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Equal(t, int64(3), got[0])
		require.Equal(t, int64(4), got[1]) // up to and including target
		// Some new with zero target
		got, err = ResolveUp([]int64{1, 2, 3, 4, 5}, []int64{1, 2}, 0, true)
		require.NoError(t, err)
		require.Empty(t, got)

		// No error: one missing
		got, err = ResolveUp([]int64{1, 2, 3}, []int64{1 /* 2*/, 3}, math.MaxInt64, true)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, int64(2), got[0]) // missing

		// No error: multiple missing and new with max target
		got, err = ResolveUp([]int64{1, 2, 3, 4, 5}, []int64{ /* 1 */ 2 /* 3 */, 4}, math.MaxInt64, true)
		require.NoError(t, err)
		require.Len(t, got, 3)
		require.Equal(t, int64(1), got[0]) // missing
		require.Equal(t, int64(3), got[1]) // missing
		require.Equal(t, int64(5), got[2])

		t.Run("target_lower_than_max", func(t *testing.T) {
			got, err = ResolveUp([]int64{1, 2, 3}, []int64{1 /* 2 */, 3}, 1, true)
			require.NoError(t, err)
			require.Empty(t, got)
			got, err = ResolveUp([]int64{1, 2, 3}, []int64{1 /* 2 */, 3}, 2, true)
			require.NoError(t, err)
			require.Len(t, got, 1)
			require.Equal(t, int64(2), got[0]) // missing
			got, err = ResolveUp([]int64{1, 2, 3}, []int64{1 /* 2 */, 3}, 3, true)
			require.NoError(t, err)
			require.Len(t, got, 1)
			require.Equal(t, int64(2), got[0]) // missing

			got, err = ResolveUp([]int64{1, 2, 3, 4, 5, 6}, []int64{1 /* 2 */, 3, 4 /* 5*/, 6}, 4, true)
			require.NoError(t, err)
			require.Len(t, got, 1)
			require.Equal(t, int64(2), got[0]) // missing
			got, err = ResolveUp([]int64{1, 2, 3, 4, 5, 6}, []int64{1 /* 2 */, 3, 4 /* 5*/, 6}, 6, true)
			require.NoError(t, err)
			require.Len(t, got, 2)
			require.Equal(t, int64(2), got[0]) // missing
			require.Equal(t, int64(5), got[1]) // missing
		})
	})

	t.Run("unsorted_input", func(t *testing.T) {
		// Empty database
		fsys := []int64{5, 3, 4, 2, 1}
		got, err := ResolveUp(fsys, nil, math.MaxInt64, false)
		require.NoError(t, err)
		require.Equal(t, []int64{1, 2, 3, 4, 5}, got)
		require.Equal(t, []int64{5, 3, 4, 2, 1}, fsys) // input not changed

		// Unsorted database
		fsys, db := []int64{5, 2, 4, 1, 3}, []int64{3, 1, 2}
		got, err = ResolveUp(fsys, db, math.MaxInt64, false)
		require.NoError(t, err)
		require.Equal(t, []int64{4, 5}, got)
		require.Equal(t, []int64{5, 2, 4, 1, 3}, fsys) // input not changed
		require.Equal(t, []int64{3, 1, 2}, db)         // input not changed

		// Numeric order, not lexicographic
		got, err = ResolveUp([]int64{10, 2, 1}, nil, math.MaxInt64, false)
		require.NoError(t, err)
		require.Equal(t, []int64{1, 2, 10}, got)

		// Target
		got, err = ResolveUp([]int64{5, 3, 4, 2, 1}, nil, 3, false)
		require.NoError(t, err)
		require.Equal(t, []int64{1, 2, 3}, got)

		// Missing, allowed
		fsys, db = []int64{6, 3, 5, 2, 4, 1}, []int64{4, 1}
		got, err = ResolveUp(fsys, db, math.MaxInt64, true)
		require.NoError(t, err)
		require.Equal(t, []int64{2, 3, 5, 6}, got)
		require.Equal(t, []int64{6, 3, 5, 2, 4, 1}, fsys) // input not changed
		require.Equal(t, []int64{4, 1}, db)               // input not changed

		// Error: missing, not allowed
		_, err = ResolveUp(fsys, db, math.MaxInt64, false)
		require.Error(t, err)
		require.Equal(t,
			"detected 2 missing (out-of-order) migrations lower than database version (4): versions 2,3",
			err.Error(),
		)
		require.Equal(t, []int64{6, 3, 5, 2, 4, 1}, fsys) // input not changed
		require.Equal(t, []int64{4, 1}, db)               // input not changed
	})

	t.Run("db_version_not_in_fsys", func(t *testing.T) {
		// Database max version is not on the filesystem
		_, err := ResolveUp([]int64{1, 2, 3}, []int64{1, 2, 5}, math.MaxInt64, false)
		require.Error(t, err)
		require.Equal(t,
			"detected 1 missing (out-of-order) migration lower than database version (5): version 3",
			err.Error(),
		)
		// Database versions that were removed from the filesystem
		got, err := ResolveUp([]int64{3, 4}, []int64{1, 2, 3}, math.MaxInt64, false)
		require.NoError(t, err)
		require.Equal(t, []int64{4}, got)
	})

	t.Run("error_target_above_db_max", func(t *testing.T) {
		_, err := ResolveUp([]int64{1, 2, 3, 4, 5}, []int64{1, 3}, 4, false)
		require.Error(t, err)
		require.Equal(t,
			"detected 1 missing (out-of-order) migration lower than database version (3), with target version (4): version 2",
			err.Error(),
		)
	})

	t.Run("error_numeric_order", func(t *testing.T) {
		_, err := ResolveUp([]int64{11, 10, 2, 1}, []int64{1, 11}, math.MaxInt64, false)
		require.Error(t, err)
		require.Equal(t,
			"detected 2 missing (out-of-order) migrations lower than database version (11): versions 2,10",
			err.Error(),
		)
	})

	t.Run("version_zero_empty_db", func(t *testing.T) {
		// Goose rejects versions below 1 before it calls ResolveUp. This documents the current
		// behavior: an empty database has a max version of 0, so version 0 is neither missing nor
		// pending.
		got, err := ResolveUp([]int64{0, 1}, nil, math.MaxInt64, false)
		require.NoError(t, err)
		require.Equal(t, []int64{1}, got)
	})
}
