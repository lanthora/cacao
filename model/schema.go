package model

import (
	"context"

	"github.com/lanthora/cacao/storage"
	"gorm.io/gorm"
)

// Initialize creates or updates the database schema. AutoMigrate adds missing
// tables, columns and indexes; it never drops or alters existing data.
func Initialize() error { return InitializeSchema(storage.Get()) }
func InitializeSchema(db *gorm.DB) error {
	models := []interface{}{&Config{}, &User{}, &Net{}, &Route{}, &Device{}}
	return storage.TransactionOn(context.Background(), db, func(tx *gorm.DB) error {
		return tx.AutoMigrate(models...)
	})
}
