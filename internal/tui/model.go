package tui

import (
	"context"
	"errors"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sqlmagic/internal/config"
	"sqlmagic/internal/lsp"
)

type State int

const (
	StatePick State = iota
	StateEdit
	StateDone
	StateCancelled
)

type Model struct {
	State        State
	Connections  []string
	Cursor       int
	SelectedConn string
	Editor       Editor
	SQL          string
	Err          error
	TermWidth    int
	TermHeight   int
	SqlsConfigs  map[string]config.Sqls
	LSPClient    *lsp.Client
	Diagnostics  []lsp.Diagnostic
	Completions  []lsp.CompletionItem
	CompletionIx int
	ShowComps    bool
}

type lspStartedMsg struct {
	client *lsp.Client
	err    error
}

type lspDiagnosticsMsg struct {
	diagnostics []lsp.Diagnostic
}

type lspCompletionsMsg struct {
	items []lsp.CompletionItem
	err   error
}

func NewModel(connections []string, preselected string, sqls map[string]config.Sqls) Model {
	editor := NewEditor()
	model := Model{
		Connections: connections,
		Editor:      editor,
		SqlsConfigs: sqls,
	}

	if preselected != "" {
		model.SelectedConn = preselected
		model.State = StateEdit
		return model
	}

	if len(connections) == 1 {
		model.SelectedConn = connections[0]
		model.State = StateEdit
		return model
	}

	model.State = StatePick
	return model
}

func (m Model) Init() tea.Cmd {
	if m.State == StateEdit {
		return m.startLSPCmd()
	}
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.TermWidth = size.Width
		m.TermHeight = size.Height
		width, height := m.popupSizeContent()
		m.Editor.SetSize(width, height)
		return m, nil
	}

	switch typed := msg.(type) {
	case lspStartedMsg:
		if typed.err != nil {
			m.Err = typed.err
			return m, nil
		}
		m.LSPClient = typed.client
		return m, m.listenDiagnosticsCmd()
	case lspDiagnosticsMsg:
		m.Diagnostics = typed.diagnostics
		return m, m.listenDiagnosticsCmd()
	case lspCompletionsMsg:
		if typed.err != nil {
			m.Err = typed.err
			return m, nil
		}
		m.Completions = typed.items
		m.CompletionIx = 0
		m.ShowComps = len(typed.items) > 0
		return m, nil
	}

	switch m.State {
	case StatePick:
		return m.updatePick(msg)
	case StateEdit:
		return m.updateEdit(msg)
	default:
		return m, nil
	}
}

func (m Model) updatePick(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "up", "k":
		if m.Cursor > 0 {
			m.Cursor--
		}
	case "down", "j":
		if m.Cursor < len(m.Connections)-1 {
			m.Cursor++
		}
	case "enter":
		if len(m.Connections) == 0 {
			m.Err = errors.New("no connections available")
			m.State = StateCancelled
			return m, tea.Quit
		}
		m.SelectedConn = m.Connections[m.Cursor]
		m.State = StateEdit
		return m, m.startLSPCmd()
	case "esc":
		m.Err = errors.New("cancelled")
		m.State = StateCancelled
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) updateEdit(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if key.Type == tea.KeyEsc {
		m.Err = errors.New("cancelled")
		m.State = StateCancelled
		return m, tea.Quit
	}

	if key.Type == tea.KeyCtrlM || key.Type == tea.KeyCtrlS || key.String() == "ctrl+enter" {
		m.SQL = strings.TrimSpace(m.Editor.Value())
		m.State = StateDone
		if m.LSPClient != nil {
			_ = m.LSPClient.Shutdown()
		}
		return m, tea.Quit
	}

	if m.ShowComps {
		switch key.Type {
		case tea.KeyUp:
			if m.CompletionIx > 0 {
				m.CompletionIx--
			}
			return m, nil
		case tea.KeyDown:
			if m.CompletionIx < len(m.Completions)-1 {
				m.CompletionIx++
			}
			return m, nil
		case tea.KeyEnter:
			m.insertCompletion()
			m.ShowComps = false
			return m, m.notifyChangeCmd()
		case tea.KeyEsc:
			m.ShowComps = false
			return m, nil
		}
	}

	if key.String() == "ctrl+space" {
		return m, m.completionsCmd()
	}

	switch key.Type {
	case tea.KeyEnter:
		m.Editor.NewLine()
	case tea.KeySpace:
		m.Editor.InsertRune(' ')
	case tea.KeyBackspace:
		m.Editor.Backspace()
	case tea.KeyDelete:
		m.Editor.Delete()
	case tea.KeyUp:
		m.Editor.MoveUp()
	case tea.KeyDown:
		m.Editor.MoveDown()
	case tea.KeyLeft:
		m.Editor.MoveLeft()
	case tea.KeyRight:
		m.Editor.MoveRight()
	case tea.KeyRunes:
		for _, r := range key.Runes {
			m.Editor.InsertRune(r)
		}
	default:
		return m, nil
	}

	return m, m.notifyChangeCmd()
}

func (m Model) View() string {
	switch m.State {
	case StatePick:
		return m.centered(m.viewPicker())
	case StateEdit:
		return m.centered(m.viewEditor())
	case StateDone:
		return ""
	case StateCancelled:
		return ""
	default:
		return ""
	}
}

func (m Model) viewPicker() string {
	if len(m.Connections) == 0 {
		return "No connections configured."
	}

	lines := make([]string, 0, len(m.Connections)+2)
	lines = append(lines, "Select connection:")
	for i, name := range m.Connections {
		cursor := "  "
		if i == m.Cursor {
			cursor = "> "
		}
		lines = append(lines, cursor+name)
	}
	lines = append(lines, "(Enter to select, Esc to cancel)")
	return strings.Join(lines, "\n")
}

func (m Model) viewEditor() string {
	contentWidth, contentHeight := m.popupSizeContent()
	status := "(Ctrl+Enter/Ctrl+S run, Ctrl+Space complete, Esc cancel)"
	if len(m.Diagnostics) > 0 {
		d := m.Diagnostics[0]
		status = "Diag: " + d.Message
	}

	compLines := 0
	if m.ShowComps && len(m.Completions) > 0 {
		compLines = min(len(m.Completions), 6) + 1
	}

	editorHeight := contentHeight - 1 - compLines
	if editorHeight < 3 {
		editorHeight = 3
	}
	m.Editor.SetSize(contentWidth-2, editorHeight)

	editorView := m.Editor.Render()
	comps := ""
	if compLines > 0 {
		comps = "\n" + m.renderCompletions()
	}

	return editorView + "\n" + status + comps
}

func (m Model) centered(content string) string {
	width, height := m.popupSize()
	box := popupStyle().Width(width).Height(height).Render(content)
	if m.TermWidth > 0 && m.TermHeight > 0 {
		return lipgloss.Place(m.TermWidth, m.TermHeight, lipgloss.Center, lipgloss.Center, box)
	}
	return box
}

func (m Model) popupSize() (int, int) {
	const (
		maxWidth  = 90
		maxHeight = 18
		minWidth  = 40
		minHeight = 8
	)

	width := maxWidth
	if m.TermWidth > 0 {
		width = m.TermWidth - 8
		if width > maxWidth {
			width = maxWidth
		}
		if width < minWidth {
			width = minWidth
		}
	}

	height := maxHeight
	if m.TermHeight > 0 {
		height = m.TermHeight - 6
		if height > maxHeight {
			height = maxHeight
		}
		if height < minHeight {
			height = minHeight
		}
	}

	return width, height
}

func (m Model) popupSizeContent() (int, int) {
	width, height := m.popupSize()
	return width - 4, height - 2
}

func popupStyle() lipgloss.Style {
	border := lipgloss.Border{
		Top:         "-",
		Bottom:      "-",
		Left:        "|",
		Right:       "|",
		TopLeft:     "+",
		TopRight:    "+",
		BottomLeft:  "+",
		BottomRight: "+",
	}

	return lipgloss.NewStyle().Border(border).Padding(1, 2)
}

func (m *Model) startLSPCmd() tea.Cmd {
	connCfg, ok := m.SqlsConfigs[m.SelectedConn]
	if !ok || connCfg.Driver == "" || connCfg.DataSourceName == "" {
		return nil
	}
	initial := m.Editor.Value()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		client, err := lsp.Start(ctx, lsp.Config{
			Driver:         connCfg.Driver,
			DataSourceName: connCfg.DataSourceName,
			Command:        connCfg.Command,
			ConnectionName: m.SelectedConn,
		}, initial)
		return lspStartedMsg{client: client, err: err}
	}
}

func (m *Model) listenDiagnosticsCmd() tea.Cmd {
	if m.LSPClient == nil {
		return nil
	}
	return func() tea.Msg {
		diags := <-m.LSPClient.Diagnostics()
		return lspDiagnosticsMsg{diagnostics: diags}
	}
}

func (m *Model) completionsCmd() tea.Cmd {
	if m.LSPClient == nil {
		return nil
	}
	text := m.Editor.Value()
	line := m.Editor.Row
	char := m.Editor.Col
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		items, err := m.LSPClient.Completions(ctx, text, line, char)
		return lspCompletionsMsg{items: items, err: err}
	}
}

func (m *Model) notifyChangeCmd() tea.Cmd {
	if m.LSPClient == nil {
		return nil
	}
	text := m.Editor.Value()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = m.LSPClient.DidChange(ctx, text)
		return nil
	}
}

func (m *Model) insertCompletion() {
	if len(m.Completions) == 0 {
		return
	}
	item := m.Completions[m.CompletionIx]
	insert := item.InsertText
	if insert == "" {
		insert = item.Label
	}
	for _, r := range insert {
		m.Editor.InsertRune(r)
	}
}

func (m Model) renderCompletions() string {
	max := min(len(m.Completions), 6)
	lines := make([]string, 0, max+1)
	lines = append(lines, "Completions:")
	for i := 0; i < max; i++ {
		cursor := "  "
		if i == m.CompletionIx {
			cursor = "> "
		}
		lines = append(lines, cursor+m.Completions[i].Label)
	}
	return strings.Join(lines, "\n")
}
