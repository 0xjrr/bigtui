package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xjrr/bigtui/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func profile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
	root, err := os.UserConfigDir()
	if err != nil || !strings.HasPrefix(root, dir) {
		t.Fatal(root, err)
	}
	return filepath.Join(root, "bigtui")
}

func putConfig(t *testing.T, dir, text string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestConfigDefaultsAndExample(t *testing.T) {
	dir := profile(t)
	for _, example := range []bool{false, true} {
		if example {
			b, err := os.ReadFile("../../docs/v1.4/config.toml")
			if err != nil {
				t.Fatal(err)
			}
			putConfig(t, dir, string(b))
		}
		opts, err := LoadOptions()
		if err != nil || opts.History || opts.Restore || opts.Editor != DefaultOptions().Editor || opts.Theme != "dark" || opts.PageSize != 100 {
			t.Fatal(opts, err)
		}
	}
}

func TestConfigValidation(t *testing.T) {
	dir := profile(t)
	for text, want := range map[string]string{
		"theme = [": "toml", "unknown = 1": "unknown", "page_size = 10001": "page_size", "max_bytes_billed = -1": "max_bytes_billed",
		"theme = 'blue'": "theme", "editor.indent = 0": "indent", "editor.keyword_case = 'title'": "keyword_case", "editor.validation_ms = -1": "validation_ms",
		"panels.explorer_width = 1": "explorer_width", "panels.history = 'never'": "history",
		"keys.new_tab='ctrl+r'": "run_script", "keys.run_script='ctrl+c'": "reserved",
		"keys.open_sql_file='alt+b'": "reserved", "keys.missing='f12'": "missing", "sql='DELETE'": "unknown",
	} {
		putConfig(t, dir, text)
		_, err := LoadOptions()
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "config.toml") || !strings.Contains(err.Error(), "--no-config") {
			t.Errorf("%s: %v", text, err)
		}
	}
}

func TestConfigFormattingAndPanels(t *testing.T) {
	dir := profile(t)
	putConfig(t, dir, `page_size=42
max_bytes_billed=456
[panels]
explorer="hide"
history="show"
history_width=25
[editor]
line_numbers=false
highlight=false
keyword_case="lower"
indent=4
validation_ms=25`)
	opts, err := LoadOptions()
	if err != nil {
		t.Fatal(err)
	}
	m := newMockModel()
	m.configure(opts)
	m.resize(120, 40)
	m.addTab()
	if m.pageSize != 42 || m.maxBytes != 456 || m.settings.ValidationMS != 25 || m.layout().explorer || !m.layout().history || m.historyPanelWidth() != 25 {
		t.Fatal("settings not applied")
	}
	for _, tab := range m.tabs {
		if !tab.editor.plain || !tab.editor.hideNumbers {
			t.Fatal("tab lost preferences")
		}
	}
	m.edit().SetValue("SELECT 'FROM' FROM (SELECT Name FROM Customers)")
	m.formatSQL()
	if got := m.edit().value; got != "select 'FROM'\nfrom (select Name\n    from Customers)" {
		t.Fatal(got)
	}
}

func TestConfiguredCommandsAcrossThemes(t *testing.T) {
	dir := profile(t)
	defer theme.Use("dark")
	old := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(old)
	lipgloss.SetColorProfile(termenv.TrueColor)
	for _, name := range []string{"dark", "light", "terminal"} {
		if err := theme.Use(name); err != nil {
			t.Fatal(err)
		}
		putConfig(t, dir, "theme='"+name+"'\n[keys]\nrun_script='f12'\nformat_sql='ctrl+r'\ncommand_palette='alt+m'\ninsert_explicit_column_list='alt+g'\ncopy_cell='f11'")
		o, err := LoadOptions()
		if err != nil {
			t.Fatal(err)
		}
		m := newMockModel()
		m.configure(o)
		m.resize(160, 50)
		m.edit().SetValue("select 1")
		m, _ = press(m, tea.KeyCtrlR)
		if m.edit().value != "SELECT 1" || len(m.tabs[0].history) != 0 {
			t.Fatal("old run key executed")
		}
		if !strings.Contains(m.shortcutView(), "F12 Run script") || !strings.Contains(m.shortcutView(), "Alt+M") || !strings.Contains(strings.Join(m.helpLines(), "\n"), "alt+g  Insert explicit column list") {
			t.Fatal("stale hints")
		}
		m, _ = send(m, tea.KeyMsg{Type: tea.KeyRunes, Alt: true, Runes: []rune("m")})
		m.input.SetValue("run script")
		m.filterPicker()
		if !strings.Contains(m.View(), "f12") {
			t.Fatal("missing palette key")
		}
		m, _ = press(m, tea.KeyEsc)
		m, _ = press(m, tea.KeyF12)
		if len(m.tabs[0].history) != 1 {
			t.Fatal("new run key failed")
		}
		for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 40}, {140, 40}, {160, 50}} {
			m.resize(size[0], size[1])
			v := m.View()
			if lipgloss.Width(v) > m.width || lipgloss.Height(v) > m.height || strings.Contains(v, "↔") {
				t.Fatalf("bad dimensions %s %v", name, size)
			}
			if name == "terminal" && strings.Contains(v, ";2;") {
				t.Fatal("terminal theme forced truecolor")
			}
		}
		putConfig(t, dir, "theme='"+name+"'\nkeys.format_sql='ctrl+r'")
		if _, err := LoadOptions(); err == nil {
			t.Fatal("conflict accepted")
		}
	}
}

func TestMonochromeCues(t *testing.T) {
	old := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(old)
	lipgloss.SetColorProfile(termenv.Ascii)
	m := newMockModel()
	m.resize(100, 30)
	m.edit().SetValue("SELECT")
	m.tabs[0].editor.selecting = true
	m.status = "Query failed"
	for _, want := range []string{"▸ QUERY EDITOR", "6 selected", "Query failed"} {
		if !strings.Contains(m.View(), want) {
			t.Fatal(want)
		}
	}
	m.setResult(0, bigqueryResult())
	m.focus = focusResults
	m.moveResultColumn(1)
	if !strings.Contains(m.View(), "Column name") || !strings.Contains(m.View(), "▸ RESULTS") {
		t.Fatal("missing monochrome selection")
	}
}

func TestVimNavigationAndInsert(t *testing.T) {
	profile(t)
	m := newMockModel()
	o := DefaultOptions()
	o.Vim = true
	m.configure(o)
	m.resize(100, 30)
	m.edit().SetValue("abc")
	m, _ = press(m, tea.KeyEsc)
	for _, key := range "hx" {
		m, _ = typeRunes(m, key)
	}
	if m.tabs[0].editor.value != "ac" || !strings.Contains(m.View(), "NORMAL") {
		t.Fatal(m.View())
	}
	for _, key := range "u0i!" {
		m, _ = typeRunes(m, key)
	}
	if m.tabs[0].editor.value != "!abc" || !strings.Contains(m.View(), "INSERT") {
		t.Fatal(m.View())
	}
}
