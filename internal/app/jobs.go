package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/format"
	"github.com/0xjrr/bigtui/internal/sqlparse"
	tea "github.com/charmbracelet/bubbletea"
)

type jobReady struct {
	tabID, history int
	job            bigquery.Job
}

type cancelResult struct {
	tabID, history int
	err            error
}

type elapsed struct{ tabID, history int }

type pageResult struct {
	wheel          int
	tabID, history int
	result         bigquery.Result
	err            error
}

func (t *queryTab) running() bool {
	return len(t.history) > 0 && t.history[len(t.history)-1].status == "running"
}

func (m *model) execute(mode string) tea.Cmd {
	tab := m.activeQueryTab()
	if m.billingProjectID() == "" {
		m.status = "No project selected. Add a project first."
		return nil
	}
	if tab.paging {
		m.status = "Waiting for results page"
		return nil
	}
	if tab.running() {
		m.status = "Already running · " + m.label("f6") + " cancels a query"
		return nil
	}
	m.closeCompletion()
	e := tab.editor
	a, b := 0, len([]rune(e.value))
	if mode == "selection" {
		a, b = e.selection()
		if a == b {
			m.status = "Select SQL with Shift+arrows first"
			return nil
		}
	} else if mode == "statement" {
		a, b = sqlparse.Statement(e.value, e.pos)
	}
	sql := string([]rune(e.value)[a:b])
	if strings.TrimSpace(sql) == "" {
		m.status = "Enter SQL before running"
		return nil
	}
	start := func(m *model) tea.Cmd {
		t := m.activeQueryTab()
		line, col := sqlparse.Location(e.value, a)
		t.history = append(t.history, runRecord{
			sql: sql, status: "running", started: time.Now(), project: m.billingProjectID(),
			mode: mode, line: line, col: col, offset: a,
		})
		t.historyCursor = len(t.history) - 1
		t.job = nil
		t.firstPageFailed = false
		t.cancelling = false
		m.setResult(m.activeTab, bigquery.Result{})
		m.status = "Running query against " + m.billingProjectID() + "..."
		return m.runQuery(t.historyCursor)
	}
	if sqlparse.Destructive(sql) {
		m.write = writeConfirmation{start: start}
		return nil
	}
	return start(m)
}

func (m *model) startWait(msg jobReady) tea.Cmd {
	i := m.tabIndex(msg.tabID)
	if i < 0 || len(m.tabs[i].history)-1 != msg.history || !m.tabs[i].running() {
		return nil
	}
	t := &m.tabs[i]
	t.job = msg.job
	t.history[msg.history].jobID = msg.job.ID()
	size := m.pageSize
	wait := func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		stats, err := msg.job.Wait(ctx)
		if errors.Is(err, context.DeadlineExceeded) {
			c, stop := context.WithTimeout(context.Background(), 10*time.Second)
			defer stop()
			_ = msg.job.Cancel(c)
		}
		finished := queryFinished{err: err, stats: stats, tabID: msg.tabID, history: msg.history}
		// A read failure must never suggest that a completed write needs resubmitting.
		if err == nil {
			finished.result, finished.pageErr = readPage(msg.job, 0, size)
		}
		return finished
	}
	var cancel tea.Cmd
	if t.cancelling {
		cancel = cancelJob(t)
	}
	return tea.Batch(wait, cancel, tick(elapsed{msg.tabID, msg.history}))
}

func tick(id elapsed) tea.Cmd { return tea.Tick(time.Second, func(time.Time) tea.Msg { return id }) }

func cancelJob(t *queryTab) tea.Cmd {
	job, id, index := t.job, t.id, len(t.history)-1
	if job == nil {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return cancelResult{id, index, job.Cancel(ctx)}
	}
}

func (m *model) cancelRun() tea.Cmd {
	t := m.activeQueryTab()
	if !t.running() || t.cancelling {
		return nil
	}
	t.cancelling = true
	m.status = "Cancellation requested · waiting for confirmation"
	return cancelJob(t)
}

func readPage(job bigquery.Job, start uint64, size int) (bigquery.Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	return job.Page(ctx, start, size)
}

func (m *model) page(delta int) tea.Cmd {
	return m.fetchPage(delta, false)
}

func (m *model) fetchPage(delta int, wheel bool) tea.Cmd {
	t := m.activeQueryTab()
	if t.running() || t.paging || t.job == nil || len(t.history) > 0 && t.history[len(t.history)-1].status != "done" {
		return nil
	}
	start := int64(t.result.Offset) + int64(delta*m.pageSize)
	if t.firstPageFailed {
		start = 0
	} else if start < 0 || uint64(start) >= t.result.Total {
		return nil
	}
	t.paging = true
	id, index, job, size := t.id, len(t.history)-1, t.job, m.pageSize
	m.status = "Loading results…"
	return func() tea.Msg {
		r, err := readPage(job, uint64(start), size)
		msg := pageResult{tabID: id, history: index, result: r, err: err}
		if wheel {
			msg.wheel = delta
		}
		return msg
	}
}

func (m *model) applyPage(msg pageResult) {
	i := m.tabIndex(msg.tabID)
	if i < 0 || len(m.tabs[i].history)-1 != msg.history {
		return
	}
	m.tabs[i].paging = false
	if msg.err == nil {
		m.tabs[i].firstPageFailed = false
		if msg.history >= 0 {
			m.tabs[i].history[msg.history].rows = msg.result.Total
		}
		t := &m.tabs[i]
		column, left := t.resultColumn, t.resultLeft
		m.setResult(i, msg.result)
		if msg.wheel != 0 && len(t.columnWidths) > 0 {
			t.resultColumn = min(column, len(t.columnWidths)-1)
			t.resultLeft = min(left, t.resultColumn)
			if msg.wheel < 0 {
				t.resultRow = max(0, len(t.result.Rows)-1)
				t.resultTop, _ = visibleResultRows(*t)
			}
		}
	}
	if i != m.activeTab {
		return
	}
	if msg.err != nil {
		m.status = "Page failed: " + msg.err.Error()
	} else {
		m.status = "Page loaded"
	}
}

func (t queryTab) jobSummary(cancelKey string) string {
	if len(t.history) == 0 {
		return ""
	}
	r := t.history[len(t.history)-1]
	if r.status == "running" {
		action := "Running"
		if t.cancelling {
			action = "Cancelling"
		}
		return fmt.Sprintf("%s %s · %s · %s Cancel", action, r.jobID, time.Since(r.started).Round(time.Second), cancelKey)
	}
	if r.jobID == "" {
		return ""
	}
	if r.status != "done" {
		return r.jobID + " · " + r.status
	}
	cache := "cache miss"
	if r.stats.CacheHit {
		cache = "cache hit"
	}
	return fmt.Sprintf("%s · %s · %s processed · %s · %s", r.mode, r.duration.Round(time.Millisecond), format.Bytes(r.stats.Bytes), cache, r.jobID)
}

var sqlLocation = regexp.MustCompile(`\[(\d+):(\d+)\]`)

func (t *queryTab) locateError(r runRecord, err error) string {
	loc := sqlLocation.FindStringSubmatch(err.Error())
	if loc == nil {
		return err.Error()
	}
	line, _ := strconv.Atoi(loc[1])
	col, _ := strconv.Atoi(loc[2])
	if line == 1 {
		col += r.col - 1
	}
	line += r.line - 1
	sql := []rune(t.editor.value)
	if r.offset+len([]rune(r.sql)) <= len(sql) && string(sql[r.offset:r.offset+len([]rune(r.sql))]) == r.sql {
		pos := 0
		for n := 1; n < line && pos < len(sql); n++ {
			for pos < len(sql) && sql[pos] != '\n' {
				pos++
			}
			pos++
		}
		t.editor.pos = clamp(pos+col-1, 0, len(sql))
		t.editor.selecting = false
	}
	return fmt.Sprintf("line %d, column %d · %s", line, col, err)
}

func (m *model) editLimit() {
	m.ask("Maximum bytes billed · 0 uses project default", "", func(m *model, v string) tea.Cmd {
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil || n < 0 {
			m.status = "Invalid byte limit"
			return nil
		}
		m.maxBytes = n
		for i := range m.tabs {
			m.tabs[i].invalidateAnalysis()
		}
		m.status = "Billing limit updated"
		return nil
	})
}
