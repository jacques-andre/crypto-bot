package main

import (
	"cryptobot/config"
	"cryptobot/internal"
	"cryptobot/internal/technical"
	"cryptobot/models"
	"cryptobot/utils"
	"fmt"
	"net/http"
)

func main() {
	config := config.DefaultOptions()
	client := http.DefaultClient
	service := internal.NewService(client)

	// get token
	token, err := service.GetToken()
	if err != nil {
		fmt.Printf("unable to get token %s \n", err)
	}

	// get connection
	conn, err := service.CreateWebSocketConnection(fmt.Sprintf("wss://ws-api-spot.kucoin.com?token=%s", token))
	if err != nil {
		fmt.Printf("unable to create socket connection")
	}
	service.WebsocketConn = conn
	service.SubscribeToKucoinStream("/market/candles:BTC-USDT_5min")

	// make a channel go routine to write
	candleChannel := make(chan models.Candle)
	go service.HandleWebSocketMessages(candleChannel)

	candleMap := make(map[int]models.Candle)
	pingIndex := 0

	// read on channel
	for v := range candleChannel {
		pingIndex++
		candleMap[v.StartTime] = v

		// ping web server (keep alive)
		if pingIndex == config.PingOccurance {
			fmt.Printf("sending ping... \n")
			service.PingStream()
			pingIndex = 0
		}
		// calculate RSI
		if len(candleMap) >= 20 {
			fmt.Printf("done warming, calculating rsi...\t")

			candleSlice := utils.MapValuesToSlice(candleMap)
			rsiCalculations := technical.CalculateRSI(candleSlice, config.RSIPeriod)

			var lastRSIValue float64
			if len(rsiCalculations) >= 1 {
				lastRSIValue = rsiCalculations[len(rsiCalculations)-1]
			}
			fmt.Printf("rsi LAST value: %v \n", lastRSIValue)
			if lastRSIValue <= config.LowRSI {
				fmt.Printf("would buy here v: %+v \n", v)
			}
			if lastRSIValue >= config.HighRSI {
				fmt.Printf("would sell here v: %+v \n", v)
			}
		}
		fmt.Printf("candle map len %d \n", len(candleMap))
	}
}
