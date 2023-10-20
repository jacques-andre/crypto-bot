package main

import (
	"cryptobot/internal"
	"cryptobot/internal/config"
	"cryptobot/models"
	"cryptobot/utils"
	"fmt"
	"net/http"
	"time"
)

func main() {
	// load initial config
	config.LoadEnv()
	time.Sleep(time.Second * 5) // sleep for db conn
	config := config.DefaultOptions()
	client := http.DefaultClient
	websocketCandleChannel := make(chan models.Candle)
	service := internal.NewService(client, config)

	// test attempt to connect to db
	db, err := internal.ConnectToDB()
	if err != nil {
		fmt.Printf("unable to connect to db, error: %s \n", err)
		panic("")
	}
	fmt.Printf("connected to db %+v \n", db)

	// This goroutine continuously attempts to establish a WebSocket connection to fetch data
	go func() {
		for {
			err := service.HandleWebSocketConnection(websocketCandleChannel, config.CandleTimeRange)
			if err != nil {
				fmt.Printf("error connecting to websocket %s \n", err)
			}
			fmt.Printf("retrying.... \n")
			time.Sleep(time.Second * 5)
		}
	}()

	// update on new candles
	candleMap := make(map[int]models.Candle)
	pingIndex := 0
	var boughtRSI float64
	var currentTrade *models.Trade

	// read on channel
	for v := range websocketCandleChannel {
		fmt.Printf("raw candle: %+v \n", v)
		// update
		pingIndex++
		candleMap[v.StartTime] = v

		// ping web server (keep alive)
		if pingIndex == config.PingOccurance {
			fmt.Printf("sending ping... \n")
			service.PingStream()
			pingIndex = 0
		}
		// logging, in buy
		if currentTrade != nil {
			percentDiff := ((v.ClosePrice - currentTrade.BuyPrice) / currentTrade.BuyPrice) * 100
			fmt.Printf("in a buy, RSI: %f, candle: %+v \n", boughtRSI, currentTrade.BuyPrice)
			fmt.Printf("diff to current (curr-bought): %f \n", v.ClosePrice-currentTrade.BuyPrice)
			fmt.Printf("percent diff: %f \n", percentDiff)
		}
		// if we have warmed up
		if len(candleMap) >= config.WarumupCandleLimit {
			fmt.Printf("done warming... \n")

			// calculate RSI
			candleSlice := utils.MapValuesToSlice(candleMap)
			rsiCalculations := internal.CalculateRSI(candleSlice, config.RSIPeriod)
			var lastRSIValue float64

			// calc Ichimoku
			conversionLine, baseLine, leadingSpanA, leadingSpanB, laggingLine := internal.IchimokuCloud(candleSlice)
			fmt.Printf("conversion line %+v \n", conversionLine)
			fmt.Printf("base line %+v \n", baseLine)
			fmt.Printf("leading span a %+v \n", leadingSpanA)
			fmt.Printf("leading span b %+v \n", leadingSpanB)
			fmt.Printf("lagging line %+v \n", laggingLine)

			// get last value from RSI
			if len(rsiCalculations) >= 1 {
				lastRSIValue = rsiCalculations[len(rsiCalculations)-1]
			}
			fmt.Printf("rsi LAST value: %v \n", lastRSIValue)

			// buy
			if currentTrade == nil && lastRSIValue <= config.LowRSI {
				fmt.Printf("would buy here v: %+v \n", v)
				currentTrade = internal.NewTrade(v.ClosePrice, v.Symbol)

				err := db.InsertTrade(currentTrade)
				if err != nil {
					fmt.Printf("unable to insert trade %s", err)
				}
				boughtRSI = lastRSIValue
			}
			// sell
			if currentTrade != nil && lastRSIValue >= config.HighRSI {
				fmt.Printf("would sell here v: %+v \n", v)
				currentTrade.SellPrice = v.ClosePrice
				err := db.InsertTrade(currentTrade)
				if err != nil {
					fmt.Printf("unable to update trade %s", err)
				}
				currentTrade = nil // reset trade
			}
		}
		fmt.Printf("candle map len %d \n", len(candleMap))
		// insert new candles to db
		for _, mapCandle := range candleMap {
			// insert candle
			err := db.InsertCandle(&mapCandle)
			if err != nil {
				fmt.Printf("unable to insert candle %+v %s \n", v, err)
			}
		}
	}
}
