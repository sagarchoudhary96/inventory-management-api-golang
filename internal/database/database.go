package database

import (
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"

	"inventory_management/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var validDBName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// Config holds PostgreSQL connection settings.
type Config struct {
	Host     string
	User     string
	Password string
	DBName   string
	Port     string
	SSLMode  string
	TimeZone string
}

// DefaultConfig returns connection settings using environment overrides or local defaults.
func DefaultConfig() Config {
	return Config{
		Host:     getEnv("DB_HOST", "localhost"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "inventory_management"),
		Port:     getEnv("DB_PORT", "5432"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
		TimeZone: getEnv("DB_TIMEZONE", "UTC"),
	}
}

// BuildDSN returns the PostgreSQL DSN string from DATABASE_URL or DefaultConfig.
func BuildDSN() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}
	return DefaultConfig().DSN()
}

// DSN formats the PostgreSQL connection string.
func (c Config) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		c.Host, c.User, c.Password, c.DBName, c.Port, c.SSLMode, c.TimeZone,
	)
}

// InitDatabase connects to PostgreSQL, ensures the target database exists when using default config,
// runs AutoMigrate, and seeds sample items if the table is empty.
func InitDatabase(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		// If DATABASE_URL wasn't explicitly set and the target DB doesn't exist yet (SQLSTATE 3D000),
		// connect to the default "postgres" database and create it automatically.
		if os.Getenv("DATABASE_URL") == "" && isDatabaseNotExistErr(err) {
			cfg := DefaultConfig()
			if createErr := ensureDatabaseExists(cfg); createErr != nil {
				return nil, fmt.Errorf("failed to create database %q: %w", cfg.DBName, createErr)
			}
			db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		}
		if err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}

	if err := db.AutoMigrate(&models.Item{}); err != nil {
		return nil, fmt.Errorf("failed to auto-migrate schema: %w", err)
	}

	if err := SeedDatabase(db); err != nil {
		return nil, fmt.Errorf("failed to seed database: %w", err)
	}

	return db, nil
}

func isDatabaseNotExistErr(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "3D000"
}

func ensureDatabaseExists(cfg Config) error {
	if !validDBName.MatchString(cfg.DBName) {
		return fmt.Errorf("invalid database name %q", cfg.DBName)
	}

	adminCfg := cfg
	adminCfg.DBName = "postgres"

	adminDB, err := gorm.Open(postgres.Open(adminCfg.DSN()), &gorm.Config{})
	if err != nil {
		return err
	}

	sqlDB, err := adminDB.DB()
	if err == nil {
		defer sqlDB.Close()
	}

	if err := adminDB.Exec(fmt.Sprintf("CREATE DATABASE %s", cfg.DBName)).Error; err != nil {
		return err
	}
	log.Printf("Created database %q.", cfg.DBName)
	return nil
}

// SeedDatabase populates the items table with 20 default items if it is currently empty.
func SeedDatabase(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Item{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		log.Println("Database already contains data, skipping seeding.")
		return nil
	}

	items := []models.Item{
		{ID: uuid.New().String(), Name: "Laptop", Stock: 10, Price: 999.99},
		{ID: uuid.New().String(), Name: "Smartphone", Stock: 20, Price: 699.99},
		{ID: uuid.New().String(), Name: "Headphones", Stock: 15, Price: 199.99},
		{ID: uuid.New().String(), Name: "Keyboard", Stock: 25, Price: 89.99},
		{ID: uuid.New().String(), Name: "Mouse", Stock: 30, Price: 49.99},
		{ID: uuid.New().String(), Name: "Monitor", Stock: 12, Price: 299.99},
		{ID: uuid.New().String(), Name: "Webcam", Stock: 18, Price: 79.99},
		{ID: uuid.New().String(), Name: "Printer", Stock: 7, Price: 149.99},
		{ID: uuid.New().String(), Name: "Tablet", Stock: 5, Price: 399.99},
		{ID: uuid.New().String(), Name: "Smartwatch", Stock: 14, Price: 249.99},
		{ID: uuid.New().String(), Name: "External Hard Drive", Stock: 8, Price: 119.99},
		{ID: uuid.New().String(), Name: "USB Flash Drive", Stock: 50, Price: 19.99},
		{ID: uuid.New().String(), Name: "Router", Stock: 6, Price: 89.99},
		{ID: uuid.New().String(), Name: "Projector", Stock: 3, Price: 499.99},
		{ID: uuid.New().String(), Name: "Bluetooth Speaker", Stock: 22, Price: 129.99},
		{ID: uuid.New().String(), Name: "Gaming Console", Stock: 11, Price: 499.99},
		{ID: uuid.New().String(), Name: "Camera", Stock: 4, Price: 599.99},
		{ID: uuid.New().String(), Name: "Fitness Tracker", Stock: 16, Price: 99.99},
		{ID: uuid.New().String(), Name: "Drone", Stock: 2, Price: 899.99},
		{ID: uuid.New().String(), Name: "VR Headset", Stock: 9, Price: 399.99},
	}

	if err := db.Create(&items).Error; err != nil {
		return err
	}
	log.Println("Database seeded with 20 sample items.")
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
