package tui

import (
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/niklas-heer/tdx/internal/config"
	"github.com/niklas-heer/tdx/internal/editor"
	"github.com/niklas-heer/tdx/internal/markdown"
	"github.com/niklas-heer/tdx/internal/util"
)

// StyleFuncsType holds style functions for rendering
type StyleFuncsType struct {
	Magenta func(string) string
	Cyan    func(string) string
	Dim     func(string) string
	Green   func(string) string
	Yellow  func(string) string
	Code    func(string) string

	// Style functions for tags, priorities, and due dates
	Tag            func(string) string
	PriorityHigh   func(string) string
	PriorityMedium func(string) string
	PriorityLow    func(string) string
	DueUrgent      func(string) string
	DueSoon        func(string) string
	DueFuture      func(string) string
}

// VersionInfo holds metadata for a single stored version — adapter type that keeps
// the tui package import-free of the versioning package.
type VersionInfo struct {
	ID        int64
	CreatedAt time.Time
}

// ConfigType holds display configuration
type ConfigType struct {
	Views            config.ViewStore
	ViewsRestore     bool
	Clipboard        util.Clipboard
	Recent           config.RecentStore
	Store            markdown.Store
	AvailableThemes  []string
	CurrentThemeName string
	ThemeApplyFunc   func(string) *StyleFuncsType
	ThemeSaveFunc    func(string) error
	Display          struct {
		CheckSymbol  string
		SelectMarker string
		MaxVisible   int
	}
	Defaults struct {
		WordWrap     bool
		FilterDone   bool
		ShowHeadings bool
		ReadOnly     bool
	}
	// Flags marks the settings given on the command line. They outrank a
	// file's frontmatter, which outranks Defaults.
	Flags FlagOverrides

	// Optional versioning functions injected by cmd/tdx/main.go.
	// When nil, versioning functionality is disabled.
	ListVersionsFunc func(filePath string) ([]VersionInfo, error)
	ReadVersionFunc  func(filePath string, id int64) (string, error)
}

// Runtime owns the dependencies used to open a TUI session.
type Runtime struct {
	Config  *ConfigType
	Styles  *StyleFuncsType
	Version string
}

// FlagOverrides holds the settings given on the command line. Each file
// opens with them, over its frontmatter.
type FlagOverrides struct {
	ReadOnly     bool // -r, --read-only, --manual-save
	ShowHeadings bool // --show-headings
	MaxVisible   *int // -m, --max-visible; nil when not given
}

func (m *Model) applyFlagOverrides() {
	flags := m.Config().Flags
	if flags.ReadOnly {
		m.ReadOnly = true
	}
	if flags.ShowHeadings {
		m.ShowHeadings = true
	}
	if flags.MaxVisible != nil {
		m.MaxVisibleOverride = *flags.MaxVisible
	}
}

// Model holds the TUI application state
type Model struct {
	ViewMode        string
	ViewNames       []string
	ViewCursor      int
	ViewConfirm     bool
	ActiveView      string
	activeViewState *config.SavedView
	SectionsMode    bool
	SectionCursor   int
	SectionFocus    int // One-based heading index; zero means all sections.
	FoldedSections  map[int]bool
	HeadingInput    string

	FilePath            string
	FileModel           markdown.FileModel
	SelectedIndex       int
	SavedCursorIndex    int // Saved cursor position for move mode cancel
	InputMode           bool
	InsertAfterCursor   bool // true = insert after cursor (n), false = append to end (N)
	EditMode            bool
	MoveMode            bool
	HelpMode            bool
	SearchMode          bool
	CommandMode         bool
	RecentFilesMode     bool
	MaxVisibleInputMode bool
	SearchResults       []int
	SearchCursor        int
	InputBuffer         string
	CursorPos           int
	NumberBuffer        string
	history             editor.History

	CopyFeedback bool
	Err          error
	piped        bool // Input comes from ProcessPipedInput, not a terminal.
	quitArmedAt  time.Time

	// Command palette state
	Commands           []Command
	FilteredCmds       []int
	CommandCursor      int
	ReadOnly           bool
	FilterDone         bool
	WordWrap           bool
	TermWidth          int
	TermHeight         int
	waitForSize        bool
	HideLineNumbers    bool
	MaxVisibleOverride int
	ShowHeadings       bool

	// Tag filtering state
	FilterMode      bool     // Whether we're in tag filter mode
	FilteredTags    []string // Currently active tag filters
	AvailableTags   []string // All unique tags from todos
	TagFilterCursor int      // Cursor position in tag filter list

	// Priority filtering state
	PriorityFilterMode   bool  // Whether we're in priority filter mode
	FilteredPriorities   []int // Currently active priority filters (e.g., [1, 2] means show only p1 and p2)
	AvailablePriorities  []int // All unique priorities from todos
	PriorityFilterCursor int   // Cursor position in priority filter list

	// Due date filtering state
	DueFilterMode   bool   // Whether we're in due date filter mode
	FilteredDueDate string // Currently active due date filter: "", "overdue", "today", "week", "all"
	DueFilterCursor int    // Cursor position in due filter list

	// Recent files state
	RecentFiles       []config.RecentFile // List of recent files
	RecentFilesCursor int                 // Cursor position in recent files list
	RecentFilesSearch string              // Search filter for recent files

	// Theme picker state
	ThemeMode        bool                                   // Whether we're in theme picker mode
	AvailableThemes  []string                               // List of available theme names
	ThemeCursor      int                                    // Cursor position in theme list
	CurrentThemeName string                                 // Name of the currently applied theme
	OriginalStyles   *StyleFuncsType                        // Saved styles before entering theme mode (for cancel)
	ThemeApplyFunc   func(themeName string) *StyleFuncsType // Function to apply a theme and return new style funcs
	ThemeSaveFunc    func(themeName string) error           // Function to save theme to config

	// Version browser state
	VersionsMode        bool          // Whether the version browser modal is active
	VersionsConfirmMode bool          // Whether the restore confirmation prompt is shown
	VersionsCursor      int           // Selected row index in the version list
	VersionsDiffScroll  int           // Scroll offset for the diff pane
	VersionsList        []VersionInfo // Versions for the currently open file

	// Conflict state retains both candidates until the user explicitly resolves it.
	ConflictDiffMode     bool
	ConflictDiffScroll   int
	ConflictPending      bool
	ConflictLocalContent string
	ConflictDiskContent  string

	// Cached headings for performance (avoid re-extraction on every render)
	cachedHeadings []markdown.Heading
	headingsDirty  bool

	// Search debouncing
	searchPending bool // Whether a search update is pending

	// Vim-style multi-key sequence tracking
	gPressed bool // Whether 'g' was pressed (for gg sequence)

	// Document tree for predictable movement and deletion
	documentTree *DocumentTree
	treeDirty    bool // Whether the tree needs rebuilding

	// Injected dependencies (previously global)
	config     *ConfigType
	styles     *StyleFuncsType
	appVersion string
}

// ClearCopyFeedbackMsg is sent to clear copy feedback after a delay
type ClearCopyFeedbackMsg struct{}

// SearchDebounceMsg is sent after debounce delay to trigger search update
type SearchDebounceMsg struct{}

// CommandDebounceMsg is sent after debounce delay to trigger command filter update
type CommandDebounceMsg struct{}

// New creates a new TUI model with injected dependencies
func New(filePath string, fm *markdown.FileModel, readOnly bool, showHeadings bool, maxVisible int, config *ConfigType, styles *StyleFuncsType, version string) Model {
	if config == nil {
		config = defaultConfig()
	}
	configCopy := *config
	configCopy.AvailableThemes = append([]string(nil), config.AvailableThemes...)
	config = &configCopy
	if styles == nil {
		styles = defaultStyles()
	}
	stylesCopy := *styles
	styles = &stylesCopy
	// Extract all available tags and priorities from todos
	availableTags := markdown.GetAllTags(fm.Todos)
	availablePriorities := markdown.GetAllPriorities(fm.Todos)

	m := Model{
		FilePath:            filePath,
		FileModel:           *fm,
		SelectedIndex:       0,
		Commands:            InitCommands(config),
		ReadOnly:            readOnly,
		ShowHeadings:        showHeadings,
		MaxVisibleOverride:  maxVisible,
		AvailableTags:       availableTags,
		FilteredTags:        []string{},
		AvailablePriorities: availablePriorities,
		FilteredPriorities:  []int{},
		WordWrap:            true,  // Default to true for better UX
		headingsDirty:       true,  // Force initial cache population
		searchPending:       false, // No pending search on init
		treeDirty:           true,  // Force initial tree build
		config:              config,
		styles:              styles,
		appVersion:          version,
		// Theme picker state from instance configuration
		AvailableThemes:  append([]string(nil), config.AvailableThemes...),
		CurrentThemeName: config.CurrentThemeName,
		ThemeApplyFunc:   config.ThemeApplyFunc,
		ThemeSaveFunc:    config.ThemeSaveFunc,
	}

	m.FilterDone = config.Defaults.FilterDone
	m.WordWrap = config.Defaults.WordWrap
	m.applyFileMetadata()
	m.restoreSavedView()

	// Position cursor on first visible item if filters are active
	if m.hasActiveFilters() || m.ShowHeadings {
		tree := m.GetDocumentTree()
		// Find the first visible todo node
		for _, node := range tree.Flat {
			if node.Type == DocNodeTodo && node.Visible {
				if m.SelectedIndex != node.TodoIndex {
					m.SelectedIndex = node.TodoIndex
					// Invalidate tree since we changed SelectedIndex after building it
					// This ensures the tree's Selected index will be correct on next access
					m.InvalidateDocumentTree()
				}
				break
			}
		}
	}

	return m
}

func (m *Model) applyFileMetadata() {
	defer m.applyFlagOverrides()
	metadata := m.FileModel.Metadata
	if metadata == nil {
		return
	}
	if metadata.FilterDone != nil {
		m.FilterDone = *metadata.FilterDone
	}
	if metadata.WordWrap != nil {
		m.WordWrap = *metadata.WordWrap
	}
	if metadata.ShowHeadings != nil {
		m.ShowHeadings = *metadata.ShowHeadings
	}
	if metadata.ReadOnly != nil {
		m.ReadOnly = *metadata.ReadOnly
	}
	if metadata.MaxVisible != nil {
		m.MaxVisibleOverride = *metadata.MaxVisible
	}
}

// Config returns the model's configuration (for backward compatibility during transition)
func (m *Model) Config() *ConfigType {
	if m.config != nil {
		return m.config
	}
	return defaultConfig()
}

// Styles returns the model's style functions (for backward compatibility during transition)
func (m *Model) Styles() *StyleFuncsType {
	if m.styles != nil {
		return m.styles
	}
	return defaultStyles()
}

// Version returns the app version string
func (m *Model) Version() string {
	if m.appVersion != "" {
		return m.appVersion
	}
	return "dev"
}

// Init initializes the TUI
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		watchFileChanges(), // Start watching for file changes
	)
}

// watchFileChanges returns a command that checks for file changes periodically
func watchFileChanges() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return FileChangedMsg{}
	})
}

// GetHeadings returns cached headings, refreshing if dirty
func (m *Model) GetHeadings() []markdown.Heading {
	if m.headingsDirty {
		m.cachedHeadings = m.FileModel.GetHeadings()
		m.headingsDirty = false
	}
	return m.cachedHeadings
}

// InvalidateHeadingsCache marks the headings cache as needing refresh
func (m *Model) InvalidateHeadingsCache() {
	m.headingsDirty = true
	m.treeDirty = true // Headings affect visible tree
}

// GetDocumentTree returns the document tree, rebuilding if necessary
func (m *Model) GetDocumentTree() *DocumentTree {
	if m.treeDirty || m.documentTree == nil {
		m.documentTree = m.BuildDocumentTree()
		m.treeDirty = false
	}
	// SelectedIndex is the cursor. A tree built before the cursor moved must not
	// send the next edit to the task that was selected then.
	if node := m.documentTree.GetSelectedNode(); node == nil || node.TodoIndex != m.SelectedIndex {
		if at := m.documentTree.findNodeByTodoIndex(m.SelectedIndex); at >= 0 {
			m.documentTree.Selected = at
		}
	}
	return m.documentTree
}

// InvalidateDocumentTree marks the document tree as needing rebuild
func (m *Model) InvalidateDocumentTree() {
	m.treeDirty = true
}

// RefreshAvailableTags updates AvailableTags from the current todos and cleans up
// FilteredTags to remove any tags that no longer exist. It also refreshes the
// priority picker and removes priority filters absent from the document.
func (m *Model) RefreshAvailableTags() {
	m.AvailablePriorities = markdown.GetAllPriorities(m.FileModel.Todos)
	m.FilteredPriorities = slices.DeleteFunc(m.FilteredPriorities, func(p int) bool { return !slices.Contains(m.AvailablePriorities, p) })
	m.AvailableTags = markdown.GetAllTags(m.FileModel.Todos)

	// Clean up FilteredTags - remove any tags that no longer exist
	if len(m.FilteredTags) > 0 {
		validTags := make([]string, 0, len(m.FilteredTags))
		tagSet := make(map[string]bool)
		for _, tag := range m.AvailableTags {
			tagSet[tag] = true
		}
		for _, tag := range m.FilteredTags {
			if tagSet[tag] {
				validTags = append(validTags, tag)
			}
		}
		m.FilteredTags = validTags
	}
}

// searchDebounceCmd returns a command that triggers search update after a delay
func searchDebounceCmd() tea.Cmd {
	return tea.Tick(50*time.Millisecond, func(t time.Time) tea.Msg {
		return SearchDebounceMsg{}
	})
}

// commandDebounceCmd returns a command that triggers command filter update after a delay
func commandDebounceCmd() tea.Cmd {
	return tea.Tick(50*time.Millisecond, func(t time.Time) tea.Msg {
		return CommandDebounceMsg{}
	})
}

func defaultConfig() *ConfigType {
	cfg := &ConfigType{}
	cfg.Display.CheckSymbol = "x"
	cfg.Display.SelectMarker = "➜"
	cfg.Display.MaxVisible = 10
	cfg.Defaults.WordWrap = true
	return cfg
}

func defaultStyles() *StyleFuncsType {
	plain := func(s string) string { return s }
	return &StyleFuncsType{Magenta: plain, Cyan: plain, Dim: plain, Green: plain, Yellow: plain, Code: plain, Tag: plain, PriorityHigh: plain, PriorityMedium: plain, PriorityLow: plain, DueUrgent: plain, DueSoon: plain, DueFuture: plain}
}
