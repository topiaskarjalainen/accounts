package ui

import (
	"accounts/models"
	"accounts/services"
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Entries table

type journalKeys struct {
	Up    key.Binding
	Down  key.Binding
	Enter key.Binding
	Esc   key.Binding
	New   key.Binding
}

func newJournalKeys() *journalKeys {
	return &journalKeys{
		Up:    key.NewBinding(key.WithKeys("up")),
		Down:  key.NewBinding(key.WithKeys("down")),
		Enter: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		Esc:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		New:   key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
	}
}

func (m *journalKeys) ShortHelp() []key.Binding {
	return []key.Binding{m.Enter, m.Esc, m.New}
}

func (m *journalKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{m.Enter, m.Esc, m.New},
	}
}

type JournalEntriesView struct {
	*services.Services
	keys *journalKeys
	help help.Model
}

func NewJournalEntriesView() JournalEntriesView {
	return JournalEntriesView{
		keys: newJournalKeys(),
	}
}

func (m JournalEntriesView) Text() string {
	return "Journal"
}

func (m JournalEntriesView) Init() tea.Cmd {
	return nil
}

func (m JournalEntriesView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Handle window size changes if needed
		m.help.SetWidth(msg.Width)
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.Esc):
			return m, NewPopSceneStackMsg
		case key.Matches(msg, m.keys.Enter):
			// Open selected
			return m, func() tea.Msg {
				entry, err := gorm.G[models.JournalEntry](m.Services.DB).Where("id = ?", 0).First(context.Background())
				if err != nil {
					panic(fmt.Sprintf("failed to get journal entry: %v", err))
				}
				view := NewPostingsView(&entry).WithServices(m.Services)
				return NewChangeSceneMsg(view)
			}
		case key.Matches(msg, m.keys.New):
			return m, func() tea.Msg {
				newEntry := &models.JournalEntry{}
				view := NewPostingsView(newEntry).WithServices(m.Services)
				return NewChangeSceneMsg(view)
			}
		default:
			return m, nil
		}
	}

	return m, nil
}

func (m JournalEntriesView) View() tea.View {
	// return tea.NewView("Journal Entries")
	// Calculate height to place help at the bottom

	return tea.NewView(
		lipgloss.JoinVertical(
			lipgloss.Top,
			"Journal Entries",
			m.help.View(m.keys),
		),
	)
}

func (m JournalEntriesView) WithServices(services *services.Services) Scene {
	m.Services = services
	return m
}

// Postings editor

var (
	idStyle = lipgloss.NewStyle().
		Width(4)

	accountStyle = lipgloss.NewStyle().
			Width(24)

	amountStyle = lipgloss.NewStyle().
			Width(12).
			Align(lipgloss.Right)

	commentStyle = lipgloss.NewStyle().
			Width(30).
			MaxWidth(30).
			Inline(true)

	normalCellStyle = lipgloss.NewStyle().
			Padding(0, 1)

	activeCellStyle = lipgloss.NewStyle().
			Inherit(normalCellStyle).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("62"))

	headerStyles = []lipgloss.Style{
		idStyle,
		accountStyle,
		amountStyle.Align(lipgloss.Left),
		amountStyle.Align(lipgloss.Left),
		commentStyle,
	}
)

type postingKeys struct {
	Enter  key.Binding
	Esc    key.Binding
	Commit key.Binding
	New    key.Binding

	// Navigation

	Left  key.Binding
	Right key.Binding
	Up    key.Binding
	Down  key.Binding
}

func newPostingKeys() *postingKeys {
	return &postingKeys{
		Enter:  key.NewBinding(key.WithKeys("enter")),
		Esc:    key.NewBinding(key.WithKeys("esc")),
		Commit: key.NewBinding(key.WithKeys("ctrl+s")),
		New:    key.NewBinding(key.WithKeys("ctrl+n")),

		// Navigation
		Left:  key.NewBinding(key.WithKeys("left")),
		Right: key.NewBinding(key.WithKeys("right")),
		Up:    key.NewBinding(key.WithKeys("up")),
		Down:  key.NewBinding(key.WithKeys("down")),
	}
}

type PostingsView struct {
	// Basic fields
	*services.Services
	keys *postingKeys

	// models
	input *textinput.Model

	// state
	postings             []posting
	activeRow, activeCol int
	edit                 bool

	// Keep track of whether the entry has been edited
	entriesEdited bool

	// Various data
	width, height int
	entry         *models.JournalEntry
}

func NewPostingsView(entry *models.JournalEntry) Scene {
	return PostingsView{
		keys:          newPostingKeys(),
		entry:         entry,
		postings:      examplePostings(),
		edit:          false,
		input:         getInput(2, nil),
		entriesEdited: false,
	}
}

func (m PostingsView) Init() tea.Cmd {
	return nil
}

func (m PostingsView) handleNavKey(msg tea.KeyPressMsg) (PostingsView, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Up):
		// Move up
		if m.activeRow > 0 {
			m.activeRow--
		}
	case key.Matches(msg, m.keys.Down):
		// Move down
		if m.activeRow < len(m.postings)-1 {
			m.activeRow++
		}
	case key.Matches(msg, m.keys.Left):
		// Move left
		if m.activeCol > 0 {
			m.activeCol--
		}
	case key.Matches(msg, m.keys.Right):
		// Move right
		if m.activeCol < 4 {
			m.activeCol++
		}
	default:
		return m, nil
	}
	return m, nil
}

func (m PostingsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	if m.edit {
		ii, cmd := m.input.Update(msg)
		m.input = &ii
		cmds = append(cmds, cmd)
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.Esc):
			if m.edit {
				m.edit = false
				m.input.Reset()
			} else {
				return m, NewPopSceneStackMsg
			}
		case key.Matches(msg, m.keys.Commit):
			// Commit the entry to the database
			return m, func() tea.Msg {
				db := m.Services.DB
				db.Save(m.entry)
				return RefreshMsg{}
			}
		case key.Matches(msg, m.keys.New):
			// Create an empty posting to the list
			m.postings = append(m.postings, posting{debit: "50"})
			return m, nil
		case key.Matches(msg, m.keys.Enter):
			var cmd tea.Cmd = nil
			if m.edit {
				m.edit = false
				value := m.input.Value()
				switch m.activeCol {
				case 1:
					m.postings[m.activeRow].account = value
				case 2:
					m.postings[m.activeRow].debit = formatInputAmount(value)
				case 3:
					m.postings[m.activeRow].credit = formatInputAmount(value)
				case 4:
					m.postings[m.activeRow].description = value
				}
				m.input.Reset()
				m.entriesEdited = true
			} else {
				m.edit = true
				m.input = getInput(m.activeCol, m.Cache)
				m.input.SetValue(m.postings[m.activeRow].account)
				cmd = m.input.Focus()
			}
			return m, cmd
		case key.Matches(msg, m.keys.Up, m.keys.Down, m.keys.Left, m.keys.Right) && !m.edit:
			m, cmd := m.handleNavKey(msg)
			return m, cmd
		}
	}

	return m, tea.Batch(cmds...)
}

func formatInputAmount(value string) string {
	if value == "" {
		return ""
	}
	d, err := decimal.NewFromString(value)
	if err != nil {
		return value
	}
	if d.Equal(decimal.Zero) {
		return ""
	}
	return d.StringFixed(2)
}

func getInput(col int, cache *services.AppCache) *textinput.Model {
	// Create input field with appropriate suggestions and validations
	input := textinput.New()
	var suggestions []string
	switch col {
	case 0:
		panic("Invalid column")
	case 1:
		suggestions = []string{}
		for _, acc := range cache.Accounts {
			suggestions = append(suggestions, acc.Name)
		}
		input.SetSuggestions(suggestions)
		input.ShowSuggestions = true
	}

	return &input
}

func (m PostingsView) renderCell(value string, active bool, style lipgloss.Style) string {
	if active {
		style = style.Inherit(activeCellStyle)
	} else {
		style = style.Inherit(normalCellStyle)
	}
	return style.Render(value)
}

func (m PostingsView) renderRow(r int, p posting) string {
	rowIsActive := m.activeRow == r

	var id string
	if p.id == "" {
		id = "-"
	} else {
		id = p.id
	}
	cells := []string{
		m.renderCell(id, rowIsActive && m.activeCol == 0, idStyle),
		m.renderCell(p.account, rowIsActive && m.activeCol == 1, accountStyle),
		m.renderCell(p.debit, rowIsActive && m.activeCol == 2, amountStyle),
		m.renderCell(p.credit, rowIsActive && m.activeCol == 3, amountStyle),
		m.renderCell(p.description, rowIsActive && m.activeCol == 4, commentStyle),
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

func (m PostingsView) renderHeader() string {
	var cells []string
	for i, title := range []string{"ID", "Account", "Debit", "Credit", "Description"} {
		cells = append(cells, headerStyles[i].Render(title))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

func (m PostingsView) renderTable() string {
	var rows []string
	rows = append(rows, m.renderHeader())
	for i, p := range m.postings {
		rows = append(rows, m.renderRow(i, p))
	}
	return lipgloss.JoinVertical(lipgloss.Top, rows...)
}

func (m PostingsView) View() tea.View {
	builder := strings.Builder{}
	builder.WriteString(m.renderTable())
	// builder.WriteString("\n")
	// builder.WriteString(renderTotals(m.postings))
	return tea.NewView(
		lipgloss.JoinVertical(
			lipgloss.Top, builder.String(), m.input.View(), renderTotals(m.postings),
		),
	)
}

func (m PostingsView) WithServices(services *services.Services) Scene {
	m.Services = services
	return m
}

func (m PostingsView) Text() string {
	return fmt.Sprintf("Entry(%d)", m.entry.Id)
}

// Simple model for input with suggestions

var (
	inputStyle = lipgloss.NewStyle()
)

type input struct {
	*textinput.Model
}

func (i *input) update(msg tea.Msg) (*input, tea.Cmd) {
	var cmd tea.Cmd
	mod, cmd := i.Model.Update(msg)
	i.Model = &mod
	return i, cmd
}

func (i *input) render() string {
	return inputStyle.Render(i.View())
}

// Utils

type posting struct {
	id          string
	account     string
	credit      string
	debit       string
	description string
}

func (p *posting) asModel() models.Posting {
	return models.Posting{}
}

func calculatePostingTotals(postings []posting) (debitTotal, creditTotal decimal.Decimal) {
	for _, posting := range postings {
		if posting.debit != "" {
			d, _ := decimal.NewFromString(posting.debit)
			debitTotal = debitTotal.Add(d)
		}
		if posting.credit != "" {
			c, _ := decimal.NewFromString(posting.credit)
			creditTotal = creditTotal.Add(c)
		}
	}
	return debitTotal, creditTotal

}

func renderTotals(postings []posting) string {
	deb, cred := calculatePostingTotals(postings)
	style := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("15")).Margin(1, 0, 0, 0)
	// Pretty totals
	if deb.Equal(cred) {
		return style.Render(fmt.Sprintf("Totals:\nDebit: %s\nCredit: %s\n(Balanced)\n", deb.StringFixed(2), cred.StringFixed(2)))
	}
	return style.Render(fmt.Sprintf("Totals:\nDebit: %s\nCredit: %s\n(Not Balanced)\n", deb.StringFixed(2), cred.StringFixed(2)))
}

type RefreshMsg struct{}

func examplePostings() []posting {
	return []posting{
		{"1", "Cash", "100.00", "", "Initial depositwjiehrfewiuhfeiufgeurfgeruyfgeryyu"},
		{"2", "Cash", "", "50.00", "Bought things"},
	}
}
