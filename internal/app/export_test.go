package app

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xjrr/bigtui/internal/bigquery"
)

func TestPageToolsAndFullExport(t *testing.T) {
	m := demoModel("details")
	m.pageSize = 3
	finishDemo(&m, m.execute("script"))
	tab := m.activeQueryTab()
	if grid := m.renderResults(); !strings.Contains(grid, "NULL") || !strings.Contains(grid, "''") {
		t.Fatal(grid)
	}
	tab.resultColumn = 3
	m.inspectCell()
	if !strings.Contains(m.inspector, "currency") || !strings.Contains(m.inspector, "beyond") {
		t.Fatal(m.inspector)
	}
	m.inspectKey("esc")
	m.update(m.page(1)())
	m.filterPage()
	answer(&m, "Ravi")
	if len(tab.result.Rows) != 1 || tab.rowNumber(0) != 6 {
		t.Fatal(m.renderResults())
	}
	source, ok := m.exportSource()
	if !ok {
		t.Fatal("no source")
	}
	for _, format := range []string{"csv", "tsv", "json"} {
		var buf bytes.Buffer
		if err := source.stream(context.Background(), &buf, format, true); err != nil {
			t.Fatal(err)
		}
		if format == "json" {
			var rows []map[string]any
			if err := json.Unmarshal(buf.Bytes(), &rows); err != nil {
				t.Fatal(err)
			}
			if len(rows) != 7 || rows[0]["note"] != nil || rows[1]["note"] != "" || rows[2]["name"] != "東京" || rows[6]["profile"].(map[string]any)["customer"] != "Ida" {
				t.Fatal(rows)
			}
		} else {
			r := csv.NewReader(&buf)
			if format == "tsv" {
				r.Comma = '\t'
			}
			rows, err := r.ReadAll()
			if err != nil || len(rows) != 8 || rows[1][2] != "\\N" || rows[2][2] != "" || rows[3][2] != "line one\nline two" || rows[4][2] != "a, b" || rows[5][2] != "quoted \"text\"" || rows[6][2] != "tab\tvalue" || rows[7][2] != "NULL" {
				t.Fatal(err, rows)
			}
		}
	}
	m.resetPage()
	tab.resultColumn = 0
	m.sortPage()
	m.sortPage()
	if tab.result.Rows[0].Values[0] != "6" {
		t.Fatal("numeric order")
	}
	m.searchPage()
	answer(&m, "Lin")
	if tab.resultColumn != 1 || tab.resultRow != 2 {
		t.Fatal("page search")
	}
}

func TestExportCancelAndCollision(t *testing.T) {
	m := demoModel("pages")
	m.pageSize = 10
	finishDemo(&m, m.execute("script"))
	dir := t.TempDir()
	path := filepath.Join(dir, "results.csv")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	m.exportFile("csv")
	if answer(&m, path) != nil || !strings.Contains(m.prompt, "OVERWRITE") {
		t.Fatal("overwritten without confirmation")
	}
	cmd := answer(&m, "OVERWRITE")
	m.cancelTask()
	m.update(cmd())
	b, _ := os.ReadFile(path)
	files, _ := os.ReadDir(dir)
	if string(b) != "original" || len(files) != 1 || m.status != "Task cancelled" {
		t.Fatal(m.status)
	}
	m.exportFile("csv")
	answer(&m, path)
	m.update(answer(&m, "OVERWRITE")())
	b, err := os.ReadFile(path)
	if err != nil || bytes.Count(b, []byte("\n")) != 1026 {
		t.Fatal(m.status, err)
	}
	if saveBytes(path, []byte("race"), false) == nil {
		t.Fatal("replaced existing destination")
	}
}

func TestFrozenColumnAndNumericSort(t *testing.T) {
	m := demoModel("")
	m.resize(80, 24)
	r := bigquery.Result{}
	for i := 0; i < 15; i++ {
		r.Columns = append(r.Columns, "long_name")
		r.Types = append(r.Types, "INT64")
	}
	r.Rows = []bigquery.Row{{Values: []string{"10"}}, {Values: []string{"2"}}, {Values: []string{"33"}}}
	m.setResult(0, r)
	m.sortPage()
	tab := m.activeQueryTab()
	if tab.result.Rows[0].Values[0] != "2" {
		t.Fatal(tab.result)
	}
	m.freeze()
	m.moveResultColumn(14)
	cols, _ := tab.displayColumns()
	if cols[0] != 0 || cols[len(cols)-1] != 14 {
		t.Fatal(cols)
	}
}
