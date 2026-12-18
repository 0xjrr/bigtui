package app

import (
	"github.com/0xjrr/bigtui/internal/ui/text"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
)

func (m model) helpView() string {
	modalWidth := max(50, min(90, m.width-4))
	modalHeight := max(12, m.height-4)
	lines := text.WrapLines(m.helpLines(), max(20, modalWidth-6))
	visible := scrollWindow(lines, m.helpScroll, max(1, max(1, modalHeight-6)-1))
	visible = append(visible, "", theme.Bright("Up/Down scroll  ·  Esc/?/q close"))
	return theme.Modal(max(1, modalWidth-2), max(1, modalHeight-2)).Render(lipgloss.JoinVertical(lipgloss.Left, visible...))
}

func (m model) helpLines() []string {
	lines := []string{
		theme.Title("GENERAL"),
		"tab / shift+tab     move focus",
		"left click          focus a panel",
		"mouse wheel         scroll Explorer, Results or table details",
		"F1 / F2             help / rename tab",
		m.binding("f4") + "                  maximize or restore results",
		m.binding("f9") + " / " + m.binding("f10") + "            Explorer / History",
		"drag divider        resize Explorer or History from its inner edge",
		"alt+- / alt+=       shrink or widen the focused side panel",
		"ctrl+left/right     switch query tab",
		"ctrl+shift+tab     switch query tab",
		m.binding("ctrl+n") + "             new query tab",
		m.binding("ctrl+w") + "             close query tab",
		m.binding("ctrl+s") + "             search resources",
		"ctrl+c             quit",
		"q                  quit outside editor",
		"?                  open/close help",
		"",
		theme.Title("EXPLORER"),
		"click              toggle project/dataset or select table/view",
		"click preview      select a value in table details",
		"up/down            select project, dataset, table, or view",
		"left/right         collapse or expand",
		"ctrl+b             set billing project",
		"ctrl+e             insert SELECT * for selected resource",
		m.binding("alt+e") + "              insert SELECT with explicit column names",
		"ctrl+h             show/hide hidden datasets",
		"enter              inspect selected resource",
		"",
		theme.Title("QUERY EDITOR"),
		"click              place cursor in SQL",
		"typing             update autocomplete",
		m.binding("ctrl+r") + "             run full script",
		"shift+arrows       select SQL (also Shift+Home/End)",
		m.binding("f5") + " / " + m.binding("f8") + "            run current statement / selected SQL",
		m.binding("f6") + "                 request job cancellation",
		m.binding("f7") + "                 set maximum bytes billed",
		"ctrl+enter         run query",
		"ctrl+j             run query",
		"enter              insert newline",
		"",
		theme.Title("COMPLETION"),
		"up/down            select suggestion",
		"ctrl+k/ctrl+j      select suggestion",
		"enter              accept suggestion",
		"esc                close suggestions",
		"left/right         close suggestions",
		"",
		theme.Title("RESULTS"),
		m.binding("alt+a") + "              visualize page as a map, bar, line or scatter chart",
		"B / W / 0          basemap / world / fit results",
		"wheel / drag       zoom / pan over the map",
		"Shift+arrows       pan the map",
		"Basemap            Natural Earth · https://www.geoboundaries.org",
		"1–4 / Tab          choose a view / switch fields",
		"left/right / Enter cycle or select columns in Visualize",
		"click / wheel      select a cell / scroll across pages",
		"pgup/pgdown        previous / next result page",
		"up/down            move through rows",
		"left/right         move through columns",
		"",
		theme.Title("RUN HISTORY"),
		"up/down            select run",
		"enter              load selected query",
		"",
		theme.Title("SEARCH"),
		m.binding("ctrl+s") + "             open/close search",
		"up/down            select result",
		"ctrl+k/ctrl+j      select result",
		"enter              select result",
		"esc                close search",
		"",
		theme.Title("RESOURCE INFO"),
		"up/down            scroll one line",
		"pgup/pgdown        scroll one page",
		"enter/esc/q        close info",
		"",
		theme.Title("HELP"),
		"up/down            scroll help",
		"pgup/pgdown        scroll one page",
		"esc/?/q            close help and return to the TUI",
	}

	if m.vim {
		lines = append([]string{theme.Title("VIM · SQL EDITOR"), "Esc enters Normal mode. i / a insert before / after the cursor.", "h j k l move   0 / $ line bounds   x delete   u undo   A append at end", ""}, lines...)
	}
	lines = append(lines, "", theme.Title("COMMAND PALETTE · "+m.label("ctrl+p")))
	for _, a := range m.actions() {
		lines = append(lines, a.key+"  "+a.name)
	}
	return lines
}
