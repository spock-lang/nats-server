package thw

import (
	"testing"
	"time"
)

// TestHashWheelDecodeReplacesCount verifies that calling Decode on a non-empty
// HashWheel replaces the entry count rather than accumulating on top of the
// prior count, and that a subsequent Encode/Decode round-trip succeeds.
func TestHashWheelDecodeReplacesCount(t *testing.T) {
	now := time.Now().UnixNano()

	src := NewHashWheel()
	require_NoError(t, src.Add(1, now+int64(time.Second)))
	require_NoError(t, src.Add(2, now+2*int64(time.Second)))
	snap := src.Encode(2)

	dst := NewHashWheel()
	require_NoError(t, dst.Add(10, now+10*int64(time.Second)))
	require_NoError(t, dst.Add(11, now+11*int64(time.Second)))
	require_NoError(t, dst.Add(12, now+12*int64(time.Second)))
	require_Equal(t, dst.Count(), 3)

	// Decode is documented to replace the contents of dst.
	stamp, err := dst.Decode(snap)
	require_NoError(t, err)
	require_Equal(t, stamp, 2)
	require_Equal(t, dst.Count(), 2)

	// Re-encoding dst must produce a valid snapshot whose header count matches
	// the number of serialized entries.
	reencoded := dst.Encode(2)
	check := NewHashWheel()
	stamp2, err := check.Decode(reencoded)
	require_NoError(t, err)
	require_Equal(t, stamp2, 2)
	require_Equal(t, check.Count(), 2)
}
