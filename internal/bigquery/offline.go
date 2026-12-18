package bigquery

import (
	"context"
	"errors"
	"strings"
)

// OfflineClient supplies deterministic UI fixtures. It never interprets SQL or
// accesses credentials, so the preview works without a Google Cloud account.
type OfflineClient struct{}

func (OfflineClient) Query(_ context.Context, _ string, sql string) (Result, error) {
	switch demoSQL(sql) {
	case "":
		return Result{}, errors.New("enter a query to preview results")
	case "world":
		return worldCities(), nil
	case "atlas":
		return atlas(), nil
	case "select 1":
		return Result{Columns: []string{"value"}, Rows: []Row{{Values: []string{"1"}}}, Total: 1}, nil
	case "error":
		return Result{}, errors.New("simulated query error")
	}
	rows := []Row{
		{Values: []string{"1", "Ada Lovelace", "enterprise", "2", "2000.50"}},
		{Values: []string{"2", "Grace Hopper", "startup", "3", "825.00"}},
		{Values: []string{"3", "Lin Chen", "enterprise", "5", "5160.25"}},
		{Values: []string{"4", "Ravi Shah", "agency", "1", "185.00"}},
		{Values: []string{"5", "Ida Gomes", "startup", "2", "470.50"}},
	}
	return Result{Columns: []string{"customer_id", "name", "segment", "order_count", "lifetime_value"}, Rows: rows, Total: uint64(len(rows))}, nil
}

func demoSQL(sql string) string {
	return strings.ToLower(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(sql), ";")))
}
