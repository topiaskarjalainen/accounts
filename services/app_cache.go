package services

import (
	"accounts/models"

	"gorm.io/gorm"
)

type AppCache struct {
	// Accounts: Cached accounts
	Accounts []models.Account
}

type UpdateCacheMsg struct{}

func (cache *AppCache) Update(db *gorm.DB) {
	var accounts []models.Account
	if err := db.Find(&accounts).Error; err != nil {
		panic(err)
	}
	cache.Accounts = accounts
}
