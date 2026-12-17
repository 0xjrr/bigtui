package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/0xjrr/bigtui/internal/project"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) resourceName() string {
	if m.active < 0 || m.active >= len(m.projects) {
		return ""
	}
	p := m.projects[m.active]
	name := p.ID
	if m.datasetExists(m.active, m.selectedDataset) {
		d := p.Resources[m.selectedDataset]
		name += "." + d.Name
		if m.selectedChild >= 0 && m.selectedChild < len(d.Children) {
			name += "." + d.Children[m.selectedChild].Name
		}
	}
	return name
}

func (m *model) recent() {
	path := m.resourceName()
	if path == "" {
		return
	}
	names := []string{path}
	for _, v := range m.recents {
		if v != path && len(names) < 30 {
			names = append(names, v)
		}
	}
	m.recents = names
}

func (m *model) favorite() {
	path := m.resourceName()
	if path == "" {
		return
	}
	next := []string{}
	found := false
	for _, s := range m.favorites {
		if s == path {
			found = true
		} else {
			next = append(next, s)
		}
	}
	if !found {
		next = append(next, path)
	}
	if m.dataDir != "" {
		b, _ := json.Marshal(next)
		if err := os.MkdirAll(m.dataDir, 0700); err != nil {
			m.status = err.Error()
			return
		}
		if err := saveBytes(filepath.Join(m.dataDir, "favorites.json"), b, true); err != nil {
			m.status = err.Error()
			return
		}
	}
	m.favorites = next
	m.status = marker(found, "Added favorite · ", "Removed favorite · ") + path
}

func (m *model) resources(favorites bool) {
	title, items := "RECENT RESOURCES", m.recents
	if favorites {
		title, items = "FAVORITES", m.favorites
	}
	var entries []action
	for _, name := range items {
		path := name
		entries = append(entries, action{path, "", func(m *model) tea.Cmd {
			if m.selectResource(path) {
				return nil
			}
			for i, p := range m.projects {
				if strings.HasPrefix(path, p.ID+".") {
					return m.loadCatalog(i, path)
				}
			}
			m.status = "Resource unavailable · " + path
			return nil
		}})
	}
	m.pick(title, entries)
}

func (m *model) selectResource(path string) bool {
	for i, p := range m.projects {
		for _, r := range searchProject("", i, p) {
			name := p.ID
			if r.datasetIndex >= 0 {
				name += "." + p.Resources[r.datasetIndex].Name
			}
			if r.childIndex >= 0 {
				name += "." + r.name
			}
			if name == path {
				m.searchResults = []searchResult{r}
				m.searchCursor = 0
				m.selectSearchResult()
				return true
			}
		}
	}
	return false
}

func (m *model) discover() tea.Cmd { return m.loadCatalog(m.active, "") }

func (m *model) refreshResource() tea.Cmd {
	if m.selectedChild >= 0 && m.loader != nil {
		if m.resourceLoading {
			return nil
		}
		m.resourceLoading = true
		m.status = "Refreshing " + m.resourceName()
		return m.loadResource(m.active, m.selectedDataset, m.selectedChild)
	}
	return m.loadCatalog(m.active, m.resourceName())
}

func (m *model) catalogBusy() bool {
	if m.resourceLoading {
		return true
	}
	for _, v := range m.projectLoading {
		if v {
			return true
		}
	}
	for _, v := range m.datasetLoading {
		if v {
			return true
		}
	}
	return false
}

func (m *model) loadCatalog(index int, selectPath string) tea.Cmd {
	if index < 0 || index >= len(m.projects) {
		return nil
	}
	if m.catalogBusy() {
		m.status = "Wait for Explorer to finish loading"
		return nil
	}
	loader, id, hidden := m.loader, m.projects[index].ID, m.showHiddenDatasets
	if loader == nil {
		if selectPath == "" {
			m.openSearch()
		} else {
			m.selectResource(selectPath)
		}
		return nil
	}
	return m.startTask("Searching datasets in "+id, func(parent context.Context) taskDone {
		ctx, cancel := context.WithTimeout(parent, 3*time.Minute)
		defer cancel()
		sets, err := loader.LoadDatasets(ctx, id, hidden)
		if err != nil {
			return taskDone{err: err}
		}
		for i, d := range sets {
			if d.Kind != "dataset" {
				continue
			}
			children, err := loader.LoadTables(ctx, id, d.Name)
			if err != nil {
				return taskDone{err: fmt.Errorf("%s · %w", d.Name, err)}
			}
			sets[i].Children, sets[i].ChildrenLoaded = children, true
		}
		return taskDone{message: "Loaded catalog · " + id, apply: func(m *model) {
			if m.projectIDAt(index) != id || hidden != m.showHiddenDatasets || m.catalogBusy() {
				m.status = "Catalog changed · retry"
				return
			}
			m.schemas = nil
			m.projects[index].Resources = sets
			m.datasetsLoaded[index] = true
			for key := range m.expandedDataset {
				if strings.HasPrefix(key, fmt.Sprintf("%d:", index)) {
					delete(m.expandedDataset, key)
				}
			}
			for i := range sets {
				m.tablesLoaded[datasetKey(index, i)] = true
			}
			if m.active == index {
				m.selectDataset(-1)
				m.showInfo = false
			}
			m.updateProjectScroll()
			if selectPath != "" {
				if !m.selectResource(selectPath) {
					m.status = "Resource unavailable · " + selectPath
				}
			} else if m.picker.title == "" && m.prompt == "" && !m.showInfo && !m.showHelp && m.write.start == nil {
				m.openSearch()
			}
		}}
	})
}

func quoteName(name string) string { return "`" + strings.ReplaceAll(name, "`", "\\`") + "`" }

func (m *model) insertColumns() tea.Cmd {
	if !m.datasetExists(m.active, m.selectedDataset) || m.selectedChild < 0 {
		m.status = "Select a table in Explorer first"
		return nil
	}
	d := m.projects[m.active].Resources[m.selectedDataset]
	if m.selectedChild >= len(d.Children) {
		return nil
	}
	child := d.Children[m.selectedChild]
	if len(child.Columns) == 0 {
		if !child.DetailsLoaded && m.loader != nil {
			loader := m.loader
			p, dataset, table := m.projects[m.active].ID, d.Name, child.Name
			path, id, e := m.resourceName(), m.activeQueryTab().id, m.activeQueryTab().editor
			return m.startTask("Loading columns", func(ctx context.Context) taskDone {
				ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
				defer cancel()
				var cols []string
				var err error
				if l, ok := loader.(columnLoader); ok {
					cols, err = l.LoadColumns(ctx, p, dataset, table)
				} else {
					var r project.Resource
					r, err = loader.LoadResource(ctx, p, dataset, table)
					cols = r.Columns
				}
				return taskDone{err: err, apply: func(m *model) {
					t := m.activeQueryTab()
					if m.resourceName() != path || t.id != id || t.editor.value != e.value || t.editor.pos != e.pos || t.editor.selecting != e.selecting || t.editor.anchor != e.anchor || m.write.start != nil || m.prompt != "" || m.picker.title != "" || m.showInfo || m.showHelp || m.searchOpen || m.inspector != "" {
						m.status = "Selection changed · no SQL inserted"
						return
					}
					if len(cols) == 0 {
						m.status = "No columns available"
						return
					}
					m.projects[m.active].Resources[m.selectedDataset].Children[m.selectedChild].Columns = cols
					m.insertColumns()
				}}
			})
		}
		m.status = "No columns available"
		return nil
	}
	names := make([]string, len(child.Columns))
	for i, name := range child.Columns {
		names[i] = quoteName(name)
	}
	path := m.resourceName()
	m.recent()
	m.edit().InsertString("SELECT " + strings.Join(names, ", ") + "\nFROM " + quoteName(path))
	m.status = "Inserted columns · " + path
	return nil
}
