package internal

import (
	"context"
	"crypto-bot/bot/models"
	"crypto-bot/bot/pkg/config"
	"fmt"

	"github.com/jackc/pgx/v5"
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
	// Query to check if a record with the same Symbol and StartTime already exists
	checkQuery := `
			SELECT COUNT(*)
			FROM candles
			WHERE symbol = $1 AND start_time = $2
		`
	var count int
	err := p.dbCon.QueryRow(context.Background(), checkQuery, candle.Symbol, candle.StartTime).Scan(&count)
	if err != nil {
		return err
	}
	// If count is zero, insert the new record
	if count == 0 {
		insertQuery := `
				INSERT INTO candles (open_price, close_price, high_price, low_price, volume, start_time, time_range, symbol)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			`
		_, err := p.dbCon.Exec(context.Background(), insertQuery, candle.OpenPrice, candle.ClosePrice, candle.HighPrice, candle.LowPrice, candle.Volume, candle.StartTime, candle.TimeRange, candle.Symbol)
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *Postgres) InsertTrade(trade *models.Trade) error {
	// Check if a trade with the same trade_uuid exists
	var existingID int
	err := p.dbCon.QueryRow(context.Background(), "SELECT trade_id FROM trades WHERE trade_uuid = $1", trade.TradeID).Scan(&existingID)
	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	if existingID != 0 {
		// If the trade already exists, update it with the sell price
		updateQuery := `
            UPDATE trades
            SET sell_price = $1
            WHERE trade_id = $2
        `
		_, err := p.dbCon.Exec(context.Background(), updateQuery, trade.SellPrice, existingID)
		if err != nil {
			return err
		}
	} else {
		// If the trade does not exist, insert a new record
		insertQuery := `
            INSERT INTO trades (trade_uuid, symbol, buy_price)
            VALUES ($1, $2, $3)
        `
		_, err := p.dbCon.Exec(context.Background(), insertQuery, trade.TradeID, trade.Symbol, trade.BuyPrice)
		if err != nil {
			return err
		}
	}
	return nil
}
