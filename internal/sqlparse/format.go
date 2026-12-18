package sqlparse

import "strings"

// Format changes whitespace and keyword case only. Token contents and adjacent
// punctuation (including raw strings and operators) stay intact.
func Format(sql string) string {
	return FormatWith(sql, "upper", 2)
}

func FormatWith(sql, keywordCase string, indent int) string {
	tokens := Tokens(sql)
	r := []rune(sql)
	var out strings.Builder
	last, depth := 0, 0
	prev := ""
	newline := false
	for _, t := range tokens {
		word := t.Text
		if t.Kind == "keyword" && prev != "." && prev != "@" {
			word = t.Upper()
		}
		if word == ")" {
			depth = max(0, depth-1)
		}
		clause := false
		switch word {
		case "SELECT", "FROM", "WHERE", "GROUP", "HAVING", "QUALIFY", "ORDER", "LIMIT", "UNION", "WITH", "LEFT", "RIGHT", "INNER", "FULL", "CROSS":
			clause = true
		case "JOIN":
			clause = prev != "LEFT" && prev != "RIGHT" && prev != "FULL" && prev != "INNER" && prev != "CROSS" && prev != "OUTER"
		}
		gap := string(r[last:t.Start])
		if last > 0 {
			switch {
			case newline || prev == ";" || clause && prev != "(" && prev != "." && gap != "":
				out.WriteString("\n" + strings.Repeat(" ", depth*indent))
			case gap != "" || prev == ",":
				out.WriteByte(' ')
			}
		}
		display := word
		if t.Kind == "keyword" && prev != "." && prev != "@" {
			switch keywordCase {
			case "lower":
				display = strings.ToLower(word)
			case "preserve":
				display = t.Text
			}
		}
		out.WriteString(display)
		newline = t.Kind == "comment" && !strings.HasPrefix(word, "/*")
		if word == "(" {
			depth++
		}
		last, prev = t.End, word
	}
	return out.String()
}
