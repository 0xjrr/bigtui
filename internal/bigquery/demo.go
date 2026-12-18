package bigquery

import (
	"context"
	"fmt"

	"sync"
	"sync/atomic"
	"time"

	"github.com/0xjrr/bigtui/internal/format"
)

// DemoClient exercises the same job controls as the cloud transport.
type DemoClient struct{ OfflineClient }

var demoID atomic.Uint64

func (d DemoClient) Analyze(ctx context.Context, id, sql string) Analysis {
	return d.Estimate(ctx, id, sql, 0)
}

func (d DemoClient) Estimate(ctx context.Context, id, sql string, cap int64) Analysis {
	bytes := int64(18200000)
	if demoSQL(sql) == "large" {
		bytes = 5000000000000
	}
	if cap > 0 && bytes > cap {
		return Analysis{Err: fmt.Errorf("estimate %s exceeds limit %s", format.Bytes(bytes), format.Bytes(cap))}
	}
	if demoSQL(sql) == "error" {
		return Analysis{Err: fmt.Errorf("simulated syntax error at [1:1]")}
	}
	return Analysis{Valid: true, BytesProcessed: bytes}
}

func (d DemoClient) Start(ctx context.Context, id, sql string, cap int64) (Job, error) {
	a := d.Estimate(ctx, id, sql, cap)
	if a.Err != nil {
		return nil, a.Err
	}
	return &demoJob{sql: demoSQL(sql), id: fmt.Sprintf("demo-%d", demoID.Add(1)), bytes: a.BytesProcessed, stop: make(chan struct{})}, nil
}

type demoJob struct {
	sql, id string
	bytes   int64
	stop    chan struct{}
	once    sync.Once
}

func (j *demoJob) ID() string { return j.id }

func (j *demoJob) Cancel(context.Context) error { j.once.Do(func() { close(j.stop) }); return nil }

func (j *demoJob) Wait(ctx context.Context) (Stats, error) {
	delay := 80 * time.Millisecond
	if j.sql == "slow" {
		delay = 20 * time.Second
	}
	select {
	case <-ctx.Done():
		return Stats{}, ctx.Err()
	case <-j.stop:
		return Stats{}, context.Canceled
	case <-time.After(delay):
		return Stats{Bytes: j.bytes, Duration: delay, CacheHit: j.sql == "select 1"}, nil
	}
}

func (j *demoJob) Page(ctx context.Context, start uint64, size int) (Result, error) {
	if j.sql == "details" {
		r := Result{Columns: []string{"id", "name", "note", "profile"}, Types: []string{"INTEGER", "STRING", "STRING", "JSON"}, Total: 7, Offset: start}
		names := []string{"Ada", "Grace", "東京", "Lin", "Zoe", "Ravi", "Ida"}
		notes := []string{"", "", "line one\nline two", "a, b", "quoted \"text\"", "tab\tvalue", "NULL"}
		for i := start; i < r.Total && len(r.Rows) < size; i++ {
			profile := fmt.Sprintf(`{"customer":"%s","orders":[{"amount":42,"currency":"GBP"}],"description":"A long preview value that extends beyond the available column width."}`, names[i])
			r.Rows = append(r.Rows, Row{Values: []string{fmt.Sprint(i + 1), names[i], notes[i], profile}, Null: []bool{false, false, i == 0, false}})
		}
		return r, nil
	}
	r, err := (OfflineClient{}).Query(ctx, "", j.sql)
	if err != nil {
		return Result{}, err
	}
	if len(r.Types) == 0 {
		r.Types = []string{"INTEGER", "STRING", "STRING", "INTEGER", "NUMERIC"}[:len(r.Columns)]
	}
	if j.sql == "pages" {
		r.Total = 1025
	}
	rows := r.Rows
	r.Rows = nil
	r.Offset = start
	for i := start; i < r.Total && len(r.Rows) < size; i++ {
		row := rows[i%uint64(len(rows))]
		row.Values = append([]string(nil), row.Values...)
		if j.sql == "pages" {
			row.Values[0] = fmt.Sprint(i + 1)
		}
		r.Rows = append(r.Rows, row)
	}
	return r, nil
}
