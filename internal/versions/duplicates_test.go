package versions

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDuplicateCheck(t *testing.T) {
	t.Parallel()

	t.Run("empty", func(t *testing.T) {
		check := NewDuplicateCheck(0)
		require.NoError(t, check.Err())
	})

	t.Run("unique", func(t *testing.T) {
		check := NewDuplicateCheck(2)
		check.Add(10, "10_a.sql")
		check.Add(2, "2_b.go")
		require.NoError(t, check.Err())
	})

	t.Run("single_duplicate", func(t *testing.T) {
		check := NewDuplicateCheck(2)
		check.Add(20260902120000, "20260902120000_users.sql")
		require.NoError(t, check.Err())
		check.Add(20260902120000, "20260902120000_orders.sql")
		require.EqualError(t, check.Err(),
			"found duplicate migration version 20260902120000: 20260902120000_users.sql, 20260902120000_orders.sql",
		)
	})

	t.Run("multiple_duplicates", func(t *testing.T) {
		check := NewDuplicateCheck(0)
		check.Add(10, "10_a.sql")
		check.Add(2, "2_a.sql")
		check.Add(10, "10_b.go")
		check.Add(2, "2_b.sql")
		check.Add(3, "3_a.sql")
		check.Add(10, "10_c.go")
		require.EqualError(t, check.Err(), ""+
			"found duplicate migration version 2: 2_a.sql, 2_b.sql\n"+
			"found duplicate migration version 10: 10_a.sql, 10_b.go, 10_c.go",
		)
	})
}
