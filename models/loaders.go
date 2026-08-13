package models

import (
	"gorm.io/gorm"
)

type DataLoader interface {
	Name() string
	Load(*gorm.DB, string) error
}

// Csv postings loader

type PostingsCsvLoader struct{}

func (p PostingsCsvLoader) Name() string {
	return "postings csv loader"
}

func (p PostingsCsvLoader) Load(db *gorm.DB, s string) error {
	return nil
}

// Registry for the loaders

var LoadersMap = make(map[string]DataLoader)

func RegisterLoader(loader DataLoader) {
	LoadersMap[loader.Name()] = loader
}

func init() {

}
