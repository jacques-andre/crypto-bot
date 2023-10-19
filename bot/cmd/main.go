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

	go func() {
		for {
			err := service.HandleWebSocketConnection(websocketCandleChannel, "1min")
			if err != nil {
				fmt.Printf("error connecting to websocket %s \n", err)
			}
			fmt.Printf("retrying.... \n")
			time.Sleep(time.Second * 5)
		}
	}()

	candleMap := make(map[int]models.Candle)
	pingIndex := 0
	haveBought := false
	var boughtRSI float64
	var boughtCandle models.Candle
	// read on channel
	for v := range websocketCandleChannel {
		fmt.Printf("raw candle: %+v \n", v)
		pingIndex++
		candleMap[v.StartTime] = v

		// ping web server (keep alive)
		if pingIndex == config.PingOccurance {
			fmt.Printf("sending ping... \n")
			service.PingStream()
			pingIndex = 0
		}
		// logging
		if haveBought {
			percentDiff := ((v.ClosePrice - boughtCandle.ClosePrice) / boughtCandle.ClosePrice) * 100
			fmt.Printf("in a buy, RSI: %f, candle: %+v \n", boughtRSI, boughtCandle)
			fmt.Printf("diff to current (curr-bought): %f \n", v.ClosePrice-boughtCandle.ClosePrice)
			fmt.Printf("percent diff: %f \n", percentDiff)
		}

		// if we have warmed up
		if len(candleMap) >= config.WarumupCandleLimit {
			fmt.Printf("done warming, calculating rsi...\n")

			candleSlice := utils.MapValuesToSlice(candleMap)
			rsiCalculations := internal.CalculateRSI(candleSlice, config.RSIPeriod)
			var lastRSIValue float64

			// get last value from RSI
			if len(rsiCalculations) >= 1 {
				lastRSIValue = rsiCalculations[len(rsiCalculations)-1]
			}
			fmt.Printf("rsi LAST value: %v \n", lastRSIValue)

			// buy
			if !haveBought && lastRSIValue <= config.LowRSI {
				fmt.Printf("would buy here v: %+v \n", v)
				haveBought = true
				boughtCandle = v
				boughtRSI = lastRSIValue
			}
			// sell
			if haveBought && lastRSIValue >= config.HighRSI {
				fmt.Printf("would sell here v: %+v \n", v)
				haveBought = false
			}
		}
		// logging
		fmt.Printf("candle map len %d \n", len(candleMap))
		for _, mapCandle := range candleMap {
			// insert candle
			err := db.InsertCandle(&mapCandle)
			if err != nil {
				fmt.Printf("unable to insert candle %+v %s \n", v, err)
			}
		}
	}
}
