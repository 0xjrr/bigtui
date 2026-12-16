// Package sqlparse tokenizes GoogleSQL for editor operations. Offsets are in runes.
package sqlparse

import (
	"strings"
	"unicode"
)

type Token struct {
	Text, Kind string
	Start, End int
}

func (t Token) Upper() string { return strings.ToUpper(t.Text) }

const keywords = " SELECT DISTINCT AS FROM WHERE HAVING GROUP BY ALL ORDER DESC ASC QUALIFY LIMIT OFFSET WITH RECURSIVE EXCEPT REPLACE JOIN USING LEFT INNER RIGHT OUTER FULL ON UNNEST UNION INTERSECT CROSS AND OR IN IS NOT BETWEEN LIKE OVER PARTITION ROWS RANGE CASE WHEN THEN ELSE END IF FOR LOOP WHILE REPEAT UNTIL BEGIN TRANSACTION COMMIT ROLLBACK DECLARE SET RETURN EXECUTE IMMEDIATE INSERT INTO VALUES UPDATE DELETE CREATE TABLE VIEW FUNCTION PROCEDURE TEMP OR REPLACE DROP TRUNCATE ALTER MERGE MATCHED CAST SAFE_CAST COUNT SUM AVG MIN MAX ARRAY STRUCT NULL TRUE FALSE "

func Tokens(sql string) []Token {
	r := []rune(sql)
	var out []Token
	for i := 0; i < len(r); {
		start := i
		c := r[i]
		i++
		kind := "symbol"
		switch {
		case unicode.IsSpace(c):
			continue
		case c == '#' || i < len(r) && c == '-' && r[i] == '-':
			kind = "comment"
			for i < len(r) && r[i] != '\n' {
				i++
			}
		case c == '/' && i < len(r) && r[i] == '*':
			kind = "comment"
			i++
			for i < len(r) {
				if r[i] == '*' && i+1 < len(r) && r[i+1] == '/' {
					i += 2
					break
				}
				i++
			}
		case c == '\'' || c == '"' || c == '`':
			kind = "literal"
			if c == '`' {
				kind = "identifier"
			}
			triple := c != '`' && i+1 < len(r) && r[i] == c && r[i+1] == c
			if triple {
				i += 2
			}
			for i < len(r) {
				if r[i] == '\\' && i+1 < len(r) {
					i += 2
					continue
				}
				if r[i] == c {
					if !triple {
						i++
						break
					}
					if i+2 < len(r) && r[i+1] == c && r[i+2] == c {
						i += 3
						break
					}
				}
				i++
			}
		case unicode.IsLetter(c) || unicode.IsDigit(c) || c == '_':
			for i < len(r) && (unicode.IsLetter(r[i]) || unicode.IsDigit(r[i]) || r[i] == '_') {
				i++
			}
			kind = "word"
			if unicode.IsDigit(c) {
				kind = "literal"
			} else if strings.Contains(keywords, " "+strings.ToUpper(string(r[start:i]))+" ") {
				kind = "keyword"
			}
		}
		out = append(out, Token{string(r[start:i]), kind, start, i})
	}
	return out
}

func Code(sql string) []Token {
	var out []Token
	for _, t := range Tokens(sql) {
		if t.Kind != "comment" {
			out = append(out, t)
		}
	}
	return out
}

func TableTitle(sql string) string {
	ts := Code(sql)
	for i, t := range ts {
		if t.Upper() != "FROM" || i+1 == len(ts) {
			continue
		}
		j := i + 1
		if ts[j].Kind != "identifier" && ts[j].Kind != "word" {
			continue
		}
		for j+2 < len(ts) && (ts[j+1].Text == "." || ts[j+1].Text == "-") {
			j += 2
		}
		name := strings.Trim(ts[j].Text, "`")
		return name[strings.LastIndex(name, ".")+1:]
	}
	return ""
}
