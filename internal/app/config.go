package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Options struct {
	SQLFile        string         `toml:"-"`
	SQL            string         `toml:"-"`
	Project        string         `toml:"project"`
	History        bool           `toml:"history"`
	Restore        bool           `toml:"restore_session"`
	PageSize       int            `toml:"page_size"`
	MaxBytesBilled int64          `toml:"max_bytes_billed"`
	Theme          string         `toml:"theme"`
	Vim            bool           `toml:"vim"`
	Editor         EditorSettings `toml:"editor"`
	Panels         struct {
		Explorer      string `toml:"explorer"`
		History       string `toml:"history"`
		ExplorerWidth int    `toml:"explorer_width"`
		HistoryWidth  int    `toml:"history_width"`
	} `toml:"panels"`
	Keys map[string]string `toml:"keys"`
}

type EditorSettings struct {
	LineNumbers  bool   `toml:"line_numbers"`
	Highlight    bool   `toml:"highlight"`
	KeywordCase  string `toml:"keyword_case"`
	Indent       int    `toml:"indent"`
	ValidationMS int    `toml:"validation_ms"`
}

func DefaultOptions() Options {
	o := Options{PageSize: 100, Theme: "dark", Editor: EditorSettings{
		LineNumbers: true, Highlight: true, KeywordCase: "upper", Indent: 2, ValidationMS: 400,
	}}
	o.Panels.Explorer, o.Panels.History = "auto", "auto"
	return o
}

func LoadOptions() (Options, error) {
	o := DefaultOptions()
	dir, err := os.UserConfigDir()
	if err != nil {
		return o, fmt.Errorf("cannot locate config (%w), use --no-config for defaults", err)
	}
	path := filepath.Join(dir, "bigtui", "config.toml")
	md, err := toml.DecodeFile(path, &o)
	if os.IsNotExist(err) {
		return o, nil
	}
	if err == nil {
		if unknown := md.Undecoded(); len(unknown) > 0 {
			err = fmt.Errorf("unknown setting %q", unknown[0])
		} else {
			err = o.validate()
		}
	}
	if err != nil {
		return Options{}, fmt.Errorf("%s: %w (fix this file or use --no-config for defaults)", path, err)
	}
	return o, nil
}

var modes = map[string]int{"auto": 0, "show": 1, "hide": -1}

func (o Options) validate() error {
	e, p := o.Editor, o.Panels
	switch {
	case o.Theme != "dark" && o.Theme != "light" && o.Theme != "terminal":
		return fmt.Errorf("theme must be dark, light or terminal")
	case o.PageSize < 1 || o.PageSize > 10000:
		return fmt.Errorf("page_size must be 1–10000")
	case o.MaxBytesBilled < 0:
		return fmt.Errorf("max_bytes_billed cannot be negative")
	case e.ValidationMS < 0 || e.ValidationMS > 10000:
		return fmt.Errorf("editor.validation_ms must be 0–10000")
	case e.Indent < 1 || e.Indent > 8:
		return fmt.Errorf("editor.indent must be 1–8")
	case e.KeywordCase != "upper" && e.KeywordCase != "lower" && e.KeywordCase != "preserve":
		return fmt.Errorf("editor.keyword_case must be upper, lower or preserve")
	case p.ExplorerWidth != 0 && (p.ExplorerWidth < 18 || p.ExplorerWidth > 50):
		return fmt.Errorf("panels.explorer_width must be 0 or 18–50")
	case p.HistoryWidth != 0 && (p.HistoryWidth < 22 || p.HistoryWidth > 50):
		return fmt.Errorf("panels.history_width must be 0 or 22–50")
	}
	for name, value := range map[string]string{"explorer": p.Explorer, "history": p.History} {
		if _, ok := modes[value]; !ok {
			return fmt.Errorf("panels.%s must be auto, show or hide", name)
		}
	}
	return validateBindings(o.Keys)
}

func actionID(a action) string {
	return strings.ReplaceAll(strings.ToLower(a.name), " ", "_")
}

func validateBindings(keys map[string]string) error {
	known := map[string]bool{}
	used := map[string]string{}
	for _, a := range actions() {
		id := actionID(a)
		known[id] = true
		key, custom := keys[id]
		if !custom {
			key = a.key
		} else if !validKey(key) {
			return fmt.Errorf("keys.%s: unsupported or reserved shortcut %q (try alt+g or f12)", id, key)
		}
		if key != "" {
			if other, ok := used[key]; ok {
				return fmt.Errorf("keys.%s and keys.%s both use %s, choose distinct shortcuts", other, id, key)
			}
			used[key] = id
		}
	}
	for id := range keys {
		if !known[id] {
			return fmt.Errorf("unknown command keys.%s (use the palette name in lowercase with underscores)", id)
		}
	}
	return nil
}

func validKey(key string) bool {
	switch key {
	case "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10", "f11", "f12", "alt+/":
		return true
	case "alt+b", "alt+f":
		return false
	}
	if len(key) == 5 && strings.HasPrefix(key, "alt+") {
		return key[4] >= 'a' && key[4] <= 'z'
	}
	// Reserve control codes used by the terminal, editor, navigation and quit.
	return len(key) == 6 && strings.HasPrefix(key, "ctrl+") && strings.ContainsRune("fglnoprstwxyz", rune(key[5]))
}
