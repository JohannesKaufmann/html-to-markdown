package converter

import (
	"reflect"
	"testing"
)

func TestPrioritizedSlice(t *testing.T) {
	var values prioritizedSlice[string]
	values = values.add("c", PriorityStandard)
	values = values.add("e", PriorityLate)
	values = values.add("a", PriorityEarly)
	values = values.add("d", PriorityStandard)
	values = values.add("b", PriorityEarly)

	expected := prioritizedSlice[string]{
		{Value: "a", Priority: PriorityEarly},
		{Value: "b", Priority: PriorityEarly},
		{Value: "c", Priority: PriorityStandard},
		{Value: "d", Priority: PriorityStandard},
		{Value: "e", Priority: PriorityLate},
	}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("expected %+v but got %+v", expected, values)
	}
}

func TestPrioritizedSlice_ExistingIsNotChanged(t *testing.T) {
	existing := make(prioritizedSlice[string], 0, 10)
	existing = append(existing, prioritizedValue[string]{"b", PriorityStandard})

	existing.add("a", PriorityEarly)
	existing.add("c", PriorityLate)

	expected := prioritizedSlice[string]{{Value: "b", Priority: PriorityStandard}}
	if !reflect.DeepEqual(existing, expected) {
		t.Errorf("expected %+v but got %+v", expected, existing)
	}
}
