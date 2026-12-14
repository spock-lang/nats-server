package gsl

import "testing"

// TestGenericSublistNumInterestOverlappingSubs verifies that NumInterest counts
// every matching subscription across overlapping wildcard and literal filters,
// matching the number of callbacks invoked by Match.
func TestGenericSublistNumInterestOverlappingSubs(t *testing.T) {
	s := NewSublist[int]()
	id := 1
	for _, filter := range []string{">", "foo.>", "*.>", "foo.*", "*.bar", "foo.bar", "foo.bar.baz", "*.*.baz", "*"} {
		require_NoError(t, s.Insert(filter, id))
		id++
	}

	for _, subj := range []string{"foo", "bar", "foo.bar", "foo.baz", "bar.bar", "foo.bar.baz", "foo.bar.baz.qux"} {
		want := 0
		s.Match(subj, func(_ int) {
			want++
		})
		got := s.NumInterest(subj)
		if got != want {
			t.Fatalf("NumInterest(%q) = %d, want %d (matching Match callback count)", subj, got, want)
		}
	}
}
