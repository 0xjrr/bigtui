package app

import (
	"sort"
	"strings"

	"github.com/0xjrr/bigtui/internal/sqlparse"
	tea "github.com/charmbracelet/bubbletea"
)

type snapshot struct {
	text string
	pos  int
}

type edits struct {
	undo, redo []snapshot
	cursors    []int
}

func (e *editor) checkpoint() {
	e.undo = append(e.undo, snapshot{e.value, e.pos})
	if len(e.undo) > 100 {
		e.undo = append([]snapshot(nil), e.undo[len(e.undo)-100:]...)
	}
	e.redo = nil
}

func (e *editor) restore(redo bool) {
	src, dst := &e.undo, &e.redo
	if redo {
		src, dst = dst, src
	}
	if len(*src) == 0 {
		return
	}
	last := (*src)[len(*src)-1]
	*src = (*src)[:len(*src)-1]
	*dst = append(*dst, snapshot{e.value, e.pos})
	e.value, e.pos, e.selecting, e.cursors = last.text, last.pos, false, nil
}

func (m *model) edit() *editor {
	if m.maximized {
		m.maximize()
	}
	m.focus = focusEditor
	m.applyFocus()
	return &m.activeQueryTab().editor
}

func (m *model) formatSQL() {
	e := m.edit()
	formatted := sqlparse.FormatWith(e.value, m.settings.KeywordCase, m.settings.Indent)
	if formatted != e.value {
		e.replace(0, len([]rune(e.value)), formatted)
	}
	m.status = "Formatted SQL"
}

func (e *editor) comment() {
	r := []rune(e.value)
	a, b := e.selection()
	if b > a && r[b-1] == '\n' {
		b--
	}
	for a > 0 && r[a-1] != '\n' {
		a--
	}
	for b < len(r) && r[b] != '\n' {
		b++
	}
	lines := strings.Split(string(r[a:b]), "\n")
	uncomment := true
	for _, line := range lines {
		if !strings.HasPrefix(strings.TrimLeft(line, " \t"), "--") {
			uncomment = false
		}
	}
	for i, line := range lines {
		if uncomment {
			body := strings.TrimLeft(line, " \t")
			lines[i] = line[:len(line)-len(body)] + strings.TrimPrefix(body[2:], " ")
		} else {
			lines[i] = "-- " + line
		}
	}
	e.replace(a, b, strings.Join(lines, "\n"))
	if len(lines) > 1 {
		e.anchor = a
		e.selecting = true
	}
}

const findPrompt = "Find in SQL · Ctrl+R to replace all"

func (m *model) findText() {
	m.ask(findPrompt, m.find, func(m *model, s string) tea.Cmd { m.find = s; m.findNext(); return nil })
}

func (m *model) findNext() {
	if m.find == "" {
		m.findText()
		return
	}
	e := m.edit()
	r := []rune(e.value)
	offset := len(string(r[:e.pos]))
	at := strings.Index(e.value[offset:], m.find)
	if at < 0 {
		at = strings.Index(e.value, m.find)
	} else {
		at += offset
	}
	if at < 0 {
		m.status = "No match"
		return
	}
	e.anchor = len([]rune(e.value[:at]))
	e.pos = e.anchor + len([]rune(m.find))
	e.selecting = true
	e.cursors = nil
	m.status = "Match selected · " + m.label("f3") + " next"
}

func (m *model) replaceText() {
	m.ask("Replace all · find", m.find, (*model).replacement)
}

func (m *model) replacement(old string) tea.Cmd {
	if old == "" {
		return nil
	}
	m.find = old
	m.ask("Replace all · replacement", "", func(m *model, s string) tea.Cmd {
		e := m.edit()
		if !strings.Contains(e.value, old) {
			m.status = "No match"
			return nil
		}
		e.replace(0, len([]rune(e.value)), strings.ReplaceAll(e.value, old, s))
		m.status = "Replaced all matches · " + m.label("ctrl+z") + " undo"
		return nil
	})
	return nil
}

func (m *model) addCursor() {
	e := m.edit()
	last := e.pos
	if len(e.cursors) > 0 {
		last = e.cursors[len(e.cursors)-1]
	}
	copy := *e
	copy.pos = last
	next := copy.vertical(1)
	if next <= last {
		m.status = "No line below"
		return
	}
	e.selecting = false
	e.cursors = append(e.cursors, next)
	m.status = "Multiple cursors · Esc to finish"
}

// Apply one edit to all insertion points as a single undo step.
func (e *editor) multi(key tea.KeyMsg) bool {
	var text string
	switch key.String() {
	case "enter":
		text = "\n"
	case "backspace", "ctrl+h", "delete", "ctrl+d":
	default:
		if key.Type != tea.KeyRunes && key.String() != " " {
			e.cursors = nil
			return false
		}
		text = string(key.Runes)
		if key.String() == " " {
			text = " "
		}
	}
	e.checkpoint()
	runes := []rune(e.value)
	positions := append([]int{e.pos}, e.cursors...)
	sort.Ints(positions)
	out := []rune{}
	next := []int{}
	last := 0
	for _, p := range positions {
		a, b := p, p
		switch key.String() {
		case "backspace", "ctrl+h":
			a = max(last, p-1)
		case "delete", "ctrl+d":
			b = min(len(runes), p+1)
		}
		out = append(out, runes[last:a]...)
		out = append(out, []rune(text)...)
		if len(next) == 0 || next[len(next)-1] != len(out) {
			next = append(next, len(out))
		}
		last = b
	}
	e.value = string(append(out, runes[last:]...))
	e.pos, e.cursors = next[0], next[1:]
	return true
}
