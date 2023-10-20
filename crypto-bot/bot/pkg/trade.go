package internal

import (
	"crypto-bot/bot/models"

	"github.com/google/uuid"
)

func NewTrade(buyPrice float64, symbol string) *models.Trade {
	uuidID := uuid.New()
	return &models.Trade{
		TradeID:  uuidID.String(),
		Symbol:   symbol,
		BuyPrice: buyPrice,
	}
}
