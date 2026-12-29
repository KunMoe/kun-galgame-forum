package database

import (
	"context"

	"kun-galgame-api/pkg/config"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Gorm serves the domains not yet moved off GORM from the same pool.
func Gorm(pool *pgxpool.Pool) *gorm.DB {
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: stdlib.OpenDBFromPool(pool)}), &gorm.Config{
		Logger:                 logger.Discard,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		panic(err)
	}
	return db
}

// MustGorm opens the pool for a command that still speaks GORM.
func MustGorm(cfg config.DatabaseConfig) *gorm.DB {
	pool, err := Open(context.Background(), cfg)
	if err != nil {
		panic(err)
	}
	return Gorm(pool)
}
