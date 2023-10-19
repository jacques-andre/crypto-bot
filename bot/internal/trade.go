package internal

import (
	"cryptobot/models"

	"github.com/google/uuid"
)

func NewTrade(buyPrice float64) *models.Trade {
	uuidID := uuid.New()
	return &models.Trade{
		TradeID:  uuidID.String(),
		BuyPrice: buyPrice,
	}
}
