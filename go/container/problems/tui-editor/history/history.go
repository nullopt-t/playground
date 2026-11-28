package history

import (
	"container/list"
)

// stack built on top of container list
// list could be used directly but that for the sake of simplicity and readness of code
type Stack struct {
	list *list.List
}

func NewStack() *Stack {
	return &Stack{list: list.New()}
}

func (s *Stack) Push(e any) {
	s.list.PushFront(e)
}

func (s *Stack) Pop() any {
	front := s.list.Front()
	if front == nil {
		return nil
	}

	value := front.Value
	s.list.Remove(s.list.Front())
	return value
}

func (s *Stack) Len() int {
	return s.list.Len()
}

func (s *Stack) Clear() {
	s.list.Init()
}

// Command represents an action that can be executed and undone.
type Command interface {
	// Execute performs the action
	Execute()
	// Undo reverses the action
	Undo()
}

// History manages undo/redo operations for a sequence of commands.
type History struct {
	// commands is the main history stack where new commands are pushed to the front.
	// Undo operations pop from the front and move commands to the undone stack.
	commands *Stack
	// undone tracks commands that have been undone, enabling Redo support.
	// The most recently undone command is at the front for O(1) redo.
	undone *Stack
}

// NewHistory creates a new empty History ready for undo/redo operations.
func NewHistory() *History {
	return &History{
		commands: NewStack(),
		undone:   NewStack(),
	}
}

// Record adds a new command to the front of the history.
// This makes the most recent action easily accessible for undo.
// After pushing, the undone stack is cleared since new actions invalidate redos.
func (h *History) Record(cmd Command) {
	h.commands.Push(cmd)
	h.undone.Clear()
}

// Undo removes the most recent command from the front of the history,
// calls its Undo method to reverse the action, and moves it to the undone stack.
// This allows the action to be restored later via Redo.
func (h *History) Undo() {
	if h.commands.Len() == 0 {
		return
	}
	cmd := h.commands.Pop().(Command)
	cmd.Undo()
	h.undone.Push(cmd)
}

// UndoCount returns how many commands can be undone.
func (h *History) UndoCount() int { return h.commands.Len() }

// RedoCount returns how many commands can be redone.
func (h *History) RedoCount() int { return h.undone.Len() }

// Redo restores the most recently undone command by moving it back to the front
// of the command history and executing it again.
// This reverses the effect of a previous Undo operation.
func (h *History) Redo() {
	if h.undone.Len() == 0 {
		return
	}
	cmd := h.undone.Pop().(Command)
	h.commands.Push(cmd)
	cmd.Execute()
}
