package main

import (
	"cryptobot/internal"
	"cryptobot/internal/technical"
	"cryptobot/models"
	"fmt"
	"net/http"
)

func printRSISlice(rsiValues []models.RsiValues) {
	fmt.Println("RSI Values:")
	for _, rsi := range rsiValues {
		fmt.Printf("(%d) rsi: %+v value:%f \n", rsi.Time, rsi, rsi.RSI)
	}
}

func printMap(mapValues map[int]models.Candle) {
	for k, v := range mapValues {
		fmt.Printf("map key: %d, map value: %+v \n", k, v)
	}
}

func main() {
	client := http.DefaultClient
	service := internal.NewService(client)

	token, err := service.GetToken()
	if err != nil {
		fmt.Printf("unable to get token %s \n", err)
	}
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

	// read on channel
	for v := range candleChannel {
		pingIndex++
		candleMap[v.StartTime] = v

		// ping web server (keep alive)
		if pingIndex == 5 {
			fmt.Printf("sending ping... \n")
			service.PingStream()
			pingIndex = 0
		}
		// calculate RSI
		if len(candleMap) == 16 {
			fmt.Printf("calculating rsi...\t")
			var candles []*models.Candle
			for _, c := range candleMap {
				candles = append(candles, &c)
			}
			rsiCalculations := technical.CalculateRSI(candles, 14)
			fmt.Printf("rsi value %v \n", rsiCalculations)
			fmt.Print("done \n")
		}
		fmt.Printf("v:%+v \n", v)
		fmt.Printf("candle map len: %d \n", len(candleMap))
		printMap(candleMap)
	}
}
