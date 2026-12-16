package bigquery

import (
	"context"
	"fmt"
	"math/big"
	"strings"
)

type Row struct {
	Values []string
	Null   []bool
}

type Result struct {
	Columns []string
	Types   []string
	Offset  uint64
	Rows    []Row
	Total   uint64
}

type Analysis struct {
	Valid          bool
	BytesProcessed int64
	Err            error
}

type Client interface {
	Query(context.Context, string, string) (Result, error)
}

type Analyzer interface {
	Analyze(context.Context, string, string) Analysis
}

func formatValue(value any) string {
	switch numeric := value.(type) {
	case *big.Rat:
		return strings.TrimRight(strings.TrimRight(numeric.FloatString(9), "0"), ".")
	case big.Rat:
		return strings.TrimRight(strings.TrimRight(numeric.FloatString(9), "0"), ".")
	default:
		return fmt.Sprint(value)
	}
}
