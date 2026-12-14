package avl

import "testing"

// TestSeqSetInitialMinCorruption verifies that SetInitialMin neither breaks
// emptiness/MinMax invariants nor creates overlapping AVL nodes that silently
// drop elements after tree rotations.
func TestSeqSetInitialMinCorruption(t *testing.T) {
	t.Run("empty-after-set-initial-min", func(t *testing.T) {
		var ss, empty SequenceSet
		require_NoError(t, ss.SetInitialMin(1000))
		require_True(t, ss.Size() == 0)
		if !ss.IsEmpty() {
			t.Fatalf("IsEmpty() = false on 0-element set after SetInitialMin")
		}
		if !ss.Equal(&empty) {
			t.Fatalf("Equal(&empty) = false on 0-element set after SetInitialMin")
		}
	})

	t.Run("minmax-with-empty-initial-node", func(t *testing.T) {
		var ss SequenceSet
		require_NoError(t, ss.SetInitialMin(1000))
		ss.Insert(5000)
		min, max := ss.MinMax()
		if min != 5000 || max != 5000 {
			t.Fatalf("MinMax() = (%d, %d), want (5000, 5000)", min, max)
		}
	})

	t.Run("overlapping-nodes-lose-element-after-rotation", func(t *testing.T) {
		var ss SequenceSet
		require_NoError(t, ss.SetInitialMin(1000))
		// 3047 is inside [1000, 3048).
		ss.Insert(1000 + numEntries - 1)
		require_True(t, ss.Exists(1000+numEntries-1))

		// Insert sequences beyond the initial node to force a left rotation.
		ss.Insert(1000 + numEntries)
		ss.Insert(1000 + 2*numEntries)

		if !ss.Exists(1000 + numEntries - 1) {
			t.Fatalf("Exists(%d) = false after AVL rotation! Sequence was silently lost (Size=%d)", 1000+numEntries-1, ss.Size())
		}
		if !ss.Delete(1000 + numEntries - 1) {
			t.Fatalf("Delete(%d) = false after AVL rotation!", 1000+numEntries-1)
		}
	})

	t.Run("insert-below-initial-min-after-rotation", func(t *testing.T) {
		var ss SequenceSet
		require_NoError(t, ss.SetInitialMin(5000))
		ss.Insert(5500)
		ss.Insert(4500)
		ss.Insert(100)

		for _, seq := range []uint64{100, 4500, 5500} {
			if !ss.Exists(seq) {
				t.Fatalf("Exists(%d) = false after inserting below initialMin", seq)
			}
		}
		require_True(t, ss.Size() == 3)
	})
}
