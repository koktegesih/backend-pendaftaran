package config

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func ConnectToDatabase() (*sql.DB, error) {
	// Load .env
	_ = godotenv.Load()

	// Ambil mode (local / railway)
	dbMode := os.Getenv("DB_MODE")
	var dsn string

	if dbMode == "railway" {
		dsn = os.Getenv("DATABASE_RAILWAY")
	} else {
		dsn = os.Getenv("DATABASE_LOCAL")
	}

	if dsn == "" {
		return nil, fmt.Errorf("missing DSN for database (check your .env)")
	}

	// Buka koneksi
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// Tes koneksi
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database ping failed: %v", err)
	}

	// Set konfigurasi koneksi
	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	fmt.Printf("✅ Database connected using mode: %s\n", dbMode)

	return db, nil
}
