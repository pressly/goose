package gooseutil

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionCheck(t *testing.T) {
	t.Parallel()

	versions := NewVersionCheck(0)
	require.NoError(t, versions.Err())
	versions.Add(5, "5_a.sql")
	versions.Add(1, "1_a.sql")
	require.NoError(t, versions.Err())

	versions.Add(5, "5_b.go")
	versions.Add(1, "1_b.sql")
	versions.Add(2, "2_a.sql")
	versions.Add(5, "5_c.go")
	require.EqualError(t, versions.Err(), ""+
		"found duplicate migration version 1: 1_a.sql, 1_b.sql\n"+
		"found duplicate migration version 5: 5_a.sql, 5_b.go, 5_c.go",
	)
}
