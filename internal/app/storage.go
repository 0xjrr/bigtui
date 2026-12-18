package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Write beside the destination so readers never see a partial export. Linking
// the temporary file fails atomically if another writer created the target.
func writeFile(path string, overwrite bool, write func(io.Writer) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".bigtui-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if overwrite {
		return os.Rename(f.Name(), path)
	}
	return os.Link(f.Name(), path)
}

func saveBytes(path string, b []byte, overwrite bool) error {
	return writeFile(path, overwrite, func(w io.Writer) error { _, err := w.Write(b); return err })
}

func (m *model) destination(path string, save func(*model, bool) tea.Cmd) tea.Cmd {
	if strings.TrimSpace(path) == "" {
		m.status = "Enter a filename"
		return nil
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return save(m, false)
	}
	if err != nil {
		m.status = err.Error()
		return nil
	}
	if !info.Mode().IsRegular() {
		m.status = "Choose a regular file"
		return nil
	}
	m.ask("File exists · type OVERWRITE to replace "+path, "", func(m *model, v string) tea.Cmd {
		if v == "OVERWRITE" {
			return save(m, true)
		}
		m.status = "File unchanged"
		return nil
	})
	return nil
}

func (m *model) openSQL(path, sql string, newTab bool) {
	if newTab {
		m.addTab()
	}
	e := m.edit()
	e.SetValue(sql)
	// A file can contain private text. Wait for an edit before estimating it.
	t := m.activeQueryTab()
	t.deferEstimate = true
	t.analysisSQL = sql
	t.path = path
	t.title = filepath.Base(path)
	t.renamed = true
	m.status = "Opened " + path + " · no query submitted"
}

func (m *model) openFile() {
	m.ask("Open SQL file in new tab", "", func(m *model, path string) tea.Cmd {
		b, err := os.ReadFile(path)
		if err != nil {
			m.status = "Open failed · " + err.Error()
			return nil
		}
		m.openSQL(path, string(b), true)
		return nil
	})
}

func (m *model) saveFile() {
	m.ask("Save SQL file", m.activeQueryTab().path, func(m *model, path string) tea.Cmd {
		return m.destination(path, func(m *model, overwrite bool) tea.Cmd {
			t := m.activeQueryTab()
			if err := saveBytes(path, []byte(t.editor.value), overwrite); err != nil {
				m.status = "Save failed · " + err.Error()
				return nil
			}
			t.path, t.title, t.renamed = path, filepath.Base(path), true
			m.status = "Saved " + path
			return nil
		})
	})
}

func (m *model) saveQuery() {
	if m.dataDir == "" {
		m.status = "No library directory"
		return
	}
	m.ask("Save query · folder/name", "", func(m *model, name string) tea.Cmd {
		if !filepath.IsLocal(name) || filepath.Clean(name) == "." {
			m.status = "Choose a relative query name"
			return nil
		}
		path := filepath.Join(m.dataDir, "queries", name)
		if !strings.HasSuffix(path, ".sql") {
			path += ".sql"
		}
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			m.status = err.Error()
			return nil
		}
		return m.destination(path, func(m *model, overwrite bool) tea.Cmd {
			if err := saveBytes(path, []byte(m.activeQueryTab().editor.value), overwrite); err != nil {
				m.status = err.Error()
			} else {
				m.status = "Saved query · " + name
			}
			return nil
		})
	})
}

func (m *model) library() {
	if m.dataDir == "" {
		m.status = "No library directory"
		return
	}
	root := filepath.Join(m.dataDir, "queries")
	var entries []action
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() && strings.HasSuffix(path, ".sql") {
			name, _ := filepath.Rel(root, path)
			entries = append(entries, action{name, "", func(m *model) tea.Cmd {
				b, err := os.ReadFile(path)
				if err != nil {
					m.status = err.Error()
				} else {
					m.openSQL(path, string(b), true)
				}
				return nil
			}})
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		m.status = err.Error()
		return
	}
	m.pick("SAVED QUERIES", entries)
}

type historyItem struct {
	Title, SQL, Project, Status string
	Started                     time.Time
	Duration                    time.Duration
	Rows                        uint64
}

type closedQuery struct {
	title, sql, path string
	renamed          bool
}

type workspaceData struct {
	dataDir, historyPath, initialProject, find string
	closed                                     []closedQuery
	past                                       []historyItem
	favorites, recents                         []string
}

func (m *model) pinTab() {
	t := m.activeQueryTab()
	t.pinned = !t.pinned
	if t.pinned {
		m.status = "Tab pinned"
	} else {
		m.status = "Tab unpinned"
	}
}

func (m *model) reopenTab() {
	if len(m.closed) == 0 {
		m.status = "No closed tabs"
		return
	}
	i := len(m.closed) - 1
	q := m.closed[i]
	m.closed = m.closed[:i]
	m.addTab()
	m.edit().SetValue(q.sql)
	t := m.activeQueryTab()
	t.deferEstimate = true
	t.title, t.path, t.renamed, t.analysisSQL = q.title, q.path, q.renamed, q.sql
	m.status = "Reopened " + q.title
}

func (m *model) remember(t *queryTab, r runRecord) {
	m.past = append(m.past, historyItem{t.title, r.sql, r.project, r.status, r.started, r.duration, r.rows})
	if len(m.past) > 1000 {
		m.past = m.past[len(m.past)-1000:]
	}
	if m.historyPath != "" {
		if err := m.persistHistory(); err != nil {
			m.storageError = "History save failed · " + err.Error()
		}
	}
}

func (m *model) persistHistory() error {
	b, err := json.Marshal(m.past)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(m.historyPath), 0700); err != nil {
		return err
	}
	return saveBytes(m.historyPath, b, true)
}

func (m *model) historyPicker() {
	items := append([]historyItem(nil), m.past...)
	sort.SliceStable(items, func(i, j int) bool { return items[i].Started.After(items[j].Started) })
	var entries []action
	for _, item := range items {
		h := item
		label := fmt.Sprintf("%s · %s · %d rows · %s · %s · %s", h.Status, h.Duration.Round(time.Millisecond), h.Rows, h.Project, h.Title, h.SQL)
		entries = append(entries, action{label, "", func(m *model) tea.Cmd {
			m.addTab()
			m.edit().SetValue(h.SQL)
			m.activeQueryTab().deferEstimate = true
			m.activeQueryTab().analysisSQL = h.SQL
			m.status = "History · " + label
			return nil
		}})
	}
	m.pick("RUN HISTORY · ALL TABS", entries)
}

func (m *model) clearHistory() {
	m.ask("Clear run history · type CLEAR", "", func(m *model, value string) tea.Cmd {
		if value != "CLEAR" {
			return nil
		}
		for i := range m.tabs {
			if m.tabs[i].running() || m.tabs[i].paging {
				m.status = "Wait for active jobs and page reads"
				return nil
			}
		}
		if m.historyPath != "" {
			if err := os.Remove(m.historyPath); err != nil && !os.IsNotExist(err) {
				m.status = err.Error()
				return nil
			}
		}
		m.past = nil
		for i := range m.tabs {
			t := &m.tabs[i]
			t.history = nil
			t.historyCursor = 0
		}
		m.storageError = ""
		m.status = "Run history cleared"
		return nil
	})
}

func (m *model) configure(opts Options) {
	m.pageSize = clamp(opts.PageSize, 1, 10000)
	m.maxBytes = opts.MaxBytesBilled
	m.initialProject = opts.Project
	if opts.Editor.Indent > 0 {
		m.settings = opts.Editor
	}
	m.vim, m.bindings = opts.Vim, opts.Keys
	m.leftMode, m.rightMode = modes[opts.Panels.Explorer], modes[opts.Panels.History]
	m.leftWidth, m.rightWidth = opts.Panels.ExplorerWidth, opts.Panels.HistoryWidth
	if !m.catalogPending() {
		m.status = "Ready. " + m.label("ctrl+r") + " runs the query."
	}
	m.resizeTab(0)
	if dir, err := os.UserConfigDir(); err == nil {
		m.dataDir = filepath.Join(dir, "bigtui")
	}
	if opts.Restore {
		if err := m.restoreSession(); err != nil {
			m.sessionError = "Recovery disabled · " + err.Error()
		}
	}
	if opts.SQLFile != "" {
		m.openSQL(opts.SQLFile, opts.SQL, m.recovery != nil && m.recovery.info != nil)
	}
	m.chooseProject()
	if opts.History && m.dataDir != "" {
		path := filepath.Join(m.dataDir, "history.json")
		err := readJSON(path, &m.past)
		if err != nil {
			m.past = nil
			m.storageError = "History disabled · " + err.Error()
		} else {
			m.historyPath = path
		}
	}
	if m.dataDir != "" {
		if err := readJSON(filepath.Join(m.dataDir, "favorites.json"), &m.favorites); err != nil {
			m.storageError = err.Error()
		}
	}
}

func readJSON(path string, v any) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("expected a private file at %s", path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (m *model) chooseProject() {
	if m.initialProject == "" || len(m.projects) == 0 {
		return
	}
	for i, p := range m.projects {
		if p.ID == m.initialProject {
			m.active = i
			m.billingProject = i
			m.updateProjectScroll()
			return
		}
	}
	m.status = "Requested project unavailable · " + m.initialProject
	m.billingProject = -1
}
