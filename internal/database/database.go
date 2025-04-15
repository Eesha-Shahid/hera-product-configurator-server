package database

import (
	"database/sql"
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectDB initializes a PostgreSQL database connection and returns a *gorm.DB instance.
func ConnectDB() (*gorm.DB, error) {
	databaseURL, exists := os.LookupEnv("DATABASE_URL")
	if !exists || databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	// Establish raw SQL connection
	sqlDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("[sql] failed to connect to database: %w", err)
	}

	// Define GORM logger (optional: adjust log level)
	gormLogger := logger.Default.LogMode(logger.Info)

	// Open GORM with SQL connection
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("[gorm] failed to connect to database: %w", err)
	}

	return db, nil
}
