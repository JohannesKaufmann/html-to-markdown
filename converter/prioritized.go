package converter

import "slices"

const (
	// PriorityEarly means that the handler will be run **early** in the process.
	// To run it even earlier you need to subtract from this number.
	PriorityEarly = 100

	// PriorityStandard is for handlers that don't need to be run in a particular order.
	PriorityStandard = 500

	// PriorityLate means that the handler will be run **late** in the process.
	// To run it even later you need to add to this number.
	PriorityLate = 1000
)

type prioritizedValue[V any] struct {
	Value    V
	Priority int
}

// prioritizedSlice is always sorted by the priority.
type prioritizedSlice[V any] []prioritizedValue[V]

// add returns a new slice that also contains the value. With the same
// priority, the value that was added first also comes first.
//
// The existing slice is not changed, since it could currently
// be used by a conversion in another goroutine.
func (s prioritizedSlice[V]) add(value V, priority int) prioritizedSlice[V] {
	index := len(s)
	for index > 0 && s[index-1].Priority > priority {
		index--
	}

	return slices.Insert(slices.Clone(s), index, prioritizedValue[V]{value, priority})
}
