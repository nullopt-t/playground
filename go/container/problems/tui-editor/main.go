// Mini TUI editor demonstrating the undo/redo History from package problems.
// Type to append, Backspace deletes, Ctrl+Z undoes, Ctrl+Y redoes, Ctrl+C quits.
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"tui-editor/history"
)

// insertCmd appends one rune at pos when executed; Undo removes it again.
type insertCmd struct {
	buf *[]rune
	pos int
	r   rune
}

func (c insertCmd) Execute() { insertAt(c.buf, c.pos, c.r) }
func (c insertCmd) Undo()    { deleteAt(c.buf, c.pos) }

// deleteCmd removes the rune at pos when executed; Undo puts it back.
type deleteCmd struct {
	buf *[]rune
	pos int
	r   rune
}

func (c deleteCmd) Execute() { deleteAt(c.buf, c.pos) }
func (c deleteCmd) Undo()    { insertAt(c.buf, c.pos, c.r) }

func insertAt(buf *[]rune, pos int, r rune) {
	*buf = append(*buf, 0)
	copy((*buf)[pos+1:], (*buf)[pos:])
	(*buf)[pos] = r
}

func deleteAt(buf *[]rune, pos int) {
	*buf = append((*buf)[:pos], (*buf)[pos+1:]...)
}

func main() {
	restore := rawMode()
	defer restore()
	defer fmt.Print("\033[H\033[2J")

	buf := &[]rune{}
	hist := history.NewHistory()
	in := bufio.NewReader(os.Stdin)

	for {
		draw(*buf, hist)
		r, _, err := in.ReadRune()
		if err != nil {
			return
		}

		switch r {
		case 3, 27: // Ctrl+C / Esc
			return
		case 26: // Ctrl+Z
			hist.Undo()
		case 25: // Ctrl+Y
			hist.Redo()
		case 127, 8: // Backspace
			if len(*buf) > 0 {
				pos := len(*buf) - 1
				cmd := deleteCmd{buf, pos, (*buf)[pos]}
				cmd.Execute()
				hist.Record(cmd)
			}
		case '\r':
			cmd := insertCmd{buf, len(*buf), '\n'}
			cmd.Execute()
			hist.Record(cmd)
		default:
			if r >= 32 {
				cmd := insertCmd{buf, len(*buf), r}
				cmd.Execute()
				hist.Record(cmd)
			}
		}
	}
}

func draw(buf []rune, h *history.History) {
	var b strings.Builder
	b.WriteString("\033[H\033[2J")
	b.WriteString("Mini editor: type to append, Backspace to delete\r\n")
	b.WriteString(strings.Repeat("─", 60) + "\r\n")

	lines := strings.Split(string(buf), "\n")
	for _, line := range lines {
		b.WriteString(line + "\r\n")
	}

	b.WriteString(strings.Repeat("─", 60) + "\r\n")
	fmt.Fprintf(&b, "undo: %d    redo: %d\r\n", h.UndoCount(), h.RedoCount())
	b.WriteString("Ctrl+Z undo   Ctrl+Y redo   Ctrl+C quit")

	// Put the terminal cursor at the end of the text.
	row := 2 + len(lines)
	col := len([]rune(lines[len(lines)-1])) + 1
	fmt.Printf("%s\033[%d;%dH", b.String(), row, col)
}

// rawMode switches the terminal to raw input and returns a function that restores it.
func rawMode() func() {
	cmd := exec.Command("stty", "raw", "-echo")
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		return func() {}
	}
	return func() {
		c := exec.Command("stty", "sane")
		c.Stdin = os.Stdin
		c.Run()
	}
}
