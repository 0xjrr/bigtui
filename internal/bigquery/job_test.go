package bigquery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	bq "cloud.google.com/go/bigquery"
	"google.golang.org/api/option"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// Exercise the real SDK's serialization, polling and iterator without a socket.
func TestCloudJob(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const sql = "SELECT 42"
	const job = `{"jobReference":{"jobId":"test-job","projectId":"project","location":"US"},"configuration":{"query":{"query":"SELECT 42"}},"statistics":{"startTime":"1000","endTime":"2100","totalBytesProcessed":"123456","query":{"cacheHit":true,"totalBytesProcessed":"123456"}},"status":{"state":"DONE"}}`
	const schema = `"jobComplete":true,"totalRows":"32","schema":{"fields":[{"name":"id","type":"INTEGER"}]}`
	calls, pages := 0, 0
	cancelled := false
	transport := fakeTransport(func(req *http.Request) (*http.Response, error) {
		path := req.URL.Path
		body := job
		code := 200
		switch {
		case req.Method == "POST" && strings.HasSuffix(path, "/projects/project/jobs"):
			var payload struct {
				Configuration struct {
					DryRun bool
					Query  struct{ Query, MaximumBytesBilled string }
				}
			}
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			conf := payload.Configuration
			if conf.DryRun != (calls == 0) || conf.Query.Query != sql || conf.Query.MaximumBytesBilled != "20000000" {
				t.Fatalf("unexpected job options %+v", conf)
			}
			calls++
		case req.Method == "POST" && strings.HasSuffix(path, "/jobs/test-job/cancel"):
			cancelled = true
			body = "{}"
		case strings.HasSuffix(path, "/queries/test-job"):
			q := req.URL.Query()
			switch {
			case cancelled:
				code = 400
				body = `{"error":{"code":400,"message":"operation stopped"}}`
			case q.Get("maxResults") == "0":
				body = "{" + schema + "}"
			default:
				if q.Get("startIndex") != "30" || q.Get("maxResults") != "2" {
					t.Fatalf("unbounded read %v", q)
				}
				pages++
				body = "{" + schema + `,"rows":[{"f":[{"v":"42"}]},{"f":[{"v":null}]}]}`
			}
		case strings.HasSuffix(path, "/jobs/test-job"):
			if cancelled {
				body = strings.Replace(job, `"state":"DONE"`, `"state":"DONE","errorResult":{"reason":"stopped","message":"Cancelled"}`, 1)
			}
		default:
			t.Fatalf("unexpected request %s %s", req.Method, path)
		}
		return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	client, err := bq.NewClient(ctx, "project", option.WithHTTPClient(&http.Client{Transport: transport}), option.WithoutAuthentication())
	if err != nil {
		t.Fatal(err)
	}
	c := CloudClient{clients: map[string]*bq.Client{"project": client}}
	if a := c.Estimate(ctx, "project", sql, 20000000); !a.Valid || a.BytesProcessed != 123456 {
		t.Fatalf("estimate %+v", a)
	}
	j, err := c.Start(ctx, "project", sql, 20000000)
	if err != nil || j.ID() != "test-job" {
		t.Fatalf("start %v %v", j, err)
	}
	stats, err := j.Wait(ctx)
	if err != nil || stats.Bytes != 123456 || !stats.CacheHit || stats.Duration != 1100*time.Millisecond {
		t.Fatalf("stats %+v %v", stats, err)
	}
	result, err := j.Page(ctx, 30, 2)
	if err != nil || result.Total != 32 || len(result.Rows) != 2 || result.Rows[0].Values[0] != "42" || !result.Rows[1].Null[0] {
		t.Fatalf("page %+v %v", result, err)
	}
	if err := j.Cancel(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := j.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel %v", err)
	}
	if calls != 2 || pages != 1 || !cancelled {
		t.Fatalf("posts=%d pages=%d cancelled=%v", calls, pages, cancelled)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.project(ctx, "project"); err == nil {
		t.Fatal("closed client reused")
	}
}
