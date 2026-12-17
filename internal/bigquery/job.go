package bigquery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	bq "cloud.google.com/go/bigquery"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/iterator"
)

type Job interface {
	ID() string
	Cancel(context.Context) error
	Wait(context.Context) (Stats, error)
	Page(context.Context, uint64, int) (Result, error)
}

type Stats struct {
	Bytes    int64
	CacheHit bool
	Duration time.Duration
}

type Runner interface {
	Start(context.Context, string, string, int64) (Job, error)
	Estimate(context.Context, string, string, int64) Analysis
}

type CloudClient struct {
	mu       sync.Mutex
	clients  map[string]*bq.Client
	closed   bool
	lifetime context.Context
	cancel   context.CancelFunc
}

func (c *CloudClient) project(ctx context.Context, id string) (*bq.Client, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, errors.New("client closed")
	}
	if client := c.clients[id]; client != nil {
		return client, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Cached credentials must outlive the dry run that first opened the client.
	if c.lifetime == nil {
		c.lifetime, c.cancel = context.WithCancel(context.WithoutCancel(ctx))
	}
	client, err := bq.NewClient(c.lifetime, id)
	if err != nil {
		return nil, err
	}
	if c.clients == nil {
		c.clients = map[string]*bq.Client{}
	}
	c.clients[id] = client
	return client, nil
}

func (c *CloudClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	if c.cancel != nil {
		c.cancel()
	}
	var err error
	for _, client := range c.clients {
		err = errors.Join(err, client.Close())
	}
	c.clients = nil
	return err
}

func (c *CloudClient) submit(ctx context.Context, id, sql string, limit int64, dry bool) (*bq.Job, error) {
	client, err := c.project(ctx, id)
	if err != nil {
		return nil, err
	}
	q := client.Query(sql)
	q.DryRun = dry
	q.MaxBytesBilled = limit
	return q.Run(ctx)
}

func (c *CloudClient) Analyze(ctx context.Context, id, sql string) Analysis {
	return c.Estimate(ctx, id, sql, 0)
}

func (c *CloudClient) Estimate(ctx context.Context, id, sql string, limit int64) Analysis {
	job, err := c.submit(ctx, id, sql, limit, true)
	if err != nil {
		return Analysis{Err: err}
	}
	status := job.LastStatus()
	if err := status.Err(); err != nil {
		return Analysis{Err: err}
	}
	return Analysis{Valid: true, BytesProcessed: stats(status).Bytes}
}

func (c *CloudClient) Start(ctx context.Context, id, sql string, limit int64) (Job, error) {
	job, err := c.submit(ctx, id, sql, limit, false)
	if err != nil {
		return nil, err
	}
	return cloudJob{job}, nil
}

func (c *CloudClient) Query(ctx context.Context, id, sql string) (Result, error) {
	job, err := c.Start(ctx, id, sql, 0)
	if err != nil {
		return Result{}, err
	}
	if _, err = job.Wait(ctx); err != nil {
		return Result{}, err
	}
	return job.Page(ctx, 0, 100)
}

type cloudJob struct{ *bq.Job }

func stats(status *bq.JobStatus) Stats {
	s := status.Statistics
	if s == nil {
		return Stats{}
	}
	result := Stats{Bytes: s.TotalBytesProcessed}
	if !s.EndTime.IsZero() && !s.StartTime.IsZero() {
		result.Duration = s.EndTime.Sub(s.StartTime)
	}
	if qs, ok := s.Details.(*bq.QueryStatistics); ok {
		result.CacheHit = qs.CacheHit
	}
	return result
}

func (j cloudJob) Wait(ctx context.Context) (Stats, error) {
	status, err := j.Job.Wait(ctx)
	if err != nil {
		// The results endpoint may fail before Wait reads the final job status.
		// Only the terminal status can confirm a cancellation.
		if ctx.Err() != nil {
			return Stats{}, ctx.Err()
		}
		final, statusErr := j.Status(ctx)
		if statusErr != nil || !final.Done() {
			return Stats{}, err
		}
		status = final
	}
	if err = status.Err(); err != nil {
		var b *bq.Error
		if errors.As(err, &b) && b.Reason == "stopped" {
			return Stats{}, context.Canceled
		}
		for _, detail := range status.Errors {
			if detail.Reason == "stopped" {
				return Stats{}, context.Canceled
			}
		}
	}
	return stats(status), err
}

// Retry only idempotent result reads. A retry restarts at the same row.
func (j cloudJob) Page(ctx context.Context, start uint64, size int) (Result, error) {
	for attempt := 0; ; attempt++ {
		result, err := j.read(ctx, start, size)
		var api *googleapi.Error
		if attempt >= 2 || !errors.As(err, &api) || (api.Code < 500 && api.Code != http.StatusTooManyRequests) {
			return result, err
		}
		select {
		case <-ctx.Done():
			return Result{}, ctx.Err()
		case <-time.After(time.Second << attempt):
		}
	}
}

func (j cloudJob) read(ctx context.Context, start uint64, size int) (Result, error) {
	if size < 1 {
		return Result{}, fmt.Errorf("invalid page size %d", size)
	}
	it, err := j.Read(ctx)
	if err != nil {
		return Result{}, err
	}
	it.StartIndex = start
	it.PageInfo().MaxSize = size
	result := Result{Offset: start, Total: it.TotalRows}
	for len(result.Rows) < size {
		var values []bq.Value
		err = it.Next(&values)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return Result{}, err
		}
		row := Row{Values: make([]string, len(values)), Null: make([]bool, len(values))}
		for i, v := range values {
			row.Values[i] = formatValue(v)
			switch v.(type) {
			case []bq.Value, map[string]bq.Value:
				if b, err := json.Marshal(v); err == nil {
					row.Values[i] = string(b)
				}
			}
			row.Null[i] = v == nil
		}
		result.Rows = append(result.Rows, row)
	}
	for _, field := range it.Schema {
		result.Columns = append(result.Columns, field.Name)
		typ := string(field.Type)
		if field.Repeated {
			typ = "ARRAY"
		}
		result.Types = append(result.Types, typ)
	}
	result.Total = it.TotalRows
	return result, nil
}
