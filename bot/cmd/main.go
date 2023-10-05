package main

import (
	"cryptobot/internal"
	"cryptobot/internal/technical"
	"cryptobot/models"
	"fmt"
	"net/http"
	"time"
)

func printRSISlice(rsiValues []*models.RsiValues) {
	fmt.Println("RSI Values:")
	for _, rsi := range rsiValues {
		timeObj := time.Unix(rsi.Time, 0)
		prettyTimeString := timeObj.Format("Monday, January 02, 2006 15:04:05 MST")
		fmt.Printf("(%s) rsi: %+v \n", prettyTimeString, rsi)
	}
}

func main() {
	client := http.DefaultClient
	service := internal.NewService(client)

	service.GetToken()

	// Create a WebSocket connection to KuCoin
	conn, err := service.CreateWebSocketConnection("wss://ws-api-spot.kucoin.com?token=2neAiuYvAU61ZDXANAGAsiL4-iAExhsBXZxftpOeh_55i3Ysy2q2LEsEWU64mdzUOPusi34M_wGoSf7iNyEWJ5RmPZVA3oxucd7LtepFFNiefRZGQsezyNiYB9J6i9GjsxUuhPw3BlrzazF6ghq4L0BcWm3o_42AWEqIzLHSD2Q=.zvqGZFxvcD2Fc-7dTm44AQ==")
	if err != nil {
		fmt.Printf("unable to create socket connection")
	}
	service.WebsocketConn = conn
	service.SubscribeToKucoinStream("/market/candles:BTC-USDT_5min")
	candleChannel := make(chan models.Candle)

	go service.HandleWebSocketMessages(candleChannel)

	var candles []*models.Candle
	for v := range candleChannel {
		candles = append(candles, &v)
		if len(candles) == 100 {
			fmt.Printf("calculating rsi...\t")
			printRSISlice(technical.CalculateRSI(candles, 14))
			fmt.Print("done \n")
			candles = nil
		}
		fmt.Printf("v:%+v \n", v)
	}
}
