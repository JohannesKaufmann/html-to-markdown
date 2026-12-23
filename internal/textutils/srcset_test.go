package textutils

import "testing"

func TestLargestSrcsetURL(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{"empty", "", ""},
		{"only whitespace and commas", " , ,\n", ""},

		{"one url", "/cat.jpg", "/cat.jpg"},
		{"one url with width", " /cat.jpg 800w ", "/cat.jpg"},

		{"widths ascending", "/s.jpg 320w, /m.jpg 800w, /l.jpg 1200w", "/l.jpg"},
		{"widths descending", "/l.jpg 1200w, /m.jpg 800w, /s.jpg 320w", "/l.jpg"},
		{"widths are compared as numbers", "/s.jpg 900w, /l.jpg 1200w", "/l.jpg"},
		{"width and height", "/s.jpg 320w 240h, /l.jpg 800w 600h", "/l.jpg"},

		{"densities", "/s.jpg 1x, /l.jpg 2x", "/l.jpg"},
		{"density with decimals", "/l.jpg 2x, /m.jpg 1.5x", "/l.jpg"},
		{"no descriptor is 1x", "/s.jpg 0.5x, /l.jpg", "/l.jpg"},
		{"no descriptor at the start", "/s.jpg, /l.jpg 2x", "/l.jpg"},

		{"first one wins if they are the same", "/a.jpg 2x, /b.jpg 2x", "/a.jpg"},

		{"no space after the comma", "/s.jpg 320w,/l.jpg 800w", "/l.jpg"},
		{"newlines and tabs", "\n\t/s.jpg 320w,\n\t/l.jpg\t800w\n", "/l.jpg"},
		{"space before the comma", "/s.jpg 320w , /l.jpg 800w ,", "/l.jpg"},
		{"comma at the end", "/s.jpg 1x, /l.jpg 2x,", "/l.jpg"},

		{"commas in the url", "/w_320,h_240/cat.jpg 320w, /w_800,h_600/cat.jpg 800w", "/w_800,h_600/cat.jpg"},
		{"data uri", "data:image/gif;base64,R0lGOD= 1w", "data:image/gif;base64,R0lGOD="},

		// Browsers also ignore these
		{"invalid descriptors", "/a.jpg 800, /b.jpg w, /c.jpg 800px, /d.jpg -2x, /e.jpg 2wx, /f.jpg NaNx", ""},
		{"invalid next to valid", "/a.jpg 800px, /b.jpg 320w", "/b.jpg"},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			output := LargestSrcsetURL(run.input)
			if output != run.expected {
				t.Errorf("expected %q but got %q", run.expected, output)
			}
		})
	}
}
