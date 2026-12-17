package completion

import (
	"strings"
	"testing"

	"github.com/0xjrr/bigtui/internal/project"
)

func TestLocalScope(t *testing.T) {
	for _, tc := range []struct{ sql, want, exclude string }{
		{"WITH pick AS (SELECT * FROM events.customers) SELECT x.| FROM pick x", "name", "amount"},
		{"SELECT x.| FROM events.customers x UNION ALL SELECT x.amount FROM warehouse.orders x", "name", "amount"},
		{"SELECT c.cu| FROM `sandbox-analytics.events.customers` AS c JOIN warehouse.orders o ON o.customer_id=c.customer_id", "customer_id", "amount"},
		{"WITH pick AS (SELECT customer_id AS cid,name FROM events.customers) SELECT p.| FROM pick p", "cid", "customer_id"},
		{"WITH pick AS (SELECT name FROM events.customers) SELECT * FROM pi|", "pick", "amount"},
		{"SELECT * FROM warehouse.orders o WHERE EXISTS (SELECT 1 FROM events.customers x) AND o.|", "amount", "name"},
		{"SELECT x.| FROM events.customers x; SELECT * FROM warehouse.orders x", "name", "amount"},
		{"SELECT * FROM events.customers c WHERE 'c.na|' = 'x'", "", "name"},
		{"SELECT * FROM events.customers c -- c.na|", "", "name"},
	} {
		sql := strings.Replace(tc.sql, "|", "", 1)
		scope := LocalScope(Request{SQL: sql, Project: "sandbox-analytics", Cursor: strings.Index(tc.sql, "|")}, project.MockProjects(), nil)
		labels := " "
		for _, item := range scope.Items {
			labels += item.Label + " "
		}
		if tc.want != "" && !strings.Contains(labels, " "+tc.want+" ") || strings.Contains(labels, " "+tc.exclude+" ") {
			t.Errorf("%s got %s", tc.sql, labels)
		}
	}
}
