package database

//parses database url, constructs a connection pool and verifies connectivity

import (
	"context" //ctx is a value that carries a cancellation signal and deadline - controls lifetime of db operations
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(databaseURL string) (*pgxpool.Pool, error) {

	var ctx context.Context = context.Background() //“This is app-owned”

	var config *pgxpool.Config
	var err error

	config, err = pgxpool.ParseConfig(databaseURL) //validate url

	if err != nil {
		log.Printf("Unable to parse DATABASE_URL: %v", err)
		return nil, err
	}

	var pool *pgxpool.Pool //struct managing DB connections

	pool, err = pgxpool.NewWithConfig(ctx, config) //pool constructor with ctx(open network and wait on postgres) and config(dbURL)

	if err != nil {
		log.Printf("Unable to create connection pool: %v", err)
		return nil, err
	}

	err = pool.Ping(ctx) // verifies if db is reachable by sending a lightweight query, ctx - “Am I still allowed to continue?”

	if err != nil {
		log.Printf("Unable to ping database: %v", err)
		pool.Close()
		return nil, err
	}

	log.Println("Connected to the database successfully")
	return pool, nil
}
