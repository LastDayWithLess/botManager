package repository

import (
	"context"
	"database/sql"
	"fmt"
	"server/configs"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Pool interface {
	GetPool() *sql.DB
}

type ConnectionPool struct {
	db *sql.DB
}

func NewPoolConection(cfgDB configs.DBConfig, cfgPool configs.PoolConfig) (Pool, error) {
	db, err := sql.Open(cfgDB.GetDriver(), cfgDB.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("Failed to open database")
	}

	db.SetMaxOpenConns(cfgPool.GetMaxOpenConns())
	db.SetMaxIdleConns(cfgPool.GetMaxIdleConns())
	db.SetConnMaxLifetime(cfgPool.GetConnMaxLifeTime())
	db.SetConnMaxIdleTime(cfgPool.GetConnMaxIdleTime())

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("Failed to connect to database: %s", err)
	}

	return &ConnectionPool{db: db}, nil
}

func (cp *ConnectionPool) GetPool() *sql.DB {
	return cp.db
}
