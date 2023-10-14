package main

import (
	"cryptobot/config"
	"cryptobot/internal"
	"cryptobot/models"
	"cryptobot/utils"
	"fmt"
	"net/http"
	"time"
)

func main() {
	config := config.DefaultOptions()
	client := http.DefaultClient
	candleChannel := make(chan models.Candle)
	service := internal.NewService(client, config)

	go func() {
		for {
			err := service.HandleWebSocketConnection(candleChannel)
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
	for v := range candleChannel {
		fmt.Printf("raw candle: %+v \n", v)
		pingIndex++
		candleMap[v.StartTime] = v

		// ping web server (keep alive)
		if pingIndex == config.PingOccurance {
			fmt.Printf("sending ping... \n")
			service.PingStream()
			pingIndex = 0
		}
		if haveBought {
			fmt.Printf("in a buy, RSI: %f, candle: %+v \n", boughtRSI, boughtCandle)
		}
		// calculate RSI
		if len(candleMap) >= config.WarumupCandleLimit {
			fmt.Printf("done warming, calculating rsi...\n")
			candleSlice := utils.MapValuesToSlice(candleMap)
			rsiCalculations := internal.CalculateRSI(candleSlice, config.RSIPeriod)

			var lastRSIValue float64
			if len(rsiCalculations) >= 1 {
				lastRSIValue = rsiCalculations[len(rsiCalculations)-1]
			}
			fmt.Printf("rsi LAST value: %v \n", lastRSIValue)

			if !haveBought && lastRSIValue <= config.LowRSI {
				fmt.Printf("would buy here v: %+v \n", v)
				haveBought = true
				boughtCandle = v
				boughtRSI = lastRSIValue
			}
			if haveBought && lastRSIValue >= config.HighRSI {
				fmt.Printf("would sell here v: %+v \n", v)
				haveBought = false
			}
		}
		fmt.Printf("candle map len %d \n", len(candleMap))
	}
}
