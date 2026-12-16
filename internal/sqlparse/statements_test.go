package sqlparse

import (
	"strings"
	"testing"
)

func TestStatement(t *testing.T) {
	for _, stmt := range []string{
		"SELECT 'é;', `a;b`, '''x;y''', IF(true, 1, 0) /* ; */;",
		"BEGIN IF true THEN SELECT 1; ELSE SELECT 2; END IF; END;",
		"BEGIN SELECT CASE WHEN true THEN IF(true,1,2) ELSE 0 END; SELECT 2; END;",
		"BEGIN TRANSACTION;",
		"FOR r IN (SELECT 1) DO BEGIN SELECT 1; END; END FOR;",
	} {
		script := "SELECT 0;\n" + stmt + "\nSELECT 3"
		for _, offset := range []int{10, 10 + len([]rune(stmt))/2, 10 + len([]rune(stmt))} {
			a, b := Statement(script, offset)
			if got := string([]rune(script)[a:b]); got != stmt {
				t.Errorf("cursor %d in %q got %q", offset, stmt, got)
			}
		}
		a, b := Statement(script, len([]rune(script)))
		if got := string([]rune(script)[a:b]); got != "SELECT 3" {
			t.Errorf("lost last statement of %q, got %q", script, got)
		}
	}
}
func TestWriteWarning(t *testing.T) {
	if Destructive("SELECT REPLACE('delete', 'drop', 'update'), `insert` -- CREATE\n/* TRUNCATE */") {
		t.Error("read-only SQL")
	}
	for _, op := range strings.Fields("DROP CREATE DELETE UPDATE MERGE INSERT TRUNCATE ALTER CALL EXECUTE EXPORT") {
		if !Destructive("SELECT 1;\n" + strings.ToLower(op) + " foo") {
			t.Errorf("missed %s", op)
		}
	}
}
