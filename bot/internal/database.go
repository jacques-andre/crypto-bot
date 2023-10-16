package internal

import (
	"context"
	"cryptobot/config"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	dbCon *pgxpool.Pool
}

func ConnectToDB() (*Postgres, error) {
	cfg := config.DefaultOptions()
	config, err := pgxpool.ParseConfig(cfg.DatabaseConnectionString)
	if err != nil {
		fmt.Printf("unable to parse con to db \n")
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		fmt.Printf("unable to connect to db")
		return nil, err
	}
	postgres := &Postgres{dbCon: pool}
	return postgres, nil
}
