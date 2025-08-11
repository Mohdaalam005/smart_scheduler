package database

import (
    "fmt"
    "log"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"

    "smart-scheduler/internal/config"
    "smart-scheduler/internal/models"
)

// ConnectAndMigrate connects to Postgres using the provided config and performs AutoMigrate.
func ConnectAndMigrate(cfg config.Config) (*gorm.DB, error) {
    // Connect directly to the application database
    dsn := cfg.DSN()
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Warn),
    })
    if err != nil {
        return nil, fmt.Errorf("open db: %w", err)
    }

    // Create UUID extension if it doesn't exist
    if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
        return nil, fmt.Errorf("create uuid extension: %w", err)
    }

    // AutoMigrate is idempotent; it creates tables if they don't exist and updates schema.
    log.Printf("Running database migrations...")
    if err := db.AutoMigrate(&models.User{}, &models.Event{}); err != nil {
        return nil, fmt.Errorf("auto migrate: %w", err)
    }
    
    log.Printf("Database migrations completed successfully")
    return db, nil
}


