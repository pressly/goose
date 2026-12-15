// Package versions checks for duplicate migration versions and determines which migrations to apply.
package versions

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// ResolveUp returns the migration versions to apply, in ascending order.
// Set target to math.MaxInt64 to include all pending versions.
// If allowMissing is false, ResolveUp reports missing migrations below the current database version.
// The input slices can be in any order, and ResolveUp does not change them.
func ResolveUp(
	fsysVersions []int64,
	dbVersions []int64,
	target int64,
	allowMissing bool,
) ([]int64, error) {
	// dbAppliedVersions is a map of all applied migrations in the database. dbMaxVersion is the
	// highest applied version, or 0 for an empty database.
	dbAppliedVersions := make(map[int64]bool, len(dbVersions))
	var dbMaxVersion int64
	for _, v := range dbVersions {
		dbAppliedVersions[v] = true
		dbMaxVersion = max(dbMaxVersion, v)
	}

	// Split the migrations that are not applied into two groups:
	//
	//   - missing: a version less than the max version in the database. These are out-of-order
	//     migrations.
	//   - pending: a version greater than the max version in the database. These are new
	//     migrations.
	//
	// In most cases the target version is math.MaxInt64, but it can be used to specify a target
	// version. In which case we respect the target version and only surface migrations up to and
	// including that target.
	var missing, pending []int64
	for _, v := range fsysVersions {
		if dbAppliedVersions[v] || v > target {
			continue
		}
		// A version equal to dbMaxVersion is in neither group. It is applied, or it is 0 and the
		// database is empty.
		switch {
		case v < dbMaxVersion:
			missing = append(missing, v)
		case v > dbMaxVersion:
			pending = append(pending, v)
		}
	}
	slices.Sort(missing)

	// feat(mf): It is very possible someone may want to apply ONLY new migrations and skip missing
	// migrations entirely. At the moment this is not supported, but leaving this comment because
	// that's where that logic would be handled.
	//
	// For example, if database has 1,4 already applied and 2,3,5 are new, we would apply only 5 and
	// skip 2,3. Not sure if this is a common use case, but it's possible someone may want to do
	// this.
	if len(missing) > 0 && !allowMissing {
		return nil, newMissingError(missing, dbMaxVersion, target)
	}

	// Apply missing migrations first, then new migrations, in ascending order.
	out := append(missing, pending...)
	slices.Sort(out)
	return out, nil
}

// newMissingError returns an error that lists the missing versions. missing must be sorted and not
// empty.
func newMissingError(missing []int64, dbMaxVersion, target int64) error {
	noun, label := "migration", "version"
	if len(missing) > 1 {
		noun, label = "migrations", "versions"
	}

	strs := make([]string, len(missing))
	for i, v := range missing {
		strs[i] = strconv.FormatInt(v, 10)
	}

	desired := fmt.Sprintf("database version (%d)", dbMaxVersion)
	if target != math.MaxInt64 {
		desired += fmt.Sprintf(", with target version (%d)", target)
	}

	return fmt.Errorf("detected %d missing (out-of-order) %s lower than %s: %s %s",
		len(missing), noun, desired, label, strings.Join(strs, ","),
	)
}
