package gooseutil

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckDuplicateVersions(t *testing.T) {
	t.Parallel()

	type item struct {
		version int64
		path    string
	}
	key := func(i item) (int64, string) { return i.version, i.path }

	require.NoError(t, CheckDuplicateVersions(nil, key))
	require.NoError(t, CheckDuplicateVersions([]item{{1, "1_a.sql"}, {2, "2_b.sql"}}, key))

	err := CheckDuplicateVersions([]item{
		{5, "5_a.sql"},
		{1, "1_a.sql"},
		{5, "5_b.go"},
		{1, "1_b.sql"},
		{2, "2_a.sql"},
	}, key)
	require.EqualError(t, err, ""+
		"found duplicate migration version 1: 1_a.sql, 1_b.sql\n"+
		"found duplicate migration version 5: 5_a.sql, 5_b.go",
	)
}
