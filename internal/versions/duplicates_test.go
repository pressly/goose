package versions

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDuplicateCheck(t *testing.T) {
	t.Parallel()

	check := NewDuplicateCheck(0)
	require.NoError(t, check.Err())
	check.Add(5, "5_a.sql")
	check.Add(1, "1_a.sql")
	require.NoError(t, check.Err())

	check.Add(5, "5_b.go")
	check.Add(1, "1_b.sql")
	check.Add(2, "2_a.sql")
	check.Add(5, "5_c.go")
	require.EqualError(t, check.Err(), ""+
		"found duplicate migration version 1: 1_a.sql, 1_b.sql\n"+
		"found duplicate migration version 5: 5_a.sql, 5_b.go, 5_c.go",
	)
}
