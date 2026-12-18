package app

import (
	"context"
	"os"
	"time"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/completion"
	"github.com/0xjrr/bigtui/internal/naming"
	"github.com/0xjrr/bigtui/internal/project"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type focus int

const (
	focusProjects focus = iota
	focusEditor
	focusResults
	focusHistory
	focusCount
)

type runRecord struct {
	project, jobID, mode string
	duration             time.Duration
	stats                bigquery.Stats
	line, col, offset    int
	sql                  string
	started              time.Time
	status               string
	rows                 uint64
}

type queryTab struct {
	deferEstimate bool
	pinned        bool
	path          string
	resultTools
	job                bigquery.Job
	cancelling, paging bool
	firstPageFailed    bool
	id                 int
	validation         string
	analysisSQL        string
	revision           uint64
	cancelAnalysis     context.CancelFunc
	title              string
	renamed            bool
	editor             editor
	resultWidth        int
	resultHeight       int
	columnWidths       []int
	history            []runRecord
	historyCursor      int
	result             bigquery.Result
	resultTop          int
	resultLeft         int
	resultRow          int
	resultColumn       int
}

type searchResult struct {
	projectIndex int
	datasetIndex int
	childIndex   int
	kind         string
	name         string
	project      string
	projectID    string
	dataset      string
}

type projectRow struct {
	project, dataset, child int
	text                    string
	selected                bool
}

type model struct {
	viz          *visualization
	recovery     *recovery
	sessionError string
	drag         *sideDrag
	settings     EditorSettings
	bindings     map[string]string
	vim, normal  bool
	schemas      map[string][]string
	workspaceData
	picker       picker
	storageError string
	task         backgroundTask
	inspector    string
	pageSize     int
	maxBytes     int64
	panels
	write              writeConfirmation
	prompt             string
	input              textinput.Model
	submit             func(*model, string) tea.Cmd
	client             bigquery.Client
	loader             project.CatalogLoader
	projects           []project.Project
	active             int
	billingProject     int
	focus              focus
	tabs               []queryTab
	activeTab          int
	status             string
	lastTabID          int
	width              int
	height             int
	showHelp           bool
	helpScroll         int
	expanded           []bool
	selectedDataset    int
	selectedChild      int
	expandedDataset    map[string]bool
	showInfo           bool
	infoScroll         int
	previewRow         int
	previewColumn      int
	searchOpen         bool
	searchInput        textinput.Model
	searchResults      []searchResult
	searchCursor       int
	resourceLoading    bool
	projectLoading     map[int]bool
	datasetLoading     map[string]bool
	datasetsLoaded     map[int]bool
	tablesLoaded       map[string]bool
	projectScroll      int
	showHiddenDatasets bool
	completionOpen     bool
	completionItems    []completion.Item
	completionCursor   int
}

func New(client bigquery.Client) *tea.Program {
	return NewWithProjects(client, nil)
}

func NewWithMock(client bigquery.Client, mock bool) *tea.Program {
	if mock {
		return NewWithProjects(client, project.MockProjects())
	}
	return NewWithProjects(client, nil)
}

func NewWithProjects(client bigquery.Client, projects []project.Project) *tea.Program {
	return NewWithProjectsAndLoader(client, projects, nil)
}

func NewWithLoader(client bigquery.Client, loader project.CatalogLoader) *tea.Program {
	return NewWithProjectsAndLoader(client, nil, loader)
}

func NewWithProjectsAndLoader(client bigquery.Client, projects []project.Project, loader project.CatalogLoader) *tea.Program {
	return NewProgram(client, projects, loader, Options{PageSize: 100})
}

func NewProgram(client bigquery.Client, projects []project.Project, loader project.CatalogLoader, opts Options) *tea.Program {
	m := initialModelWithProjectsAndLoader(client, projects, loader)
	m.configure(opts)
	return tea.NewProgram(m,
		tea.WithAltScreen(), tea.WithMouseCellMotion())
}

func initialModel(client bigquery.Client) model {
	return initialModelWithMock(client, mockDataRequested())
}

func initialModelWithMock(client bigquery.Client, mock bool) model {
	projects := []project.Project{}
	if mock || mockDataRequested() {
		projects = project.MockProjects()
	}
	return initialModelWithProjects(client, projects)
}

func initialModelWithProjects(client bigquery.Client, projects []project.Project) model {
	return initialModelWithProjectsAndLoader(client, projects, nil)
}

func initialModelWithProjectsAndLoader(client bigquery.Client, projects []project.Project, loader project.CatalogLoader) model {
	tab := newQueryTab(naming.RandomCity(), "")
	tab.editor.Focus()
	return model{
		client:          client,
		pageSize:        100,
		settings:        DefaultOptions().Editor,
		previewRow:      -1,
		loader:          loader,
		projects:        projects,
		focus:           focusEditor,
		tabs:            []queryTab{tab},
		status:          initialStatus(loader, projects),
		expanded:        make([]bool, len(projects)),
		selectedDataset: -1,
		selectedChild:   -1,
		expandedDataset: map[string]bool{},
		projectLoading:  map[int]bool{},
		datasetLoading:  map[string]bool{},
		datasetsLoaded:  map[int]bool{},
		tablesLoaded:    map[string]bool{},
		searchInput:     newSearchInput(),
	}
}

func (m model) Init() tea.Cmd {
	if m.catalogPending() {
		return m.loadProjects()
	}
	return nil
}

func (m model) catalogPending() bool {
	return m.loader != nil && len(m.projects) == 0
}

func (m *model) activeQueryTab() *queryTab {
	return &m.tabs[m.activeTab]
}

func (m *model) applyFocus() {
	m.closeCompletion()
	for index := range m.tabs {
		m.tabs[index].editor.Blur()
	}
	if m.focus == focusEditor {
		m.tabs[m.activeTab].editor.Focus()
	}
}

func (m model) billingProjectID() string {
	if m.billingProject >= 0 && m.billingProject < len(m.projects) {
		return m.projects[m.billingProject].ID
	}
	if m.initialProject != "" {
		return ""
	}
	return m.projectIDAt(m.active)
}

func (m model) projectIDAt(index int) string {
	if index < 0 || index >= len(m.projects) {
		return ""
	}
	return m.projects[index].ID
}

func (m model) pageStep() int {
	return max(1, m.height/2)
}

func mockDataRequested() bool {
	return os.Getenv("BIGTUI_MOCK_DATA") == "1"
}

func initialStatus(loader project.CatalogLoader, projects []project.Project) string {
	if loader != nil && len(projects) == 0 {
		return "Loading projects..."
	}
	return "Ready. Ctrl+R runs the query."
}

func newSearchInput() textinput.Model {
	input := textinput.New()
	input.Placeholder = "Search projects, datasets, tables, and views..."
	input.CharLimit = 120
	return input
}
