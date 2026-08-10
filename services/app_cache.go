package services

import (
	"accounts/models"

	"gorm.io/gorm"
)

type AppCache struct {
	// Accounts: Cached accounts
	Accounts     []models.Account
	UnitsMapping map[string]uint
}

type UpdateCacheMsg struct{}

type updateFn func(db *gorm.DB, cache *AppCache)

func (cache *AppCache) Update(db *gorm.DB) {
	for _, fn := range updateFns {
		fn(db, cache)
	}
}

// updateFns holds the registered functions to be called when the cache is updated.
var updateFns []updateFn

// registerUpdateFn registers a function to be called when the cache is updated.
func registerUpdateFn(fn updateFn) {
	updateFns = append(updateFns, fn)
}

func init() {
	registerUpdateFn(func(db *gorm.DB, cache *AppCache) {
		var accounts []models.Account
		if err := db.Find(&accounts).Error; err != nil {
			panic(err)
		}
		cache.Accounts = accounts
	})
}
