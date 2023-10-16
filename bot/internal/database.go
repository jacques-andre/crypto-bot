package internal

import (
	"context"
	"cryptobot/config"
	"cryptobot/models"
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

func (p *Postgres) InsertCandle(candle *models.Candle) error {
	query := `
		INSERT INTO candles (open_price, close_price, start_time, symbol)
		VALUES ($1, $2, $3, $4)
	`
	_, err := p.dbCon.Exec(context.Background(), query, candle.OpenPrice, candle.ClosePrice, candle.StartTime, candle.Symbol)
	if err != nil {
		return err
	}
	return nil
}
