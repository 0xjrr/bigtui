package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
)

type backgroundTask struct {
	label  string
	cancel context.CancelFunc
}

type taskDone struct {
	message string
	err     error
	apply   func(*model)
}

func (m *model) startTask(label string, work func(context.Context) taskDone) tea.Cmd {
	if m.task.cancel != nil {
		m.status = "Wait for the current task"
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	m.task = backgroundTask{label, cancel}
	return func() tea.Msg { defer cancel(); return work(ctx) }
}

func (m *model) cancelTask() {
	if m.task.cancel != nil {
		m.task.cancel()
		m.status = "Cancellation requested"
	} else {
		m.status = "No export or catalog search running"
	}
}

func (m *model) finishTask(done taskDone) {
	m.task = backgroundTask{}
	if done.err != nil {
		m.status = "Task failed · " + done.err.Error()
		if done.err == context.Canceled {
			m.status = "Task cancelled"
		}
		return
	}
	m.status = done.message
	if done.apply != nil {
		done.apply(m)
	}
}

type clipboardResult string

var writeClipboard = clipboard.WriteAll

func copyText(s string) tea.Cmd {
	return func() tea.Msg {
		if err := writeClipboard(s); err != nil {
			return clipboardResult("Clipboard failed · " + err.Error())
		}
		return clipboardResult("Copied to clipboard")
	}
}

type exportSource struct {
	page bigquery.Result
	job  bigquery.Job
	size int
}

func (m *model) exportSource() (exportSource, bool) {
	t := m.activeQueryTab()
	r := t.result
	if t.source != nil {
		r = *t.source
	}
	if len(r.Columns) == 0 || t.running() || t.paging {
		m.status = "Load results first"
		return exportSource{}, false
	}
	return exportSource{r, t.job, m.pageSize}, true
}

func (s exportSource) stream(ctx context.Context, w io.Writer, format string, header bool) error {
	out := bufio.NewWriter(w)
	csvOut := csv.NewWriter(out)
	if format == "tsv" {
		csvOut.Comma = '\t'
	}
	if format == "json" {
		if _, err := out.WriteString("["); err != nil {
			return err
		}
	} else if header {
		if err := csvOut.Write(s.page.Columns); err != nil {
			return err
		}
	}
	count := uint64(0)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		page := s.page
		if s.job != nil && page.Offset != count {
			c, cancel := context.WithTimeout(ctx, 60*time.Second)
			var err error
			page, err = s.job.Page(c, count, s.size)
			cancel()
			if err != nil {
				return err
			}
		}
		for _, row := range page.Rows {
			if err := ctx.Err(); err != nil {
				return err
			}
			if format == "json" {
				obj := map[string]any{}
				for i, name := range s.page.Columns {
					if _, duplicate := obj[name]; duplicate {
						return fmt.Errorf("duplicate JSON field %q · alias the columns or use CSV", name)
					}
					if nullAt(row, i) {
						obj[name] = nil
						continue
					}
					v := row.Values[i]
					obj[name] = v
					if i < len(page.Types) && (page.Types[i] == "RECORD" || page.Types[i] == "JSON" || page.Types[i] == "ARRAY") && json.Valid([]byte(v)) {
						obj[name] = json.RawMessage(v)
					}
				}
				b, err := json.Marshal(obj)
				if err != nil {
					return err
				}
				if count > 0 {
					if err = out.WriteByte(','); err != nil {
						return err
					}
				}
				if _, err = out.Write(b); err != nil {
					return err
				}
			} else {
				fields := make([]string, len(s.page.Columns))
				for i := range fields {
					if nullAt(row, i) {
						fields[i] = "\\N"
					} else {
						fields[i] = row.Values[i]
					}
				}
				if err := csvOut.Write(fields); err != nil {
					return err
				}
			}
			count++
		}
		if s.job == nil || count >= s.page.Total {
			break
		}
		if len(page.Rows) == 0 {
			return fmt.Errorf("incomplete results at row %d", count)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if format == "json" {
		if err := out.WriteByte(']'); err != nil {
			return err
		}
	} else {
		csvOut.Flush()
		if err := csvOut.Error(); err != nil {
			return err
		}
	}
	return out.Flush()
}

func (m *model) exportFile(format string) {
	source, ok := m.exportSource()
	if !ok {
		return
	}
	m.ask("Export full result · "+strings.ToUpper(format)+" path", "", func(m *model, path string) tea.Cmd {
		return m.destination(path, func(m *model, overwrite bool) tea.Cmd {
			return m.startTask("Exporting full result", func(ctx context.Context) taskDone {
				err := writeFile(path, overwrite, func(w io.Writer) error { return source.stream(ctx, w, format, true) })
				return taskDone{message: "Exported full result · " + path, err: err}
			})
		})
	})
}

type limitedBuffer struct{ buf bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > 16<<20 {
		return 0, fmt.Errorf("clipboard exceeds 16 MiB · export a file instead")
	}
	return b.buf.Write(p)
}

func (m *model) copyResults(scope string) tea.Cmd {
	source, ok := m.exportSource()
	if !ok {
		return nil
	}
	t := m.activeQueryTab()
	if scope != "all" {
		source.page, source.job = t.result, nil
		if len(t.result.Rows) == 0 {
			m.status = "No visible rows"
			return nil
		}
		row := t.result.Rows[t.resultRow]
		if scope == "cell" {
			return copyText(valueAt(row, t.resultColumn))
		}
		if scope == "row" {
			source.page.Rows = []bigquery.Row{row}
		}
	}
	return m.startTask("Copying "+scope, func(ctx context.Context) taskDone {
		var buf limitedBuffer
		err := source.stream(ctx, &buf, "tsv", scope != "row")
		if err == nil {
			err = writeClipboard(strings.TrimSuffix(buf.buf.String(), "\n"))
		}
		return taskDone{message: "Copied " + scope + " to clipboard", err: err}
	})
}
