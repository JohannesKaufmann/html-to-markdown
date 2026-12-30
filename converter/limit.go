package converter

import (
	"errors"

	"golang.org/x/net/html"
)

// ErrTooLarge is returned if the document or the output is too large (see WithMaxBytes).
var ErrTooLarge = errors.New("the document or the output is too large")

// Even one of the largest pages (the html spec with 16 MB of html) stays below this limit.
const defaultMaxBytes = 50_000_000 // 50 MB

// documentSize returns the length of all the texts, tag names and attributes.
func documentSize(node *html.Node) int64 {
	size := int64(len(node.Data))
	for _, attr := range node.Attr {
		size += int64(len(attr.Key) + len(attr.Val))
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		size += documentSize(child)
	}
	return size
}

// - - - - - - - - - - - - - - - - - - - - //

// outputLimiter counts everything that is written while rendering one document.
//
// Nested content is counted multiple times, since it is also written multiple times (e.g.
// into the buffer of the list item and then into the buffer of the list).
type outputLimiter struct {
	written  int64
	maxBytes int64
}

func (l *outputLimiter) isExceeded() bool {
	return l.written > l.maxBytes
}

// limitedWriter does not write anything anymore once the limit is exceeded.
type limitedWriter struct {
	w       Writer
	limiter *outputLimiter
}

func newLimitedWriter(w Writer, limiter *outputLimiter) Writer {
	if _, ok := w.(*limitedWriter); ok {
		// Otherwise everything would be counted twice
		return w
	}
	return &limitedWriter{w: w, limiter: limiter}
}

func (l *limitedWriter) add(size int) error {
	l.limiter.written += int64(size)
	if l.limiter.isExceeded() {
		return ErrTooLarge
	}
	return nil
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if err := l.add(len(p)); err != nil {
		return 0, err
	}
	return l.w.Write(p)
}

func (l *limitedWriter) WriteString(s string) (int, error) {
	if err := l.add(len(s)); err != nil {
		return 0, err
	}
	return l.w.WriteString(s)
}

func (l *limitedWriter) WriteByte(c byte) error {
	if err := l.add(1); err != nil {
		return err
	}
	return l.w.WriteByte(c)
}

func (l *limitedWriter) WriteRune(r rune) (int, error) {
	if err := l.add(len(string(r))); err != nil {
		return 0, err
	}
	return l.w.WriteRune(r)
}
