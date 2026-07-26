package app

import (
	"accounts/services"
	"accounts/ui"
	"accounts/utils"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type AppScene string

const (
	WelcomeScreen  AppScene = "welcome"
	AccountsScreen AppScene = "accounts"
	JournalEntries AppScene = "journal"
	JournalInput   AppScene = "journal-input"
)

type App struct {
	services.Services
	scenes ui.SceneStack

	height              int
	width               int
	breadcrumbHeight    int
	contentHeight       int
	minHeight, minWidth int
	tooSmall            bool

	lastRender time.Time
}

func (app App) Init() tea.Cmd {
	return nil
}

func (app App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var headVal tea.Model
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		app.width = msg.Width
		app.height = msg.Height
		app.contentHeight = msg.Height - app.breadcrumbHeight
		app.tooSmall = app.width < app.minWidth || app.height < app.minHeight
		// _, cmd := app.scenes.Head.Update(tea.WindowSizeMsg{
		// 	Width:  app.width,
		// 	Height: app.height,
		// })
		return app, nil
	case services.UpdateCacheMsg:
		app.Cache.Update(app.DB)
		return app, nil
	case ui.ChangeSceneMsg:
		// Move current to stack and set head to new scene
		app.scenes.Push(app.scenes.Head)
		app.scenes.Head = msg.Scene
		return app, nil
	case ui.PopSceneStackMsg:
		_ = app.scenes.Pop()
		return app, nil
	default:
		headVal = app.scenes.Head
		doNothing(headVal)
		// println(headVal.(ui.Scene).Text())
		headVal, headCmd := headVal.Update(msg)
		app.scenes.Head = headVal.(ui.Scene)
		cmds = append(cmds, headCmd)
	}
	return app, tea.Batch(cmds...)
}

func doNothing(m tea.Model) {

}

func (app App) View() tea.View {
	// If too small, just render message that too small
	if app.tooSmall {
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Border(lipgloss.RoundedBorder()).Padding(1, 2)
		s := fmt.Sprintf("Window too small. Minimum size: %dx%d, current size is: %dx%d", app.minWidth, app.minHeight, app.width, app.height)
		s = lipgloss.Place(app.width, app.height, lipgloss.Center, lipgloss.Center, style.Render(s))
		return utils.NewAltView(s)
	}

	brd := strings.Join(app.scenes.Bread(), " > ")
	crumb := lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%s", brd))

	content := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Width(app.width).
		Height(app.contentHeight).
		Render(app.scenes.Head.View().Content)

	return utils.NewAltView(
		lipgloss.JoinVertical(
			lipgloss.Left,
			content,
			crumb))
}

func (app App) Run() {
	p := tea.NewProgram(app)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func NewApp(serv services.Services) App {
	initial, _ := initialView(&serv)
	return App{
		Services:         serv,
		scenes:           ui.NewSceneStackFromScene(initial),
		breadcrumbHeight: 1,
		minHeight:        40,
		minWidth:         120,
		tooSmall:         false,
		lastRender:       time.Now(),
	}
}

func initialView(ser *services.Services) (ui.Scene, map[AppScene]ui.Scene) {
	scenes := make(map[AppScene]ui.Scene)
	i := ui.NewWelcomeModel().WithServices(ser)
	scenes[WelcomeScreen] = i
	return scenes[WelcomeScreen], scenes
}

func requestResize(rows, cols int) tea.Cmd {
	return tea.Printf("\x1b[8;%d;%dt", rows, cols)
}
