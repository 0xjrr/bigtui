package sqlparse

import (
	"strings"
	"unicode"
)

// Statement returns rune bounds for the top-level statement at the cursor.
// Scripting blocks own their inner semicolons. BEGIN TRANSACTION is standalone.
func Statement(sql string, cursor int) (int, int) {
	ts := Code(sql)
	r := []rune(sql)
	start := 0
	var blocks []string
	atStart := true
	for i, t := range ts {
		next := ""
		if i+1 < len(ts) {
			next = ts[i+1].Upper()
		}
		switch t.Upper() {
		case "BEGIN":
			if next != "TRANSACTION" && next != ";" {
				blocks = append(blocks, t.Upper())
			}
		case "CASE":
			if i == 0 || ts[i-1].Upper() != "END" {
				if atStart {
					blocks = append(blocks, "CASE")
				} else {
					blocks = append(blocks, "expression")
				}
			}
		case "FOR", "WHILE", "LOOP", "REPEAT", "IF":
			if atStart {
				blocks = append(blocks, t.Upper())
			}
		case "END":
			if len(blocks) > 0 {
				blocks = blocks[:len(blocks)-1]
			}
		case ";":
			if len(blocks) == 0 {
				if cursor <= t.End || i == len(ts)-1 {
					return start, t.End
				}
				start = t.End
				for start < len(r) && unicode.IsSpace(r[start]) {
					start++
				}
			}
		}
		switch t.Upper() {
		case ";", "BEGIN", "THEN", "ELSE", "DO", "LOOP", "REPEAT", ":":
			atStart = len(blocks) == 0 || blocks[len(blocks)-1] != "expression"
		default:
			atStart = false
		}
	}
	return start, len(r)
}

func Destructive(sql string) bool {
	for _, t := range Code(sql) {
		switch t.Upper() {
		case "DELETE", "TRUNCATE", "UPDATE", "DROP", "ALTER", "MERGE", "EXECUTE", "CREATE", "EXPORT", "LOAD", "INSERT", "CALL", "GRANT", "REVOKE":
			return true
		}
	}
	return false
}

func Location(sql string, offset int) (int, int) {
	r := []rune(sql)
	s := string(r[:min(len(r), max(0, offset))])
	return 1 + strings.Count(s, "\n"), 1 + len([]rune(s[strings.LastIndex(s, "\n")+1:]))
}
