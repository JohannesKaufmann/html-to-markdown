package textutils

import "testing"

func TestIsDataURI(t *testing.T) {
	runs := []struct {
		input    string
		expected bool
	}{
		{"data:image/gif;base64,R0lGOD=", true},
		{" DATA:image/gif;base64,R0lGOD=", true},

		{"\n\tdata:image/gif;base64,R0lGOD= ", true},
		{"data:", true},
		{"DaTa:,abc", true},

		{"", false},
		{" ", false},
		{"data", false},
		{"date:image.gif", false},
		{"dätä:image.gif", false},
		{"/data:image.gif", false},
		{"/data/image.gif", false},
		{"https://example.com/image.gif", false},
	}
	for _, run := range runs {
		t.Run(run.input, func(t *testing.T) {
			if output := IsDataURI(run.input); output != run.expected {
				t.Errorf("expected %v but got %v", run.expected, output)
			}
		})
	}
}
