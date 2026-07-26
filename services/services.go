package services

import "gorm.io/gorm"

// Services: Application services
type Services struct {
	// DB: App database connection
	DB *gorm.DB
	// Cache: Application cache
	Cache *AppCache
}
