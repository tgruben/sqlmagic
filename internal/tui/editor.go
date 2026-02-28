package tui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

type Editor struct {
	Lines  []string
	Row    int
	Col    int
	Scroll int
	Width  int
	Height int
}

func NewEditor() Editor {
	return Editor{Lines: []string{""}}
}

func (e *Editor) SetValue(value string) {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	lines := strings.Split(value, "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}
	e.Lines = lines
	e.Row = 0
	e.Col = 0
	if e.Row >= len(e.Lines) {
		e.Row = len(e.Lines) - 1
	}
}

func (e *Editor) Value() string {
	return strings.Join(e.Lines, "\n")
}

func (e *Editor) SetSize(width, height int) {
	e.Width = width
	e.Height = height
}

func (e *Editor) InsertRune(r rune) {
	line := e.Lines[e.Row]
	left, right := splitAtRune(line, e.Col)
	e.Lines[e.Row] = left + string(r) + right
	e.Col++
}

func (e *Editor) NewLine() {
	line := e.Lines[e.Row]
	left, right := splitAtRune(line, e.Col)
	e.Lines[e.Row] = left
	index := e.Row + 1
	e.Lines = append(e.Lines[:index], append([]string{right}, e.Lines[index:]...)...)
	e.Row++
	e.Col = 0
}

func (e *Editor) Backspace() {
	if e.Col > 0 {
		line := e.Lines[e.Row]
		left, right := splitAtRune(line, e.Col)
		_, right = splitAtRune(right, 1)
		e.Lines[e.Row] = left + right
		e.Col--
		return
	}

	if e.Row > 0 {
		prev := e.Lines[e.Row-1]
		current := e.Lines[e.Row]
		prevLen := runeCount(prev)
		e.Lines[e.Row-1] = prev + current
		e.Lines = append(e.Lines[:e.Row], e.Lines[e.Row+1:]...)
		e.Row--
		e.Col = prevLen
	}
}

func (e *Editor) Delete() {
	line := e.Lines[e.Row]
	if e.Col < runeCount(line) {
		left, right := splitAtRune(line, e.Col)
		_, right = splitAtRune(right, 1)
		e.Lines[e.Row] = left + right
		return
	}
	if e.Row < len(e.Lines)-1 {
		e.Lines[e.Row] = line + e.Lines[e.Row+1]
		e.Lines = append(e.Lines[:e.Row+1], e.Lines[e.Row+2:]...)
	}
}

func (e *Editor) MoveLeft() {
	if e.Col > 0 {
		e.Col--
		return
	}
	if e.Row > 0 {
		e.Row--
		e.Col = runeCount(e.Lines[e.Row])
	}
}

func (e *Editor) MoveRight() {
	lineLen := runeCount(e.Lines[e.Row])
	if e.Col < lineLen {
		e.Col++
		return
	}
	if e.Row < len(e.Lines)-1 {
		e.Row++
		e.Col = 0
	}
}

func (e *Editor) MoveUp() {
	if e.Row > 0 {
		e.Row--
		e.Col = min(e.Col, runeCount(e.Lines[e.Row]))
	}
}

func (e *Editor) MoveDown() {
	if e.Row < len(e.Lines)-1 {
		e.Row++
		e.Col = min(e.Col, runeCount(e.Lines[e.Row]))
	}
}

func (e *Editor) EnsureCursorVisible() {
	if e.Height <= 0 {
		return
	}
	if e.Row < e.Scroll {
		e.Scroll = e.Row
	}
	if e.Row >= e.Scroll+e.Height {
		e.Scroll = e.Row - e.Height + 1
	}
}

func (e *Editor) Render() string {
	if e.Height == 0 {
		e.Height = 10
	}

	e.EnsureCursorVisible()
	start := e.Scroll
	end := min(len(e.Lines), start+e.Height)

	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		cursorCol := -1
		if i == e.Row {
			cursorCol = e.Col
		}
		lines = append(lines, highlightSQLLine(e.Lines[i], cursorCol))
	}

	return strings.Join(lines, "\n")
}

func highlightSQLLine(line string, cursorCol int) string {
	keywordStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	stringStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("34"))
	commentStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	numberStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	defaultStyle := lipgloss.NewStyle()
	cursorStyle := lipgloss.NewStyle().Reverse(true)

	if cursorCol < 0 {
		cursorCol = -1
	}

	lineRunes := []rune(line)
	if cursorCol > len(lineRunes) {
		cursorCol = len(lineRunes)
	}

	builder := strings.Builder{}
	pos := 0
	word := strings.Builder{}
	flushWord := func() {
		if word.Len() == 0 {
			return
		}
		w := word.String()
		style := defaultStyle
		if isKeyword(w) {
			style = keywordStyle
		} else if isNumber(w) {
			style = numberStyle
		}
		for _, r := range w {
			builder.WriteString(renderWithCursor(r, pos, cursorCol, style, cursorStyle))
			pos++
		}
		word.Reset()
	}

	inString := false
	for i := 0; i < len(lineRunes); i++ {
		ch := lineRunes[i]
		if !inString && ch == '-' && i+1 < len(lineRunes) && lineRunes[i+1] == '-' {
			flushWord()
			for _, r := range lineRunes[i:] {
				builder.WriteString(renderWithCursor(r, pos, cursorCol, commentStyle, cursorStyle))
				pos++
			}
			return finalizeCursor(builder.String(), pos, cursorCol, cursorStyle)
		}

		if ch == '\'' {
			flushWord()
			inString = !inString
			builder.WriteString(renderWithCursor(ch, pos, cursorCol, stringStyle, cursorStyle))
			pos++
			continue
		}

		if inString {
			builder.WriteString(renderWithCursor(ch, pos, cursorCol, stringStyle, cursorStyle))
			pos++
			continue
		}

		if unicode.IsLetter(ch) || ch == '_' || unicode.IsDigit(ch) {
			word.WriteRune(ch)
			continue
		}

		flushWord()
		builder.WriteString(renderWithCursor(ch, pos, cursorCol, defaultStyle, cursorStyle))
		pos++
	}

	flushWord()
	return finalizeCursor(builder.String(), pos, cursorCol, cursorStyle)
}

func renderWithCursor(r rune, pos, cursorCol int, style, cursorStyle lipgloss.Style) string {
	if pos == cursorCol {
		return cursorStyle.Render(style.Render(string(r)))
	}
	return style.Render(string(r))
}

func finalizeCursor(rendered string, length, cursorCol int, cursorStyle lipgloss.Style) string {
	if cursorCol == length {
		return rendered + cursorStyle.Render(" ")
	}
	return rendered
}

func isKeyword(word string) bool {
	upper := strings.ToUpper(word)
	switch upper {
	case "SELECT", "FROM", "WHERE", "INSERT", "INTO", "VALUES", "UPDATE", "DELETE", "JOIN", "LEFT", "RIGHT", "FULL", "INNER", "OUTER", "ON", "GROUP", "BY", "ORDER", "LIMIT", "OFFSET", "AS", "AND", "OR", "NOT", "NULL", "IS", "CREATE", "TABLE", "DROP", "ALTER", "ADD", "DISTINCT", "HAVING", "UNION", "ALL":
		return true
	default:
		return false
	}
}

func isNumber(word string) bool {
	if word == "" {
		return false
	}
	for _, r := range word {
		if !unicode.IsDigit(r) && r != '.' {
			return false
		}
	}
	return true
}

func splitAtRune(s string, col int) (string, string) {
	if col <= 0 {
		return "", s
	}
	runes := []rune(s)
	if col >= len(runes) {
		return s, ""
	}
	return string(runes[:col]), string(runes[col:])
}

func runeCount(s string) int {
	return utf8.RuneCountInString(s)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
