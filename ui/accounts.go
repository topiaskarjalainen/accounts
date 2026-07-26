package ui

import (
	"accounts/models"
	"accounts/services"
	"context"
	"strconv"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"gorm.io/gorm"
)

type accountsKeys struct {
	Up     key.Binding
	Down   key.Binding
	Left   key.Binding
	Right  key.Binding
	Enter  key.Binding
	Quit   key.Binding
	Esc    key.Binding
	Update key.Binding
	New    key.Binding
}

func newKeys() accountsKeys {
	return accountsKeys{
		Up: key.NewBinding(
			key.WithKeys("up"),
			key.WithHelp("↑", "move up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down"),
			key.WithHelp("↓", "move down"),
		),
		Left: key.NewBinding(
			key.WithKeys("left"),
			key.WithHelp("←", "move left"),
		),
		Right: key.NewBinding(
			key.WithKeys("right"),
			key.WithHelp("→", "move right"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q"),
			key.WithHelp("q", "quit"),
		),
		Esc: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "go back"),
		),
		Update: key.NewBinding(
			key.WithKeys("u"),
			key.WithHelp("update", "update accounts"),
		),
		New: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("new", "new accounts"),
		),
	}
}

type AccountsView struct {
	*services.Services
	keys accountsKeys

	// Models
	help help.Model

	table table.Model

	// Dbg
	val string
	// Carried data
	accounts map[models.AccountType][]models.Account
}

func (av AccountsView) Text() string {
	return "Accounts"
}

func (av AccountsView) WithServices(s *services.Services) Scene {
	av.Services = s
	return av
}

func NewAccountsView() AccountsView {
	emptyTable := createNewTable()

	return AccountsView{
		val:   "Nothing",
		keys:  newKeys(),
		help:  help.New(),
		table: emptyTable,
	}
}

func emptyFilledAccountsMap() map[models.AccountType][]models.Account {
	val := make(map[models.AccountType][]models.Account)
	val[models.Asset] = []models.Account{}
	val[models.Liability] = []models.Account{}
	val[models.Equity] = []models.Account{}
	val[models.Revenue] = []models.Account{}
	val[models.Expense] = []models.Account{}
	return val
}

func (av AccountsView) Init() tea.Cmd {
	return func() tea.Msg {
		return tea.KeyPressMsg{
			Code: rune('u'),
		}
	}
}

func loadAccountsFromDb(av *AccountsView) (*AccountsView, error) {
	// Load accounts from db
	ser := av.Services
	ctx := context.Background()
	if ser.DB == nil {
		panic("Database connection is nil, cannot load accounts from database")
	}
	vals, err := gorm.G[models.Account](ser.DB).Find(ctx)
	accountsMap := emptyFilledAccountsMap()
	if err != nil {
		return av, err
	}
	// Build map based on the account type
	// accountsMap := emptyFilledAccountsMap()
	for i, acc := range vals {
		accountsMap[models.AccountType(i)] = append(accountsMap[models.AccountType(i)], acc)
		// spew.Println("Loaded account:", acc)
	}
	// panic("Failed to load accounts from database: " + err.Error())
	updateTableWithRows(&av.table, vals...)
	av.accounts = accountsMap
	return av, nil
}

func (av AccountsView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, av.keys.Esc, av.keys.Quit):
			av.val = "Esc pressed, popping scene stack"
			// return av, NewPopSceneStackMsg
			return av, func() tea.Msg {
				return NewPopSceneStackMsg()
			}
		case key.Matches(msg, av.keys.Update):
			// Load accounts from db
			_, err := loadAccountsFromDb(&av)
			if err != nil {
				av.val = "Failed to load accounts from database: " + err.Error()
			}
			return av, nil
		case key.Matches(msg, av.keys.New):
			// Create a new account and add it to the table
			newAcc := models.Account{
				Id:          2,
				Name:        "New Account",
				AccountType: models.Asset,
				Unit:        "EUR",
			}
			updateTableWithRows(&av.table, newAcc)
		}
	}
	var cmd0 tea.Cmd
	var cmd1 tea.Cmd
	// spew.Println("AccountsView Update called with msg:", msg)
	av.help, cmd0 = av.help.Update(msg)
	av.table, cmd1 = av.table.Update(msg)
	return av, tea.Batch(cmd0, cmd1)
}

func (av AccountsView) View() tea.View {
	tbl := av.table
	return tea.NewView(tbl.View())
}

// Private helpers

func createNewTable() table.Model {
	return table.New(
		table.WithColumns(
			[]table.Column{
				{Title: "ID", Width: 5},
				{Title: "Name", Width: 20},
				{Title: "Type", Width: 10},
				{Title: "Unit", Width: 20},
			},
		),
		table.WithFocused(true),
		table.WithHeight(7),
		table.WithWidth(42),
	)
}

func updateTableWithRows(tbl *table.Model, rows ...models.Account) {
	// println("Updating table with rows:", len(rows))
	tableRows := make([]table.Row, len(rows))
	for i, acc := range rows {
		tableRows[i] = table.Row{
			strconv.Itoa(int(acc.Id)),
			acc.Name,
			acc.AccountType.String(),
			acc.Unit,
		}
	}
	tbl.SetRows(tableRows)
}
