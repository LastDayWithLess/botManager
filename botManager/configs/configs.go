package configs

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func Init(path ...string) error {
	return godotenv.Load(path...)
}

func getEnv(key string) (string, error) {
	if value, ok := os.LookupEnv(key); ok {
		return value, nil
	}

	return "", fmt.Errorf("There is not value for key %s", key)
}

type DBConfig interface {
	GetDSN() string
	GetDriver() string
}

type PostgresConfig struct {
	user     string
	password string
	host     string
	port     string
	name     string
	sslMode  string
}

func (pc *PostgresConfig) GetDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		pc.user, pc.password, pc.host, pc.port, pc.name, pc.sslMode)
}

func (pc *PostgresConfig) GetDriver() string {
	return "pgx"
}

func NewConfig() (DBConfig, error) {
	host, err := getEnv("POSTGRES_HOST")
	if err != nil {
		return nil, err
	}

	port, err := getEnv("POSTGRES_PORT")
	if err != nil {
		return nil, err
	}

	user, err := getEnv("POSTGRES_USER")
	if err != nil {
		return nil, err
	}

	password, err := getEnv("POSTGRES_PASSWORD")
	if err != nil {
		return nil, err
	}

	name, err := getEnv("POSTGRES_DB")
	if err != nil {
		return nil, err
	}

	sslMode, err := getEnv("POSTGRES_SSL_MODE")
	if err != nil {
		return nil, err
	}

	return &PostgresConfig{
		host:     host,
		port:     port,
		user:     user,
		password: password,
		name:     name,
		sslMode:  sslMode,
	}, nil
}

type PoolConfig interface {
	GetMaxOpenConns() int
	GetMaxIdleConns() int
	GetConnMaxLifeTime() time.Duration
	GetConnMaxIdleTime() time.Duration
}

type ConfigPool struct {
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifeTime time.Duration
	connMaxIdleTime time.Duration
}

func NewConfigPool() PoolConfig {
	return &ConfigPool{
		maxOpenConns:    25,
		maxIdleConns:    25,
		connMaxLifeTime: 5 * time.Minute,
		connMaxIdleTime: 1 * time.Minute,
	}
}

func (cp *ConfigPool) GetMaxOpenConns() int {
	return cp.maxOpenConns
}

func (cp *ConfigPool) GetMaxIdleConns() int {
	return cp.maxIdleConns
}

func (cp *ConfigPool) GetConnMaxLifeTime() time.Duration {
	return cp.connMaxLifeTime
}

func (cp *ConfigPool) GetConnMaxIdleTime() time.Duration {
	return cp.connMaxIdleTime
}
