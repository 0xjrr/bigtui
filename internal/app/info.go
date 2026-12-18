package app

import (
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/0xjrr/bigtui/internal/format"
	"github.com/0xjrr/bigtui/internal/project"
	"github.com/0xjrr/bigtui/internal/ui/grid"
	"github.com/0xjrr/bigtui/internal/ui/text"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
)

type previewLine struct {
	row, first int
	widths     []int
}

type infoLayout struct {
	width, height, viewport int
	lines                   []string
	preview                 map[int]previewLine
}

func (m model) infoView() string {
	doc := m.infoLayout()
	visible := scrollWindow(doc.lines, m.infoScroll, doc.viewport)
	visible = append(visible, "", theme.Bright("↑/↓ or wheel scroll  ·  Enter/Esc close"))
	return theme.Modal(doc.width, doc.height).Render(lipgloss.JoinVertical(lipgloss.Left, visible...))
}

func (m *model) infoMouse(point image.Point, delta int) {
	doc := m.infoLayout()
	if !point.In(image.Rect(0, 0, doc.width+2, doc.height+2)) {
		return
	}
	limit := max(0, len(doc.lines)-doc.viewport)
	top := clamp(m.infoScroll, 0, limit)
	if delta != 0 {
		m.infoScroll = clamp(top+delta*wheelRows, 0, limit)
		return
	}
	// The modal has a border and two cells of padding. Preview rows are indented.
	y := point.Y - 3
	if y < 0 || y >= doc.viewport {
		return
	}
	line, ok := doc.preview[top+y]
	if !ok {
		return
	}
	col := grid.ColumnAt(line.widths, point.X-5)
	if col >= 0 {
		m.previewRow, m.previewColumn = line.row, line.first+col
	}
}

func scrollWindow(lines []string, scroll, viewport int) []string {
	start := clamp(scroll, 0, max(0, len(lines)-viewport))
	end := min(len(lines), start+viewport)
	return append([]string{}, lines[start:end]...)
}

func (m model) infoLayout() infoLayout {
	doc := infoLayout{width: max(38, m.width-6), height: max(10, m.height-6)}
	doc.viewport = max(1, doc.height-7)
	title, name, details, child := m.infoContent()
	lines := []string{theme.Title(title), "", theme.Strong(name), ""}
	for _, detail := range details {
		lines = append(lines, theme.Dim(detail))
	}
	doc.lines = lines
	if m.width > 0 {
		doc.lines = text.WrapLines(lines, doc.width-6)
	}
	if child == nil || !child.DetailsLoaded || len(child.Columns) == 0 {
		return doc
	}
	doc.lines = append(doc.lines, "", theme.Dim("Preview"))
	doc.preview = make(map[int]previewLine)
	// Keep each cell intact on narrow terminals by wrapping at column boundaries.
	widths := grid.PreviewWidths(child.Columns, child.Preview)
	for first := 0; first < len(widths); {
		end := first + 1
		for space := doc.width - 6 - widths[first]; end < len(widths) && widths[end]+2 <= space; end++ {
			space -= widths[end] + 2
		}
		group := widths[first:end]
		doc.lines = append(doc.lines, theme.Dim("  "+grid.Row(child.Columns[first:end], group)), theme.Dim("  "+grid.Separator(group)))
		for row, values := range child.Preview {
			cells := grid.Window(values, first, end)
			for j, v := range cells {
				cell := grid.Cell(v, group[j])
				if row == m.previewRow && first+j == m.previewColumn {
					cells[j] = lipgloss.NewStyle().Foreground(theme.Current.Accent).Bold(true).Reverse(true).Render(cell)
				} else {
					cells[j] = theme.Dim(cell)
				}
			}
			doc.preview[len(doc.lines)] = previewLine{row, first, group}
			doc.lines = append(doc.lines, "  "+strings.Join(cells, "  "))
		}
		first = end
	}
	return doc
}

func (m model) infoContent() (string, string, []string, *project.Resource) {
	item := m.projects[m.active]
	if !m.datasetExists(m.active, m.selectedDataset) {
		name := item.Name
		if name == "" {
			name = item.ID
		}
		return "PROJECT", name, []string{"Project ID  " + item.ID}, nil
	}
	dataset := item.Resources[m.selectedDataset]
	if m.selectedChild < 0 || m.selectedChild >= len(dataset.Children) {
		return "DATASET", dataset.Name, []string{"Project  " + item.ID, fmt.Sprintf("Children  %d tables/views", len(dataset.Children))}, nil
	}
	child := dataset.Children[m.selectedChild]
	return strings.ToUpper(child.Kind), child.Name, m.childInfoLines(item.ID, dataset.Name, child), &child
}

func (m model) childInfoLines(projectID, datasetName string, child project.Resource) []string {
	details := []string{"Project  " + projectID, "Dataset  " + datasetName, "Type     " + child.Kind}
	if !child.DetailsLoaded {
		return append(details, "Details  Loading...")
	}
	if len(child.Schema) > 0 {
		details = append(details, "", "Schema")
		for _, f := range child.Schema {
			details = append(details, fmt.Sprintf("  %s  %s  %s  %s", f.Name, f.Type, f.Mode, f.Description))
		}
	}
	details = append(details, resourceInfoLines(child)...)
	details = append(details, m.viewQueryLines(child)...)
	details = append(details, externalSourceLines(child)...)
	return details
}

func (m model) viewQueryLines(child project.Resource) []string {
	if len(child.ViewQuery) == 0 {
		return nil
	}
	lines := []string{"", "Query"}
	for _, line := range text.Wrap(child.ViewQuery, max(20, m.width-10)) {
		lines = append(lines, "  "+line)
	}
	return lines
}

func externalSourceLines(child project.Resource) []string {
	if len(child.ExternalSource) == 0 {
		return nil
	}
	lines := []string{"", "External source"}
	for _, source := range child.ExternalSource {
		lines = append(lines, "  "+text.Truncate(source, 58))
	}
	return lines
}

func resourceInfoLines(resource project.Resource) []string {
	lines := []string{"", "Table info"}
	if resource.ID != "" {
		lines = append(lines, "  Table ID       "+resource.ID)
	}
	if !resource.Created.IsZero() {
		lines = append(lines, "  Created        "+resource.Created.Format(time.RFC3339))
	}
	if !resource.Modified.IsZero() {
		lines = append(lines, "  Last modified  "+resource.Modified.Format(time.RFC3339))
	}
	lines = append(lines, "  Expiration     "+expirationLabel(resource.Expiration))
	if resource.Location != "" {
		lines = append(lines, "  Data location  "+resource.Location)
	}
	lines = append(lines, fmt.Sprintf("  Legacy SQL     %t", resource.LegacySQL))
	if resource.Description != "" {
		lines = append(lines, "  Description    "+resource.Description)
	}
	if len(resource.Labels) > 0 {
		lines = append(lines, "  Labels         "+format.Labels(resource.Labels))
	}
	lines = append(lines, storageInfoLines(resource)...)
	lines = append(lines, partitioningLines(resource)...)
	lines = append(lines, clusteringLines(resource)...)
	return lines
}

func storageInfoLines(resource project.Resource) []string {
	if resource.Kind != "table" && resource.Kind != "external" {
		return nil
	}
	return []string{
		"",
		"Storage info",
		fmt.Sprintf("  Number of rows          %d", resource.NumRows),
		"  Total logical bytes     " + format.Bytes(resource.NumBytes),
		"  Long term logical bytes " + format.Bytes(resource.LongTermBytes),
	}
}

func partitioningLines(resource project.Resource) []string {
	if resource.PartitionType == "" && resource.PartitionField == "" {
		return nil
	}
	lines := []string{"", "Partitioning"}
	if resource.PartitionType != "" {
		lines = append(lines, "  Type             "+resource.PartitionType)
	}
	if resource.PartitionField != "" {
		lines = append(lines, "  Field            "+resource.PartitionField)
	}
	if resource.PartitionExpiration > 0 {
		lines = append(lines, "  Partition expiry "+resource.PartitionExpiration.String())
	}
	return append(lines, fmt.Sprintf("  Require filter   %t", resource.RequirePartitionFilter))
}

func clusteringLines(resource project.Resource) []string {
	if len(resource.Clustering) == 0 {
		return nil
	}
	return []string{"", "Clustering", "  Fields           " + strings.Join(resource.Clustering, ", ")}
}

func expirationLabel(expiration time.Time) string {
	if expiration.IsZero() {
		return "NEVER"
	}
	return expiration.Format(time.RFC3339)
}
