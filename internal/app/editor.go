package app

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/0xjrr/bigtui/internal/sqlparse"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/rivo/uniseg"
)

type editor struct {
	edits
	anchor, top                 int
	selecting                   bool
	value                       string
	pos, width, height          int
	focused, hideNumbers, plain bool
}

func (e editor) Value() string { return e.value }
func (e *editor) SetValue(s string) {
	e.edits = edits{}
	e.value = s
	e.pos = len([]rune(s))
	e.selecting = false
	e.top = 0
}
func (e *editor) Focus()        { e.focused = true }
func (e *editor) Blur()         { e.focused = false }
func (e editor) Focused() bool  { return e.focused }
func (e *editor) CursorEnd()    { e.pos = len([]rune(e.value)) }
func cursorOffset(e editor) int { return e.pos }
func (e *editor) replace(a, b int, s string) {
	e.checkpoint()
	e.cursors = nil
	r := []rune(e.value)
	e.value = string(r[:a]) + s + string(r[b:])
	e.pos = a + len([]rune(s))
	e.selecting = false
}
func (e editor) selection() (int, int) {
	if !e.selecting {
		return e.pos, e.pos
	}
	return min(e.anchor, e.pos), max(e.anchor, e.pos)
}
func (e *editor) InsertString(s string) { a, b := e.selection(); e.replace(a, b, s) }
func (e editor) lineRange() (int, int) {
	r := []rune(e.value)
	a, b := e.pos, e.pos
	for a > 0 && r[a-1] != '\n' {
		a--
	}
	for b < len(r) && r[b] != '\n' {
		b++
	}
	return a, b
}

type screenLine struct{ start, end, number int }

func (e editor) gutter() int {
	if e.hideNumbers {
		return 1
	}
	return max(4, len(fmt.Sprint(1+strings.Count(e.value, "\n")))+2)
}
func displayRune(c rune) string {
	if c == '\t' {
		return "  "
	}
	if unicode.IsControl(c) {
		return " "
	}
	return string(c)
}
func runeWidth(c rune) int {
	if c >= 32 && c < 127 {
		return 1
	}
	return uniseg.StringWidth(displayRune(c))
}

// Drawing, vertical motion and the suggestions popup use the same visual rows.
func (e editor) lines() ([]screenLine, int, int) {
	capacity := max(4, e.width-e.gutter())
	var lines []screenLine
	r := []rune(e.value)
	line := screenLine{number: 1}
	row, col, x, number := 0, 0, 0, 1
	for i := 0; i <= len(r); i++ {
		w := 1
		if i < len(r) {
			w = runeWidth(r[i])
		}
		if x+w > capacity {
			line.end = i
			lines = append(lines, line)
			line = screenLine{start: i}
			x = 0
		}
		if i == e.pos {
			row = len(lines)
			col = x
		}
		if i == len(r) || r[i] == '\n' {
			line.end = i
			lines = append(lines, line)
			number++
			line = screenLine{start: i + 1, number: number}
			x = 0
		} else {
			x += w
		}
	}
	return lines, row, col
}
func (e editor) vertical(delta int) int {
	lines, row, col := e.lines()
	return e.positionOnLine(lines[clamp(row+delta, 0, len(lines)-1)], col)
}

// Map a screen column to a rune offset using the same widths as rendering.
func (e editor) positionOnLine(target screenLine, col int) int {
	r := []rune(e.value)
	i := target.start
	for i < target.end && col >= runeWidth(r[i]) {
		col -= runeWidth(r[i])
		i++
	}
	if i == target.end && i > target.start && i < len(r) && r[i] != '\n' {
		i--
	}
	return i
}

func (e editor) firstLine(row, count int) int {
	height := max(1, e.height)
	return clamp(e.top, max(0, row-height+1), min(row, max(0, count-height)))
}

func (e *editor) placeCursor(x, y int) {
	lines, row, _ := e.lines()
	e.top = e.firstLine(row, len(lines))
	if y < 0 || y >= e.height || e.top+y >= len(lines) {
		return
	}
	e.cursors = nil
	e.pos = e.positionOnLine(lines[e.top+y], max(0, x-e.gutter()))
	e.selecting = false
}

func (e editor) Update(msg tea.Msg) (editor, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok || !e.focused {
		return e, nil
	}
	if len(e.cursors) > 0 && e.multi(k) {
		return e, nil
	}
	r := []rune(e.value)
	a, b := e.lineRange()
	key := k.String()
	if strings.HasPrefix(key, "shift+") && k.Type != tea.KeyRunes {
		if !e.selecting {
			e.anchor = e.pos
			e.selecting = true
		}
		key = strings.TrimPrefix(key, "shift+")
	} else {
		switch key {
		case "backspace", "ctrl+h", "delete", "ctrl+d":
			if start, end := e.selection(); start < end {
				e.replace(start, end, "")
				return e, nil
			}
		case "left", "right", "up", "down", "home", "end", "pgup", "pgdown", "ctrl+home", "ctrl+end", "ctrl+a", "ctrl+e", "ctrl+b", "ctrl+f", "alt+b", "alt+f", "esc":
			e.selecting = false
		}
	}
	switch key {
	case "left", "ctrl+b":
		e.pos = max(0, e.pos-1)
	case "right", "ctrl+f":
		e.pos = min(len(r), e.pos+1)
	case "up":
		e.pos = e.vertical(-1)
	case "down":
		e.pos = e.vertical(1)
	case "pgup":
		e.pos = e.vertical(-max(1, e.height-1))
	case "pgdown":
		e.pos = e.vertical(max(1, e.height-1))
	case "ctrl+home":
		e.pos = 0
	case "ctrl+end":
		e.pos = len(r)
	case "home", "ctrl+a":
		e.pos = a
	case "end", "ctrl+e":
		e.pos = b
	case "alt+b":
		for e.pos > 0 && unicode.IsSpace(r[e.pos-1]) {
			e.pos--
		}
		for e.pos > 0 && !unicode.IsSpace(r[e.pos-1]) {
			e.pos--
		}
	case "alt+f":
		for e.pos < len(r) && unicode.IsSpace(r[e.pos]) {
			e.pos++
		}
		for e.pos < len(r) && !unicode.IsSpace(r[e.pos]) {
			e.pos++
		}
	case "ctrl+k":
		e.replace(e.pos, b, "")
	case "ctrl+u":
		e.replace(a, e.pos, "")
	case "backspace", "ctrl+h":
		e.replace(max(0, e.pos-1), e.pos, "")
	case "delete", "ctrl+d":
		e.replace(e.pos, min(len(r), e.pos+1), "")
	case "enter":
		e.InsertString("\n")
	case "ctrl+v":
		if s, err := clipboard.ReadAll(); err == nil {
			e.InsertString(s)
		}
	case " ":
		e.InsertString(" ")
	default:
		if k.Type == tea.KeyRunes && !k.Alt {
			e.InsertString(string(k.Runes))
		}
	}
	return e, nil
}

func (e editor) render() (string, int, int) {
	lines, row, col := e.lines()
	height := max(1, e.height)
	start := e.firstLine(row, len(lines))
	tokens := sqlparse.Tokens(e.value)
	selStart, selEnd := e.selection()
	r := []rune(e.value)
	extra := map[int]bool{}
	for _, p := range e.cursors {
		extra[p] = true
	}
	var output []string
	token := 0
	for n := start; n < min(len(lines), start+height); n++ {
		l := lines[n]
		active := n == row && e.focused
		prefix := strings.Repeat(" ", e.gutter())
		if !e.hideNumbers && l.number > 0 {
			prefix = fmt.Sprintf("%*d  ", e.gutter()-2, l.number)
		}
		var b strings.Builder
		if active {
			b.WriteString(theme.Selected(prefix))
		} else {
			b.WriteString(theme.Dim(prefix))
		}
		base := lipgloss.NewStyle().Foreground(theme.Ink)
		if active {
			base = base.Background(theme.Panel)
		}
		var part strings.Builder
		last := ""
		flush := func() {
			if part.Len() == 0 {
				return
			}
			style := base
			switch last {
			case "keyword":
				style = style.Foreground(theme.Keyword).Bold(true)
			case "literal", "identifier":
				style = style.Foreground(theme.Literal)
			case "comment":
				style = style.Foreground(theme.Muted).Italic(true)
			case "selected":
				style = style.Reverse(true).Underline(true)
			case "cursor":
				style = style.Foreground(theme.Panel).Background(theme.Accent).Reverse(false)
			}
			b.WriteString(style.Render(part.String()))
			part.Reset()
		}
		for i := l.start; i < l.end; i++ {
			for token < len(tokens) && tokens[token].End <= i {
				token++
			}
			kind := ""
			if !e.plain && token < len(tokens) && tokens[token].Start <= i {
				kind = tokens[token].Kind
			}
			if i >= selStart && i < selEnd {
				kind = "selected"
			} else if active && i == e.pos || extra[i] && e.focused {
				kind = "cursor"
			}
			if kind != last {
				flush()
				last = kind
			}
			part.WriteString(displayRune(r[i]))
		}
		flush()
		if active && e.pos == l.end || extra[l.end] && e.focused {
			if lipgloss.ColorProfile() == termenv.Ascii {
				b.WriteString("▏")
			} else {
				b.WriteString(lipgloss.NewStyle().Background(theme.Accent).Render(" "))
			}
		}
		if e.value == "" {
			b.WriteString(theme.Dim("Write SQL…"))
		}
		if active {
			b.WriteString(base.Render(strings.Repeat(" ", max(0, e.width-lipgloss.Width(b.String())))))
		}
		output = append(output, b.String())
	}
	return strings.Join(output, "\n"), row - start, col + e.gutter()
}
