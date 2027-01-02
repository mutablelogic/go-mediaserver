package profile

import (
	"slices"
	"strings"

	// Packages
	types "github.com/mutablelogic/go-server/pkg/types"
)

////////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// accepts returns whether a filter of a list is for a value, or isn't set
func accepts[T comparable](filter *T, value T) bool {
	return filter == nil || *filter == value
}

// page sorts the items by name, and returns those from the offset and up to the
// limit, which is clamped to the number of items after the offset. Items of the
// same name stay in the order they're in.
func page[T any](items []T, req *types.OffsetLimit, name func(T) string) []T {
	slices.SortStableFunc(items, func(a, b T) int {
		return strings.Compare(name(a), name(b))
	})
	total := uint64(len(items))
	req.Clamp(total)
	start, end := min(req.Offset, total), total
	if req.Limit != nil {
		end = start + types.Value(req.Limit)
	}
	return items[start:end]
}
