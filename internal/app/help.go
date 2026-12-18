package app

import (
	"github.com/0xjrr/bigtui/internal/ui/text"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
)

func (m model) helpView() string {
	modalWidth := max(50, min(90, m.width-4))
	modalHeight := max(12, m.height-4)
	lines := text.WrapLines(helpLines(), max(20, modalWidth-6))
	visible := scrollWindow(lines, m.helpScroll, max(1, max(1, modalHeight-6)-1))
	visible = append(visible, "", theme.Bright("Up/Down scroll  ·  Esc/?/q close"))
	return theme.Modal(max(1, modalWidth-2), max(1, modalHeight-2)).Render(lipgloss.JoinVertical(lipgloss.Left, visible...))
}

func helpLines() []string {
	lines := []string{
		theme.Title("GENERAL"),
		"tab / shift+tab     move focus",
		"left click          focus a panel",
		"mouse wheel         scroll Explorer, Results or table details",
		"F1 / F2             help / rename tab",
		"F4                  maximize or restore results",
		"F9 / F10            Explorer / History",
		"alt+- / alt+=       resize focused side panel",
		"ctrl+left/right     switch query tab",
		"ctrl+shift+tab     switch query tab",
		"ctrl+n             new query tab",
		"ctrl+w             close query tab",
		"ctrl+s             search resources",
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
		"alt+e              insert SELECT with explicit column names",
		"ctrl+h             show/hide hidden datasets",
		"enter              inspect selected resource",
		"",
		theme.Title("QUERY EDITOR"),
		"click              place cursor in SQL",
		"typing             update autocomplete",
		"ctrl+r             run full script",
		"shift+arrows       select SQL (also Shift+Home/End)",
		"F5 / F8            run current statement / selected SQL",
		"F6                 request job cancellation",
		"F7                 set maximum bytes billed",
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
		"ctrl+s             open/close search",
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

	lines = append(lines, "", theme.Title("COMMAND PALETTE · CTRL+P"))
	for _, a := range actions() {
		lines = append(lines, a.key+"  "+a.name)
	}
	return lines
}
