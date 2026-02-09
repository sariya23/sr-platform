package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	cluster *pgxpool.Pool
}

func NewConnection(ctx context.Context, dbURL string) (*Database, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*4)
	defer cancel()
	conn, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to db with URL: %s, with error: %v", dbURL, err)
	}
	err = conn.Ping(ctx)
	if err != nil {
		panic(fmt.Sprintf("db is unreachable: %v", err))
	}
	return &Database{cluster: conn}, nil
}

func (d *Database) Close() {
	d.cluster.Close()
}

func (d *Database) GetPool() *pgxpool.Pool {
	return d.cluster
}

// GenerateDBUrl генерирует URL подключения к БД в формате
// postgresql://username:password@host:port/dbName?sslmode=disable/enable
func GenerateDBUrl(username, password, host, port, dbName, sslMode string) string {
	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=%s", username, password, host, port, dbName, sslMode)
}
