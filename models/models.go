package models

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type AccountType int

const (
	Asset     AccountType = 1000
	Liability AccountType = 2000
	Equity    AccountType = 3000
	Revenue   AccountType = 4000
	Expense   AccountType = 5000
)

func (a AccountType) String() string {
	switch a {
	case Asset:
		return "Asset"
	case Liability:
		return "Liability"
	case Equity:
		return "Equity"
	case Revenue:
		return "Revenue"
	case Expense:
		return "Expense"
	}
	return "Unknown"
}

type DebitCredit int

const (
	Debit  DebitCredit = 1
	Credit DebitCredit = -1
)

type BaseModel struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type Account struct {
	Id          uint   `gorm:"primaryKey"`
	Name        string `gorm:"unique"`
	AccountType AccountType
	Unit        string
	BaseModel
}

type JournalEntry struct {
	Id          uint      `gorm:"primaryKey"`
	Timestamp   time.Time `gorm:"index"`
	Description sql.NullString
	BaseModel
}

type Posting struct {
	Id          uint            `gorm:"primaryKey"`
	JournalId   uint            `gorm:"index"`
	AccountId   uint            `gorm:"index"`
	Amount      decimal.Decimal `gorm:"type:decimal(10,2)"`
	DebitCredit DebitCredit     `gorm:"type:integer"`
	Description sql.NullString
	BaseModel
}

type Unit struct {
	Id   uint   `gorm:"primaryKey"`
	Name string `gorm:"unique"`
}

type ConversionFactor struct {
	Id        uint `gorm:"primaryKey"`
	StartDate time.Time
	EndDate   sql.NullTime    // Maybe null if the conversion factor is still valid
	FromUnit  uint            `gorm:"index"`
	ToUnit    uint            `gorm:"index"`
	Factor    decimal.Decimal `gorm:"type:decimal(10,2)"`
}

func Migrate(db *gorm.DB) {
	return
	_ = db.AutoMigrate(&Account{})
	_ = db.AutoMigrate(&JournalEntry{})
	_ = db.AutoMigrate(&Posting{})
	_ = db.AutoMigrate(&Unit{})
	_ = db.AutoMigrate(&ConversionFactor{})
	db.Create(&Unit{Name: "EUR"})
	db.Create(&Unit{Name: "USD"})
	db.Create(&Account{Name: "Cash", AccountType: Asset, Unit: "EUR"})
	db.Create(&Account{Name: "Accounts Payable", AccountType: Liability, Unit: "EUR"})
	db.Create(&Account{Name: "Common Stock", AccountType: Equity, Unit: "EUR"})
	db.Create(&Account{Name: "Sales Revenue", AccountType: Revenue, Unit: "EUR"})
	db.Create(&Account{Name: "Cost of Goods Sold", AccountType: Expense, Unit: "EUR"})
}
