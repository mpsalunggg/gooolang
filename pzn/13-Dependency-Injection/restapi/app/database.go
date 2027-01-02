package app

import (
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func NewDB(config *DatabaseConfig) (*sql.DB, func(), error) {
	db, err := sql.Open("mysql", config.DSN)

	if err != nil {
		return nil, nil, err
	}

	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)
	db.SetConnMaxIdleTime(5 * time.Minute)
	db.SetConnMaxLifetime(60 * time.Minute)

	return db, func() { db.Close() }, nil
}
