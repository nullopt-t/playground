package history

import "testing"

// counter is a minimal Command that records how often it ran.
type counter struct {
	executions int
	undos      int
}

func (c *counter) Execute() { c.executions++ }
func (c *counter) Undo()    { c.undos++ }

func TestHistoryBasics(t *testing.T) {
	_ = NewHistory()
	t.Logf("History created")
}

func TestHistoryPushUndoRedo(t *testing.T) {
	h := NewHistory()
	a, b := &counter{}, &counter{}

	h.Record(a)
	h.Record(b)
	if h.UndoCount() != 2 || h.RedoCount() != 0 {
		t.Fatalf("after push: undo=%d redo=%d", h.UndoCount(), h.RedoCount())
	}

	h.Undo() // b is most recent
	if b.undos != 1 || a.undos != 0 {
		t.Fatalf("undo took the wrong command: a=%d b=%d", a.undos, b.undos)
	}
	if h.UndoCount() != 1 || h.RedoCount() != 1 {
		t.Fatalf("after undo: undo=%d redo=%d", h.UndoCount(), h.RedoCount())
	}

	h.Redo()
	if b.executions != 1 {
		t.Fatalf("redo did not execute b: %d", b.executions)
	}
	if h.UndoCount() != 2 || h.RedoCount() != 0 {
		t.Fatalf("after redo: undo=%d redo=%d", h.UndoCount(), h.RedoCount())
	}

	h.Undo()
	h.Record(a) // new action must drop the redo stack
	if h.RedoCount() != 0 {
		t.Fatalf("push after undo should clear redo, got %d", h.RedoCount())
	}
}
