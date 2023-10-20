package main

import (
	"crypto-bot/bot/models"
	bot "crypto-bot/bot/pkg"
	"crypto-bot/bot/pkg/config"
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	config.LoadEnv()
	fmt.Println("running backtest....")
	cfg := config.DefaultOptions()

	candles, err := LoadCandles("./data/out.json")
	if err != nil {
		fmt.Printf("unable to load candles %s \n", err)
	}
	fmt.Printf("loaded %d candles \n", len(candles))

	backtest := bot.NewBackTester(candles, cfg)
	tradeMap, err := backtest.BackTestRSIStrategy(cfg.RSIPeriod)
	if err != nil {
		fmt.Printf("unable to backtest rsi %s \n", err)
	}
	fmt.Printf("trademap len %d \n", len(tradeMap))
	GetProfitOnTrades(tradeMap)
}

func GetProfitOnTrades(trades map[models.Candle]*models.Trade) {
	for candle, trade := range trades {
		profit := trade.SellPrice - trade.BuyPrice
		percentDiff := ((trade.SellPrice - trade.BuyPrice) / trade.BuyPrice) * 100
		fmt.Printf("buy-sell: %f \n", profit)
		fmt.Printf("percent diff: %f \n", percentDiff)
		fmt.Printf("Bought at: %+v trade: %+v \n", candle, trade)
	}
}

func LoadCandles(path string) ([]models.Candle, error) {
	// Read the JSON data from the file
	jsonData, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error reading JSON file:", err)
		return nil, err
	}
	type Data struct {
		Data []models.Candle
	}
	var data Data
	if err := json.Unmarshal(jsonData, &data); err != nil {
		fmt.Println("Error:", err)
		return nil, err
	}
	return data.Data, nil
}
