package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/0xjrr/bigtui/internal/bigquery"
	tea "github.com/charmbracelet/bubbletea"
)

// Deliberately allowlist fields. Never serialize a queryTab, client, job,
// catalog, result, clipboard, history, file path or undo stack.
type draft struct {
	Title, SQL      string
	Cursor          int
	Pinned, Renamed bool
}

type sessionLayout struct {
	Left, Right, LeftWidth, RightWidth int
	Focus, Previous                    focus
	Zoom                               bool
}

type sessionFile struct {
	Version, Active int
	Layout          sessionLayout
	Tabs            []draft
}

type recovery struct {
	path    string
	info    os.FileInfo
	last    sessionFile
	pending bool
}

type saveDrafts struct{}

func (m model) snapshot() sessionFile {
	s := sessionFile{Version: 1, Active: m.activeTab, Layout: sessionLayout{
		Left: m.leftMode, Right: m.rightMode, LeftWidth: m.leftWidth, RightWidth: m.rightWidth,
		Focus: m.focus, Previous: m.previous, Zoom: m.maximized,
	}}
	for _, t := range m.tabs {
		s.Tabs = append(s.Tabs, draft{t.title, t.editor.value, t.editor.pos, t.pinned, t.renamed})
	}
	return s
}

func (s sessionFile) validate() error {
	if s.Version != 1 || s.Active < 0 || s.Active >= len(s.Tabs) {
		return fmt.Errorf("unsupported or invalid session")
	}
	l := s.Layout
	if l.Left < -1 || l.Left > 1 || l.Right < -1 || l.Right > 1 || l.Focus < 0 || l.Focus >= focusCount || l.Previous < 0 || l.Previous >= focusCount ||
		l.LeftWidth != 0 && (l.LeftWidth < 18 || l.LeftWidth > 50) || l.RightWidth != 0 && (l.RightWidth < 22 || l.RightWidth > 50) {
		return fmt.Errorf("invalid session layout")
	}
	for _, t := range s.Tabs {
		if t.Cursor < 0 || t.Cursor > utf8.RuneCountInString(t.SQL) {
			return fmt.Errorf("invalid draft cursor")
		}
	}
	return nil
}

func (m *model) restoreSession() error {
	if m.dataDir == "" {
		return fmt.Errorf("no user configuration directory")
	}
	name := "session.json"
	switch m.client.(type) {
	case bigquery.DemoClient, bigquery.OfflineClient:
		name = "session-mock.json"
	}
	path := filepath.Join(m.dataDir, name)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		m.recovery = &recovery{path: path}
		return nil
	}
	if err != nil {
		return err
	}
	var s sessionFile
	if err := readJSON(path, &s); err != nil {
		return err
	}
	if err := s.validate(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	m.recovery = &recovery{path: path, info: info, last: s}
	m.tabs = nil
	for id, d := range s.Tabs {
		t := newQueryTab(d.Title, d.SQL)
		t.id, t.pinned, t.renamed = id, d.Pinned, d.Renamed
		t.editor.pos = d.Cursor
		t.deferEstimate, t.analysisSQL = true, d.SQL
		m.tabs = append(m.tabs, t)
	}
	m.activeTab, m.lastTabID = s.Active, len(s.Tabs)-1
	l := s.Layout
	m.leftMode, m.rightMode, m.leftWidth, m.rightWidth = l.Left, l.Right, l.LeftWidth, l.RightWidth
	m.maximized, m.previous, m.focus = l.Zoom, l.Previous, l.Focus
	for i := range m.tabs {
		m.resizeTab(i)
	}
	m.applyFocus()
	m.status = fmt.Sprintf("Restored %d tabs · no query submitted", len(s.Tabs))
	if len(s.Tabs) == 1 {
		m.status = "Restored 1 tab · no query submitted"
	}
	return nil
}

func (r *recovery) unchanged(s sessionFile) bool {
	return r.last.Active == s.Active && r.last.Layout == s.Layout && slices.Equal(r.last.Tabs, s.Tabs)
}

// Coalesce typing and drag events into one checkpoint per second. Take the
// snapshot on the event loop so a stale asynchronous write cannot win on exit.
func (m *model) scheduleSave() tea.Cmd {
	r := m.recovery
	if r == nil || r.pending || r.unchanged(m.snapshot()) {
		return nil
	}
	r.pending = true
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return saveDrafts{} })
}

func (m *model) saveSession() error {
	r := m.recovery
	if r == nil {
		return nil
	}
	r.pending = false
	s := m.snapshot()
	if r.unchanged(s) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0700); err != nil {
		return err
	}
	if r.info != nil {
		info, err := os.Lstat(r.path)
		if err != nil {
			return err
		}
		if !os.SameFile(info, r.info) || info.ModTime() != r.info.ModTime() || info.Size() != r.info.Size() {
			return fmt.Errorf("session changed elsewhere")
		}
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := saveBytes(r.path, b, r.info != nil); err != nil {
		return err
	}
	info, err := os.Lstat(r.path)
	if err != nil {
		return err
	}
	r.info, r.last = info, s
	return nil
}

func (m *model) checkpointSession() bool {
	if err := m.saveSession(); err != nil {
		m.recovery = nil
		m.sessionError = "Draft save failed · " + err.Error() + " · save manually"
		return false
	}
	return true
}
