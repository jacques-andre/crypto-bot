package main

import (
	"cryptobot/config"
	"cryptobot/internal"
	"cryptobot/models"
	"cryptobot/utils"
	"fmt"
	"net/http"
)

func main() {
	config := config.DefaultOptions()
	client := http.DefaultClient
	service := internal.NewService(client, config)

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
	service.SubscribeToKucoinStream("/market/candles:BTC-USDT_1min")

	// make a channel go routine to write
	candleChannel := make(chan models.Candle)
	go service.HandleWebSocketMessages(candleChannel)

	candleMap := make(map[int]models.Candle)
	pingIndex := 0

	haveBought := false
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
			fmt.Printf("in a buy, candle: %+v \n", boughtCandle)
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
			}
			if haveBought && lastRSIValue >= config.HighRSI {
				fmt.Printf("would sell here v: %+v \n", v)
				haveBought = false
			}
		}
		fmt.Printf("candle map len %d \n", len(candleMap))
	}
}
