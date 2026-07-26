package ui

import (
	"accounts/services"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type welcomeKeys struct {
	Up    key.Binding
	Down  key.Binding
	Enter key.Binding
	Quit  key.Binding
	CtrlC key.Binding
}

func (k welcomeKeys) ShortHelp() []key.Binding {
	return []key.Binding{k.Enter, k.Quit}
}

func (k welcomeKeys) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Enter}, // first column
		{k.Quit, k.CtrlC},       // second column
	}
}

var keys = welcomeKeys{
	Up: key.NewBinding(
		key.WithKeys("up"),
		key.WithHelp("↑", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down"),
		key.WithHelp("↓", "move down"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q"),
		key.WithHelp("q", "quit"),
	),
	CtrlC: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
}

type SceneWelcome struct {
	*services.Services

	keys  welcomeKeys
	help  help.Model
	style lipgloss.Style

	sceneList list.Model
}

func (m SceneWelcome) Text() string {
	return "Welcome"
}

type item struct {
	title string
	desc  string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

func NewWelcomeModel() SceneWelcome {
	ls := list.New([]list.Item{
		item{title: "Accounts", desc: "Manage your accounts"},
		item{title: "Journal Entries", desc: "View and edit journal entries"},
	}, list.NewDefaultDelegate(), 40, 20)
	ls.Title = "Welcome to Accounts"

	// Get size of the terminal

	return SceneWelcome{
		keys:      keys,
		help:      help.New(),
		style:     lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		sceneList: ls,
	}
}

func (m SceneWelcome) Init() tea.Cmd {
	return nil
}

var docStyle = lipgloss.NewStyle()

func (m SceneWelcome) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.Quit, m.keys.CtrlC):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Enter):
			// i, _ := m.sceneList.SelectedItem().(item)
			return m, func() tea.Msg {
				// println("Selected item:", i.Title())
				var sce Scene
				sce = getSelectedView(m.sceneList.SelectedItem().(item).Title())
				if sce == nil {
					return tea.Quit
				}
				sce = sce.WithServices(m.Services)
				return NewChangeSceneMsg(sce)
			}
		}
	case tea.WindowSizeMsg:
		// h, v := docStyle.GetFrameSize()
		m.sceneList.SetSize(msg.Width, msg.Height)
	}

	var cmd tea.Cmd
	m.sceneList, cmd = m.sceneList.Update(msg)
	return m, cmd
}

func (m SceneWelcome) View() tea.View {
	return tea.NewView(docStyle.Render(m.sceneList.View()))
}

func (m SceneWelcome) WithServices(services *services.Services) Scene {
	m.Services = services
	return m
}

func getSelectedView(name string) Scene {
	switch name {
	case "Accounts":
		return NewAccountsView()
	case "Journal Entries":
		return NewJournalEntriesView()
	default:
		return nil
	}
}
