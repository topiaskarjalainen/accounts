package automation

import "accounts/models"

type PostingAutomation interface {
	Apply(entry *models.JournalEntry)
}

type BalanceAccounts struct{}

func (b BalanceAccounts) Apply(entry *models.JournalEntry) {}
