package completion

import (
	"sort"
	"strings"

	"github.com/0xjrr/bigtui/internal/project"
	"github.com/0xjrr/bigtui/internal/sqlparse"
)

type Scope struct {
	Items      []Item
	Exclusive  bool
	HasSources bool
	Missing    []string
}

type token = sqlparse.Token

func ident(t token) string { return strings.Trim(t.Text, "`") }

func closing(ts []token, open int) int {
	level := 0
	for i := open; i < len(ts); i++ {
		switch ts[i].Text {
		case "(":
			level++
		case ")":
			level--
			if level == 0 {
				return i
			}
		}
	}
	return len(ts)
}

func projection(ts []token) []string {
	var cols []string
	for i := 0; i < len(ts); i++ {
		if ts[i].Upper() != "SELECT" {
			continue
		}
		for j := i + 1; j <= len(ts); j++ {
			if j < len(ts) && ts[j].Text == "(" {
				j = closing(ts, j)
				continue
			}
			if j == len(ts) || ts[j].Text == "," || ts[j].Upper() == "FROM" {
				t := ts[j-1]
				if t.Kind == "word" || t.Kind == "identifier" || t.Kind == "keyword" {
					cols = append(cols, ident(t))
				}
				if j == len(ts) || ts[j].Upper() == "FROM" {
					break
				}
			}
		}
		break
	}
	return cols
}

func resolve(catalog []project.Project, cache map[string][]string, projectID, path string) ([]string, string) {
	parts := strings.Split(path, ".")
	if len(parts) == 2 {
		path = projectID + "." + path
	}
	if columns, ok := cache[path]; ok {
		return columns, ""
	}
	for _, p := range catalog {
		for _, d := range p.Resources {
			for _, t := range d.Children {
				if strings.EqualFold(p.ID+"."+d.Name+"."+t.Name, path) || len(parts) == 1 && p.ID == projectID && strings.EqualFold(t.Name, path) {
					if len(t.Columns) > 0 || t.DetailsLoaded {
						return t.Columns, ""
					}
					return nil, p.ID + "." + d.Name + "." + t.Name
				}
			}
		}
	}
	if len(strings.Split(path, ".")) == 3 {
		return nil, path
	}
	return nil, ""
}

func sourceName(ts []token, j int) (string, int) {
	path := ident(ts[j])
	for j+2 < len(ts) && (ts[j+1].Text == "." || ts[j+1].Text == "-") {
		path += ts[j+1].Text + ident(ts[j+2])
		j += 2
	}
	return path, j
}

// LocalScope considers only the current statement and its enclosing query
// blocks. A subquery's aliases never escape into its parent.
func LocalScope(req Request, catalog []project.Project, cache map[string][]string) Scope {
	var scope Scope
	a, b := sqlparse.Statement(req.SQL, req.Cursor)
	sql := string([]rune(req.SQL)[a:b])
	cursor := req.Cursor - a
	for _, t := range sqlparse.Tokens(sql) {
		if t.Start < cursor && cursor <= t.End && (t.Kind == "comment" || t.Kind == "literal") {
			scope.Exclusive = true
			return scope
		}
	}
	ts := sqlparse.Code(sql)
	parts := ReferenceParts(req.SQL, req.Cursor)
	prefix := strings.ToLower(WordPrefix(req.SQL, req.Cursor))
	qualifier := ""
	if len(parts) == 2 {
		qualifier = strings.ToLower(parts[0])
	}
	ctes := map[string][]string{}
	aliases := map[string][]string{}
	for len(ts) > 0 {
		var inner []token
		for i := 0; i < len(ts); i++ {
			if ts[i].Upper() == "UNION" || ts[i].Upper() == "INTERSECT" || ts[i].Upper() == "EXCEPT" && i+1 < len(ts) && ts[i+1].Text != "(" {
				if ts[i].Start > cursor {
					break
				}
				aliases = map[string][]string{}
				scope.Missing = nil
				continue
			}
			if ts[i].Text == "(" {
				end := closing(ts, i)
				block := ts[i+1 : end]
				if ts[i].End <= cursor && (end == len(ts) || ts[end].Start >= cursor) && len(block) > 0 && (block[0].Upper() == "SELECT" || block[0].Upper() == "WITH") {
					inner = block
					break
				}
				if i >= 2 && ts[i-1].Upper() == "AS" && end < len(ts) && ts[end].End <= cursor {
					cols := projection(block)
					if len(block) >= 4 && block[0].Upper() == "SELECT" && block[1].Text == "*" && block[2].Upper() == "FROM" {
						source, _ := sourceName(block, 3)
						var missing string
						cols, missing = resolve(catalog, cache, req.Project, source)
						if missing != "" {
							scope.Missing = append(scope.Missing, missing)
						}
					}
					ctes[strings.ToLower(ident(ts[i-2]))] = cols
				}
				i = end
				continue
			}
			if (ts[i].Upper() != "FROM" && ts[i].Upper() != "JOIN") || i+1 >= len(ts) || ts[i+1].Text == "(" {
				continue
			}
			path, j := sourceName(ts, i+1)
			if j+1 < len(ts) && ts[j+1].Text == "." && ts[j+1].End == cursor {
				continue
			}
			if ts[i].End <= cursor && cursor <= ts[j].End {
				continue
			}
			name := path[strings.LastIndex(path, ".")+1:]
			if j+1 < len(ts) && ts[j+1].Upper() == "AS" {
				j++
			}
			if j+1 < len(ts) && (ts[j+1].Kind == "word" || ts[j+1].Kind == "identifier") {
				name = ident(ts[j+1])
			}
			cols, ok := ctes[strings.ToLower(path)]
			if !ok {
				var missing string
				cols, missing = resolve(catalog, cache, req.Project, path)
				if missing != "" && (qualifier == "" || strings.EqualFold(name, qualifier)) {
					scope.Missing = append(scope.Missing, missing)
				}
			}
			aliases[strings.ToLower(name)] = cols
		}
		ts = inner
	}
	scope.HasSources = len(aliases) > 0
	add := func(label, detail string) {
		if strings.HasPrefix(strings.ToLower(label), prefix) {
			scope.Items = append(scope.Items, Item{Label: label, Detail: detail, InsertText: label})
		}
	}
	if qualifier != "" {
		if cols, ok := aliases[qualifier]; ok {
			scope.Exclusive = true
			for _, col := range cols {
				add(col, "column · "+qualifier)
			}
		}
	} else if len(parts) <= 1 && prefix != "" {
		for name := range ctes {
			add(name, "CTE")
		}
		if !IsResourceContext(req.SQL, req.Cursor) {
			for name, cols := range aliases {
				add(name, "source")
				for _, col := range cols {
					add(col, "column · "+name)
				}
			}
		}
	}
	sort.SliceStable(scope.Items, func(i, j int) bool { return scope.Items[i].Label < scope.Items[j].Label })
	return scope
}
